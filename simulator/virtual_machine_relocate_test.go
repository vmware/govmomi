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
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

func TestRelocateVMEvents(t *testing.T) {
	model := VPX()
	model.Host = 0
	model.Datacenter = 2
	model.Datastore = 2
	model.Machine = 1

	Test(func(ctx context.Context, c *vim25.Client) {
		finder := find.NewFinder(c)
		dc, err := finder.Datacenter(ctx, "DC0")
		require.NoError(t, err)
		finder.SetDatacenter(dc)

		vm, err := finder.VirtualMachine(ctx, "DC0_C0_RP0_VM0")
		require.NoError(t, err)
		hosts, err := finder.HostSystemList(ctx, "*")
		require.NoError(t, err)
		require.Len(t, hosts, 3)
		datastores, err := finder.DatastoreList(ctx, "*")
		require.NoError(t, err)
		require.Len(t, datastores, 2)

		type placement struct {
			host types.HostEventArgument
			ds   types.DatastoreEventArgument
			dc   types.DatacenterEventArgument
		}
		var state mo.VirtualMachine
		require.NoError(t, vm.Properties(ctx, vm.Reference(), []string{"runtime", "datastore"}, &state))
		source := placement{
			dc: types.DatacenterEventArgument{
				Datacenter: dc.Reference(), EntityEventArgument: types.EntityEventArgument{Name: dc.Name()},
			},
		}
		var otherHosts []types.HostEventArgument
		for _, host := range hosts {
			arg := types.HostEventArgument{
				Host: host.Reference(), EntityEventArgument: types.EntityEventArgument{Name: host.Name()},
			}
			if arg.Host == *state.Runtime.Host {
				source.host = arg
			} else {
				otherHosts = append(otherHosts, arg)
			}
		}
		var otherDatastore types.DatastoreEventArgument
		for _, ds := range datastores {
			arg := types.DatastoreEventArgument{
				Datastore: ds.Reference(), EntityEventArgument: types.EntityEventArgument{Name: ds.Name()},
			}
			if arg.Datastore == state.Datastore[0] {
				source.ds = arg
			} else {
				otherDatastore = arg
			}
		}

		destDC, err := finder.Datacenter(ctx, "DC1")
		require.NoError(t, err)
		finder.SetDatacenter(destDC)
		destHost, err := finder.HostSystem(ctx, "DC1_C0_H0")
		require.NoError(t, err)
		destDS, err := finder.Datastore(ctx, source.ds.Name)
		require.NoError(t, err)
		folders, err := destDC.Folders(ctx)
		require.NoError(t, err)
		pool, err := destHost.ResourcePool(ctx)
		require.NoError(t, err)

		steps := []struct {
			name string
			dest placement
		}{
			{"host", placement{otherHosts[0], source.ds, source.dc}},
			{"successive-host", placement{otherHosts[1], source.ds, source.dc}},
			{"datastore", placement{otherHosts[1], otherDatastore, source.dc}},
			{"host-and-datastore", source},
			{"datacenter", placement{
				host: types.HostEventArgument{
					Host: destHost.Reference(), EntityEventArgument: types.EntityEventArgument{Name: destHost.Name()},
				},
				ds: types.DatastoreEventArgument{
					Datastore: destDS.Reference(), EntityEventArgument: types.EntityEventArgument{Name: destDS.Name()},
				},
				dc: types.DatacenterEventArgument{
					Datacenter: destDC.Reference(), EntityEventArgument: types.EntityEventArgument{Name: destDC.Name()},
				},
			}},
		}
		manager := event.NewManager(c)
		var history []struct{ source, dest placement }
		for _, step := range steps {
			if !t.Run(step.name, func(t *testing.T) {
				spec := types.VirtualMachineRelocateSpec{}
				if step.dest.host != source.host {
					spec.Host = types.NewReference(step.dest.host.Host)
				}
				if step.dest.ds != source.ds {
					spec.Datastore = types.NewReference(step.dest.ds.Datastore)
				}
				if step.dest.dc != source.dc {
					spec.Folder = types.NewReference(folders.VmFolder.Reference())
					spec.Pool = types.NewReference(pool.Reference())
				}
				task, err := vm.Relocate(ctx, spec, types.VirtualMachineMovePriorityDefaultPriority)
				require.NoError(t, err)
				require.NoError(t, task.Wait(ctx))

				require.NoError(t, vm.Properties(ctx, vm.Reference(), []string{"runtime", "summary.runtime", "datastore"}, &state))
				assert.Equal(t, step.dest.host.Host, *state.Runtime.Host)
				assert.Equal(t, step.dest.host.Host, *state.Summary.Runtime.Host)
				assert.Equal(t, []types.ManagedObjectReference{step.dest.ds.Datastore}, state.Datastore)
				assert.Equal(t, types.VirtualMachinePowerStatePoweredOn, state.Runtime.PowerState)

				history = append(history, struct{ source, dest placement }{source, step.dest})
				events, err := manager.QueryEvents(ctx, types.EventFilterSpec{
					Entity: &types.EventFilterSpecByEntity{
						Entity: vm.Reference(), Recursion: types.EventFilterSpecRecursionOptionSelf,
					},
					EventTypeId: []string{"VmMigratedEvent"},
				})
				require.NoError(t, err)
				require.Len(t, events, len(history))
				sort.Slice(events, func(i, j int) bool { return events[i].GetEvent().Key < events[j].GetEvent().Key })
				for i, base := range events {
					e := base.(*types.VmMigratedEvent)
					want := history[i]
					assert.Equal(t, want.source.host, e.SourceHost)
					assert.Equal(t, &want.source.ds, e.SourceDatastore)
					assert.Equal(t, &want.source.dc, e.SourceDatacenter)
					assert.Equal(t, &want.dest.host, e.Host)
					assert.Equal(t, &want.dest.ds, e.Ds)
					assert.Equal(t, &want.dest.dc, e.Datacenter)
					assert.Equal(t, vm.Reference(), e.Vm.Vm)
					assert.Equal(t, vm.Name(), e.Vm.Name)
				}
				source = step.dest
			}) {
				return
			}
		}
	}, model)
}
