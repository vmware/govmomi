// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package simulator

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/cns"
	cnstypes "github.com/vmware/govmomi/cns/types"
	"github.com/vmware/govmomi/simulator"
	vim25types "github.com/vmware/govmomi/vim25/types"
	"github.com/vmware/govmomi/vslm"
)

// TestVolumeAffinity verifies that the simulator holds and returns the affinity of a volume with the CNS API
// semantics, sending it the way the vSphere CSI driver does: a dynamic create sends no affinity and the
// metadata update that follows supplies it, while a static create supplies it on create. In an update a
// supplied zone set replaces the whole set, a supplied host replaces the host, and a part of the update that
// is not supplied leaves the held value untouched.
func TestVolumeAffinity(t *testing.T) {
	ctx := context.Background()

	model := simulator.VPX()
	defer model.Remove()

	if err := model.Create(); err != nil {
		t.Fatal(err)
	}

	s := model.Service.NewServer()
	defer s.Close()

	model.Service.RegisterSDK(New())

	c, err := govmomi.NewClient(ctx, s.URL, true)
	if err != nil {
		t.Fatal(err)
	}

	cnsClient, err := cns.NewClient(ctx, c.Client)
	if err != nil {
		t.Fatal(err)
	}

	datastore := model.Map().Any("Datastore").(*simulator.Datastore)

	hosts := model.Map().All("HostSystem")
	if len(hosts) < 2 {
		t.Fatalf("expected at least 2 simulated hosts, got %d", len(hosts))
	}
	host1, host2 := hosts[0].Reference(), hosts[1].Reference()

	cluster := cnstypes.CnsContainerCluster{ClusterId: "affinity-test-cluster"}

	// createVolume creates a volume with the given affinity in its create spec. A static volume registers a
	// disk created beforehand (BackingDiskId set); a dynamic one lets CNS create the disk.
	createVolume := func(t *testing.T, name string, static bool, affinity *cnstypes.CnsVolumeAffinity) string {
		t.Helper()

		const capacityInMb = 1024
		backingDiskID := ""
		if static {
			diskTask, err := vslm.NewObjectManager(c.Client).CreateDisk(ctx, vim25types.VslmCreateSpec{
				Name:         name,
				CapacityInMB: capacityInMb,
				BackingSpec: &vim25types.VslmCreateSpecDiskFileBackingSpec{
					VslmCreateSpecBackingSpec: vim25types.VslmCreateSpecBackingSpec{
						Datastore: datastore.Reference(),
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			disk, err := diskTask.WaitForResult(ctx)
			if err != nil {
				t.Fatal(err)
			}
			backingDiskID = disk.Result.(vim25types.VStorageObject).Config.Id.Id
		}

		createTask, err := cnsClient.CreateVolume(ctx, []cnstypes.CnsVolumeCreateSpec{
			{
				Name:       name,
				VolumeType: "TestVolumeType",
				Datastores: []vim25types.ManagedObjectReference{datastore.Self},
				Metadata: cnstypes.CnsVolumeMetadata{
					ContainerCluster: cluster,
					Affinity:         affinity,
				},
				BackingObjectDetails: &cnstypes.CnsBlockBackingDetails{
					CnsBackingObjectDetails: cnstypes.CnsBackingObjectDetails{
						CapacityInMb: capacityInMb,
					},
					BackingDiskId: backingDiskID,
				},
				Profile: []vim25types.BaseVirtualMachineProfileSpec{
					&vim25types.VirtualMachineDefinedProfileSpec{
						ProfileId: uuid.New().String(),
					},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		createInfo, err := cns.GetTaskInfo(ctx, createTask)
		if err != nil {
			t.Fatal(err)
		}
		createResult, err := cns.GetTaskResult(ctx, createInfo)
		if err != nil {
			t.Fatal(err)
		}
		if res := createResult.GetCnsVolumeOperationResult(); res.Fault != nil {
			t.Fatalf("failed to create volume: fault=%+v", res.Fault)
		}
		return createResult.GetCnsVolumeOperationResult().VolumeId.Id
	}

	updateAffinity := func(t *testing.T, id string, affinity *cnstypes.CnsVolumeAffinity) {
		t.Helper()

		updateTask, err := cnsClient.UpdateVolumeMetadata(ctx, []cnstypes.CnsVolumeMetadataUpdateSpec{
			{
				VolumeId: cnstypes.CnsVolumeId{Id: id},
				Metadata: cnstypes.CnsVolumeMetadata{
					ContainerCluster: cluster,
					Affinity:         affinity,
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		updateInfo, err := cns.GetTaskInfo(ctx, updateTask)
		if err != nil {
			t.Fatal(err)
		}
		updateResult, err := cns.GetTaskResult(ctx, updateInfo)
		if err != nil {
			t.Fatal(err)
		}
		if res := updateResult.GetCnsVolumeOperationResult(); res.Fault != nil {
			t.Fatalf("failed to update volume metadata: fault=%+v", res.Fault)
		}
	}

	// affinityViaQuery returns the affinity of the volume as seen through QueryVolume, QueryAllVolume and
	// QueryVolumeAsync, failing the test unless all three agree.
	affinityViaQuery := func(t *testing.T, id string) *cnstypes.CnsVolumeAffinity {
		t.Helper()

		filter := cnstypes.CnsQueryFilter{VolumeIds: []cnstypes.CnsVolumeId{{Id: id}}}
		only := func(source string, volumes []cnstypes.CnsVolume) *cnstypes.CnsVolumeAffinity {
			t.Helper()
			if len(volumes) != 1 {
				t.Fatalf("%s: expected 1 volume, got %d", source, len(volumes))
			}
			return volumes[0].Metadata.Affinity
		}

		queryResult, err := cnsClient.QueryVolume(ctx, &filter)
		if err != nil {
			t.Fatal(err)
		}
		got := only("QueryVolume", queryResult.Volumes)

		queryAllResult, err := cnsClient.QueryAllVolume(ctx, filter, cnstypes.CnsQuerySelection{})
		if err != nil {
			t.Fatal(err)
		}
		if all := only("QueryAllVolume", queryAllResult.Volumes); !reflect.DeepEqual(got, all) {
			t.Errorf("QueryAllVolume affinity %+v differs from QueryVolume %+v", all, got)
		}

		asyncTask, err := cnsClient.QueryVolumeAsync(ctx, filter, &cnstypes.CnsQuerySelection{})
		if err != nil {
			t.Fatal(err)
		}
		asyncInfo, err := cns.GetTaskInfo(ctx, asyncTask)
		if err != nil {
			t.Fatal(err)
		}
		asyncResult, err := cns.GetTaskResult(ctx, asyncInfo)
		if err != nil {
			t.Fatal(err)
		}
		asyncVolumes := asyncResult.(*cnstypes.CnsAsyncQueryResult).QueryResult.Volumes
		if async := only("QueryVolumeAsync", asyncVolumes); !reflect.DeepEqual(got, async) {
			t.Errorf("QueryVolumeAsync affinity %+v differs from QueryVolume %+v", async, got)
		}

		return got
	}

	expect := func(t *testing.T, id string, want *cnstypes.CnsVolumeAffinity) {
		t.Helper()
		if got := affinityViaQuery(t, id); !reflect.DeepEqual(got, want) {
			t.Errorf("affinity = %+v, want %+v", got, want)
		}
	}

	// A dynamic create sends no affinity, as CSI does.
	id := createVolume(t, "affinity-vol", false, nil)

	t.Run("dynamic create without affinity holds none", func(t *testing.T) {
		expect(t, id, nil)
	})

	t.Run("update after create holds sorted, de-duplicated zones and the host", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-b", "zone-a", "zone-a"}, Host: &host1})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-a", "zone-b"}, Host: &host1})
	})

	t.Run("update with zones replaces the whole zone set and keeps the host", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}, Host: &host1})
	})

	t.Run("update with a host replaces the host and keeps the zones", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Host: &host2})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}, Host: &host2})
	})

	t.Run("update without affinity preserves zones and host", func(t *testing.T) {
		updateAffinity(t, id, nil)
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}, Host: &host2})
	})

	t.Run("repeating an update is idempotent", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}})
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}, Host: &host2})
	})

	t.Run("update with an empty affinity preserves zones and host", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-c"}, Host: &host2})
	})

	t.Run("update holds sorted, de-duplicated zones", func(t *testing.T) {
		updateAffinity(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-z", "zone-y", "zone-y"}})
		expect(t, id, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-y", "zone-z"}, Host: &host2})
	})

	t.Run("static create holds the supplied zones and host", func(t *testing.T) {
		// CSI supplies the zones and host of an admin static PV on create.
		static := createVolume(t, "static-vol", true, &cnstypes.CnsVolumeAffinity{
			Zones: []string{"zone-a", "zone-b"},
			Host:  &host1,
		})
		expect(t, static, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-a", "zone-b"}, Host: &host1})
	})

	t.Run("volume without affinity returns none until zones are supplied", func(t *testing.T) {
		plain := createVolume(t, "plain-vol", false, nil)
		expect(t, plain, nil)

		updateAffinity(t, plain, &cnstypes.CnsVolumeAffinity{})
		expect(t, plain, nil)

		updateAffinity(t, plain, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-a"}})
		expect(t, plain, &cnstypes.CnsVolumeAffinity{Zones: []string{"zone-a"}})
	})
}
