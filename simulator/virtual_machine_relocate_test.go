// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package simulator

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vmware/govmomi/event"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

type relocationEventPlacement struct {
	name   string
	host   types.HostEventArgument
	ds     types.DatastoreEventArgument
	dc     types.DatacenterEventArgument
	folder types.ManagedObjectReference
	pool   types.ManagedObjectReference
}

func setupRelocationEventTest(t *testing.T, ctx context.Context, c *vim25.Client) (
	*object.VirtualMachine, []relocationEventPlacement,
) {
	t.Helper()
	finder := find.NewFinder(c)
	dc, err := finder.Datacenter(ctx, "DC0")
	require.NoError(t, err)
	finder.SetDatacenter(dc)
	vm, err := finder.VirtualMachine(ctx, "DC0_C0_RP0_VM0")
	require.NoError(t, err)

	placement := func(name, dcName, hostName, dsName string) relocationEventPlacement {
		t.Helper()
		dc, err := finder.Datacenter(ctx, dcName)
		require.NoError(t, err)
		finder.SetDatacenter(dc)
		host, err := finder.HostSystem(ctx, hostName)
		require.NoError(t, err)
		ds, err := finder.Datastore(ctx, dsName)
		require.NoError(t, err)
		folders, err := dc.Folders(ctx)
		require.NoError(t, err)
		pool, err := host.ResourcePool(ctx)
		require.NoError(t, err)

		return relocationEventPlacement{
			name: name,
			host: types.HostEventArgument{
				Host: host.Reference(), EntityEventArgument: types.EntityEventArgument{Name: host.Name()},
			},
			ds: types.DatastoreEventArgument{
				Datastore: ds.Reference(), EntityEventArgument: types.EntityEventArgument{Name: ds.Name()},
			},
			dc: types.DatacenterEventArgument{
				Datacenter: dc.Reference(), EntityEventArgument: types.EntityEventArgument{Name: dc.Name()},
			},
			folder: folders.VmFolder.Reference(),
			pool:   pool.Reference(),
		}
	}

	// The first entry is VM0's initial placement in this model; the rest are successive destinations.
	return vm, []relocationEventPlacement{
		placement("initial", "DC0", "DC0_C0_H0", "LocalDS_0"),
		placement("host", "DC0", "DC0_C0_H1", "LocalDS_0"),
		placement("successive-host", "DC0", "DC0_C0_H2", "LocalDS_0"),
		placement("datastore", "DC0", "DC0_C0_H2", "LocalDS_1"),
		placement("host-and-datastore", "DC0", "DC0_C0_H0", "LocalDS_0"),
		placement("datacenter", "DC1", "DC1_C0_H0", "LocalDS_0"),
	}
}

func TestRelocateVMEvents(t *testing.T) {
	model := VPX()
	model.Host = 0
	model.Datacenter = 2
	model.Datastore = 2
	model.Machine = 1

	Test(func(ctx context.Context, c *vim25.Client) {
		vm, placements := setupRelocationEventTest(t, ctx, c)
		source := placements[0]
		manager := event.NewManager(c)

		for step, dest := range placements[1:] {
			if !t.Run(dest.name, func(t *testing.T) {
				// Omit unchanged fields so host-only and datastore-only moves exercise distinct paths.
				spec := types.VirtualMachineRelocateSpec{}
				if dest.host != source.host {
					spec.Host = types.NewReference(dest.host.Host)
				}
				if dest.ds != source.ds {
					spec.Datastore = types.NewReference(dest.ds.Datastore)
				}
				if dest.dc != source.dc {
					spec.Folder = types.NewReference(dest.folder)
					spec.Pool = types.NewReference(dest.pool)
				}
				task, err := vm.Relocate(ctx, spec, types.VirtualMachineMovePriorityDefaultPriority)
				require.NoError(t, err)
				require.NoError(t, task.Wait(ctx))

				var state mo.VirtualMachine
				require.NoError(t, vm.Properties(ctx, vm.Reference(), []string{"runtime", "datastore"}, &state))
				assert.Equal(t, dest.host.Host, *state.Runtime.Host)
				assert.Equal(t, []types.ManagedObjectReference{dest.ds.Datastore}, state.Datastore)

				events, err := manager.QueryEvents(ctx, types.EventFilterSpec{
					Entity: &types.EventFilterSpecByEntity{
						Entity: vm.Reference(), Recursion: types.EventFilterSpecRecursionOptionSelf,
					},
					EventTypeId: []string{"VmMigratedEvent"},
				})
				require.NoError(t, err)
				require.Len(t, events, step+1)
				sort.Slice(events, func(i, j int) bool { return events[i].GetEvent().Key < events[j].GetEvent().Key })

				// Recheck the entire history: later moves must not rewrite earlier event context.
				// Event i describes the transition from placements[i] to placements[i+1].
				for i, base := range events {
					e := base.(*types.VmMigratedEvent)
					from, to := placements[i], placements[i+1]
					assert.Equal(t, from.host, e.SourceHost)
					assert.Equal(t, &from.ds, e.SourceDatastore)
					assert.Equal(t, &from.dc, e.SourceDatacenter)
					assert.Equal(t, &to.host, e.Host)
					assert.Equal(t, &to.ds, e.Ds)
					assert.Equal(t, &to.dc, e.Datacenter)
					assert.Equal(t, vm.Reference(), e.Vm.Vm)
					assert.Equal(t, vm.Name(), e.Vm.Name)
				}
				source = dest
			}) {
				return
			}
		}
	}, model)
}
