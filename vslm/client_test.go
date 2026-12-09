// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package vslm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/dougm/pretty"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/cns"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/soap"
	"github.com/vmware/govmomi/vim25/types"

	cnstypes "github.com/vmware/govmomi/cns/types"
)

func TestClientServiceVersion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		legacy  bool
		version string
		want    string
	}{
		{name: "legacy default", legacy: true},
		{name: "explicit unsupported", version: "unsupported", want: "unsupported"},
		{name: "explicit released version", version: "9.0.0.0", want: "9.0.0.0"},
		{name: "explicit empty version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var action string
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodPost || r.URL.Path != Path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				action = r.Header.Get("SOAPAction")
				fmt.Fprint(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><RetrieveContentResponse xmlns="urn:vslm"><returnval/></RetrieveContentResponse></s:Body></s:Envelope>`)
			}))
			defer server.Close()
			u, err := soap.ParseURL(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			vc := &vim25.Client{Client: soap.NewClient(u, false)}
			vc.Version = "9.2.0.0"
			newClient := func(ctx context.Context, vc *vim25.Client) (*Client, error) {
				return NewClientWithVersion(ctx, vc, tc.version)
			}
			if tc.legacy {
				newClient = NewClient // Keep the original constructor's function type compatible.
			}
			client, err := newClient(context.Background(), vc)
			if err != nil {
				t.Fatal(err)
			}
			if client.Version != tc.want || action != "urn:vslm/"+tc.want {
				t.Fatalf("version=%q action=%q, want version %q", client.Version, action, tc.want)
			}
			if requests != 1 {
				t.Errorf("got %d requests, want only RetrieveContent", requests)
			}
		})
	}
}

func TestClient(t *testing.T) {
	url := os.Getenv("VSLM_VC_URL")            // export VSLM_VC_URL='https://administrator@vsphere.local:Admin!23@10.184.69.227/sdk'
	datacenter := os.Getenv("VSLM_DATACENTER") // export VSLM_DATACENTER='test-vpx-1614463083-15492-hostpool'
	volumePath := os.Getenv("VOLUME_PATH")     // export VOLUME_PATH='https://10.186.43.166/folder/27b74660-98cd-3fe5-514f-02009d24d7ab/vm-1.vmdk?dcPath=datacenter&dsName=vsanDatastore'
	if url == "" || datacenter == "" || volumePath == "" {
		t.Skip("VSLM_VC_URL, VSLM_DATACENTER, and VOLUME_PATH must be set")
	}

	u, err := soap.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	c, err := govmomi.NewClient(ctx, u, true)
	if err != nil {
		t.Fatal(err)
	}

	vslmClient, err := NewClient(ctx, c.Client)
	if err != nil {
		t.Fatal(err)
	}

	globalObjectManager := NewGlobalObjectManager(vslmClient)
	vStorageObject, err := globalObjectManager.RegisterDisk(ctx, volumePath, "volume-name1")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Successfully registered disk with path %s as FCD with storage object id %s", volumePath, vStorageObject.Config.Id.Id)

	containerCluster := cnstypes.CnsContainerCluster{
		ClusterType:         string(cnstypes.CnsClusterTypeKubernetes),
		ClusterId:           "demo-cluster-id",
		VSphereUser:         "Administrator@vsphere.local",
		ClusterFlavor:       string(cnstypes.CnsClusterFlavorVanilla),
		ClusterDistribution: "KUBERNETES",
	}

	// Test CreateVolume API
	var cnsVolumeCreateSpecList []cnstypes.CnsVolumeCreateSpec
	cnsVolumeCreateSpec := cnstypes.CnsVolumeCreateSpec{
		Name:       "pvc-abc123",
		VolumeType: string(cnstypes.CnsVolumeTypeBlock),
		Metadata: cnstypes.CnsVolumeMetadata{
			ContainerCluster: containerCluster,
		},
		BackingObjectDetails: &cnstypes.CnsBlockBackingDetails{
			CnsBackingObjectDetails: cnstypes.CnsBackingObjectDetails{
				CapacityInMb: 5120,
			},
			BackingDiskId: vStorageObject.Config.Id.Id,
		},
	}
	c.UseServiceVersion("vsan")
	cnsClient, err := cns.NewClient(ctx, c.Client)
	if err != nil {
		t.Fatal(err)
	}
	cnsVolumeCreateSpecList = append(cnsVolumeCreateSpecList, cnsVolumeCreateSpec)
	t.Logf("Creating volume using the spec: %+v", pretty.Sprint(cnsVolumeCreateSpec))
	createTask, err := cnsClient.CreateVolume(ctx, cnsVolumeCreateSpecList)
	if err != nil {
		t.Errorf("Failed to create volume. Error: %+v \n", err)
		t.Fatal(err)
	}
	createTaskInfo, err := cns.GetTaskInfo(ctx, createTask)
	if err != nil {
		t.Errorf("Failed to create volume. Error: %+v \n", err)
		t.Fatal(err)
	}
	createTaskResult, err := cns.GetTaskResult(ctx, createTaskInfo)
	if err != nil {
		t.Errorf("Failed to create volume. Error: %+v \n", err)
		t.Fatal(err)
	}
	if createTaskResult == nil {
		t.Fatalf("Empty create task results")
		t.FailNow()
	}
	createVolumeOperationRes := createTaskResult.GetCnsVolumeOperationResult()
	if createVolumeOperationRes.Fault != nil {
		t.Fatalf("Failed to create volume: fault=%+v", createVolumeOperationRes.Fault)
	}
	volumeId := createVolumeOperationRes.VolumeId.Id
	volumeCreateResult := (createTaskResult).(*cnstypes.CnsVolumeCreateResult)
	t.Logf("volumeCreateResult %+v", volumeCreateResult)
	t.Logf("Volume created sucessfully. volumeId: %s", volumeId)

	err = globalObjectManager.SetControlFlags(ctx, types.ID{Id: volumeId}, []string{
		string(types.VslmVStorageObjectControlFlagKeepAfterDeleteVm)})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Control flag: FCD_KEEP_AFTER_DELETE_VM set for the volumeId: %s", volumeId)
	err = globalObjectManager.ClearControlFlags(ctx, types.ID{Id: volumeId})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Control flags removed the volumeId: %s", volumeId)
}

// TestQueryAllocatedDiskAreas requires vSphere 9.2 or later with the API enabled and
// a datastore supporting thin and eagerZeroedThick provisioning. It creates
// temporary FCDs and snapshots and deletes them when the test finishes.
func TestQueryAllocatedDiskAreas(t *testing.T) {
	url := os.Getenv("VSLM_VC_URL")
	datacenter := os.Getenv("VSLM_DATACENTER")
	datastore := os.Getenv("VSLM_DATASTORE")
	if url == "" || datacenter == "" || datastore == "" {
		t.Skip("VSLM_VC_URL, VSLM_DATACENTER, and VSLM_DATASTORE must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	u, err := soap.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	vc, err := govmomi.NewClient(ctx, u, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := vc.Logout(ctx); err != nil {
			t.Errorf("logout: %v", err)
		}
	}()

	// Check the product version before creating any test disks or snapshots.
	var major, minor int
	version := vc.ServiceContent.About.Version
	if _, err := fmt.Sscanf(version, "%d.%d", &major, &minor); err != nil {
		t.Fatalf("parse vSphere version %q: %v", version, err)
	}
	if major < 9 || (major == 9 && minor < 2) {
		t.Skipf("QueryAllocatedDiskAreas requires vSphere 9.2 or later, got %s", version)
	}

	finder := find.NewFinder(vc.Client)
	dc, err := finder.Datacenter(ctx, datacenter)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := finder.SetDatacenter(dc).Datastore(ctx, datastore)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClientWithVersion(ctx, vc.Client, "unsupported")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("QueryAllocatedDiskAreas SOAP version: %s", client.Version)
	manager := NewGlobalObjectManager(client)

	const capacityInMB = int64(64)
	const capacity = capacityInMB * 1024 * 1024
	const taskTimeout = 2 * time.Minute
	for _, provisioning := range []types.BaseConfigInfoDiskFileBackingInfoProvisioningType{
		types.BaseConfigInfoDiskFileBackingInfoProvisioningTypeThin,
		types.BaseConfigInfoDiskFileBackingInfoProvisioningTypeEagerZeroedThick,
	} {
		t.Run(string(provisioning), func(t *testing.T) {
			task, err := manager.CreateDisk(ctx, types.VslmCreateSpec{
				Name:         fmt.Sprintf("query-allocated-%s-%d", provisioning, time.Now().UnixNano()),
				CapacityInMB: capacityInMB,
				BackingSpec: &types.VslmCreateSpecDiskFileBackingSpec{
					VslmCreateSpecBackingSpec: types.VslmCreateSpecBackingSpec{Datastore: ds.Reference()},
					ProvisioningType:          string(provisioning),
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			result, err := task.Wait(ctx, taskTimeout)
			if err != nil {
				t.Fatal(err)
			}
			disk := result.(types.VStorageObject)
			id := disk.Config.Id
			var snapshotID types.ID
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 2*taskTimeout)
				defer cancel()
				if snapshotID.Id != "" {
					task, err := manager.DeleteSnapshot(ctx, id, snapshotID)
					if err == nil {
						_, err = task.Wait(ctx, taskTimeout)
					}
					if err != nil {
						t.Errorf("delete snapshot %s of FCD %s: %v", snapshotID.Id, id.Id, err)
					}
				}
				task, err := manager.Delete(ctx, id)
				if err == nil {
					_, err = task.Wait(ctx, taskTimeout)
				}
				if err != nil {
					t.Errorf("delete FCD %s: %v", id.Id, err)
				}
			})

			backing, ok := disk.Config.Backing.(*types.BaseConfigInfoDiskFileBackingInfo)
			if !ok || backing.ProvisioningType != string(provisioning) {
				t.Fatalf("expected %s disk backing, got %+v", provisioning, disk.Config.Backing)
			}
			task, err = manager.CreateSnapshot(ctx, id, "query allocated disk areas")
			if err != nil {
				t.Fatal(err)
			}
			result, err = task.Wait(ctx, taskTimeout)
			if err != nil {
				t.Fatal(err)
			}
			snapshotID = result.(types.ID)

			for offset := int64(0); offset < capacity; {
				info, err := manager.QueryAllocatedDiskAreas(ctx, id, snapshotID, offset, nil)
				if err != nil {
					t.Fatal(err)
				}
				if info.StartOffset != offset || info.Length <= 0 || info.Length > capacity-offset {
					t.Fatalf("invalid examined range at %d: %+v", offset, info)
				}
				end := offset + info.Length
				if provisioning == types.BaseConfigInfoDiskFileBackingInfoProvisioningTypeThin {
					if len(info.ChangedArea) != 0 {
						t.Fatalf("new thin disk has allocated extents: %+v", info.ChangedArea)
					}
				} else {
					sort.Slice(info.ChangedArea, func(i, j int) bool {
						return info.ChangedArea[i].Start < info.ChangedArea[j].Start
					})
					next := offset
					for _, extent := range info.ChangedArea {
						if extent.Start != next || extent.Length <= 0 || extent.Length > end-next {
							t.Fatalf("expected continuous allocation in [%d, %d), got %+v", offset, end, info.ChangedArea)
						}
						next += extent.Length
					}
					if next != end {
						t.Fatalf("eagerZeroedThick allocation ends at %d, want %d", next, end)
					}
				}
				offset = end
			}
		})
	}
}
