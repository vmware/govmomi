// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package simulator

import (
	"context"
	"log"
	"sync"
	"testing"

	"github.com/vmware/govmomi/vim25"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25/methods"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

func TestContainerViewVPX(t *testing.T) {
	ctx := context.Background()

	m := VPX()
	m.Datacenter = 3
	m.Folder = 2
	m.Pool = 1
	m.App = 1
	m.Pod = 1

	defer m.Remove()

	err := m.Create()
	if err != nil {
		t.Fatal(err)
	}

	s := m.Service.NewServer()
	defer s.Close()

	c, err := govmomi.NewClient(ctx, s.URL, true)
	if err != nil {
		t.Fatal(err)
	}

	v := view.NewManager(c.Client)
	root := c.Client.ServiceContent.RootFolder

	// test container type validation
	_, err = v.CreateContainerView(ctx, v.Reference(), nil, false)
	if err == nil {
		t.Fatal("expected error")
	}

	// test container value validation
	_, err = v.CreateContainerView(ctx, types.ManagedObjectReference{Value: "enoent"}, nil, false)
	if err == nil {
		t.Fatal("expected error")
	}

	// test types validation
	_, err = v.CreateContainerView(ctx, root, []string{"enoent"}, false)
	if err == nil {
		t.Fatal("expected error")
	}

	vapp := object.NewVirtualApp(c.Client, m.Map().Any("VirtualApp").Reference())

	count := m.Count()

	tests := []struct {
		root    types.ManagedObjectReference
		recurse bool
		kinds   []string
		expect  int
	}{
		{root, false, nil, m.Datacenter - m.Folder + m.Folder},
		{root, true, nil, count.total - 1},                             // not including the root Folder
		{root, true, []string{"ManagedEntity"}, count.total - 1},       // not including the root Folder
		{root, true, []string{"Folder"}, count.Folder + count.Pod - 1}, // not including the root Folder
		{root, false, []string{"HostSystem"}, 0},
		{root, true, []string{"HostSystem"}, count.Host},
		{root, false, []string{"Datacenter"}, m.Datacenter - m.Folder},
		{root, true, []string{"Datacenter"}, count.Datacenter},
		{root, true, []string{"Datastore"}, count.Datastore},
		{root, true, []string{"VirtualMachine"}, count.Machine},
		{root, true, []string{"ResourcePool"}, count.Pool + count.App},
		{root, true, []string{"VirtualApp"}, count.App},
		{vapp.Reference(), true, []string{"VirtualMachine"}, m.Machine},
		{root, true, []string{"ClusterComputeResource"}, count.Cluster},
		{root, true, []string{"ComputeResource"}, (m.Cluster + m.Host) * m.Datacenter},
		{root, true, []string{"DistributedVirtualSwitch"}, count.Datacenter},
		{root, true, []string{"DistributedVirtualPortgroup"}, count.Portgroup},
		{root, true, []string{"Network"}, count.Portgroup + m.Datacenter},
		{root, true, []string{"OpaqueNetwork"}, 0},
		{root, true, []string{"StoragePod"}, m.Pod * m.Datacenter},
	}

	pc := property.DefaultCollector(c.Client)

	for i, test := range tests {
		cv, err := v.CreateContainerView(ctx, test.root, test.kinds, test.recurse)
		if err != nil {
			t.Fatal(err)
		}

		var mcv mo.ContainerView
		err = pc.RetrieveOne(ctx, cv.Reference(), nil, &mcv)
		if err != nil {
			t.Fatal(err)
		}

		n := len(mcv.View)

		if n != test.expect {
			t.Errorf("%d: %d != %d", i, n, test.expect)
		}

		err = cv.Destroy(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestViewManager_CreateContainerView(t *testing.T) {
	m := VPX()
	m.Datacenter = 10 // smaller numbers than this sometimes fail to trigger the DATA RACE
	m.Datastore = 10
	err := m.Run(func(ctx context.Context, client *vim25.Client) (err error) {
		manager := view.NewManager(client)
		datacenterView, err := manager.CreateContainerView(ctx, client.ServiceContent.RootFolder, []string{"Datacenter"}, true)
		if err != nil {
			return err
		}
		defer datacenterView.Destroy(ctx)
		var datacenterList []mo.Datacenter
		err = datacenterView.Retrieve(ctx, []string{"Datacenter"}, []string{"name", "datastoreFolder"}, &datacenterList)
		if err != nil {
			return err
		}
		var getDataStores = func(dc mo.Datacenter) (dsNames []string, err error) {
			dataStoreView, err := manager.CreateContainerView(ctx, dc.DatastoreFolder, []string{"Datastore"}, true)
			if err != nil {
				return dsNames, err
			}
			defer dataStoreView.Destroy(ctx)
			var dsList []mo.Datastore
			err = dataStoreView.Retrieve(ctx, []string{"Datastore"}, []string{"name"}, &dsList)
			if err != nil {
				return dsNames, err
			}
			for _, ds := range dsList {
				dsNames = append(dsNames, ds.Name)
			}
			return dsNames, err
		}
		wg := &sync.WaitGroup{}
		mtx := sync.Mutex{}
		var datastores [][]string
		wg.Add(len(datacenterList))
		for _, dc := range datacenterList {
			go func(ref mo.Datacenter) {
				defer wg.Done()
				ds, err := getDataStores(ref)
				if err != nil {
					return
				}
				mtx.Lock()
				datastores = append(datastores, ds)
				mtx.Unlock()
			}(dc)
		}
		wg.Wait()
		if len(datastores) != m.Datacenter {
			t.Errorf("Invalid number of datacenters: %d", len(datastores))
		} else {
			if len(datastores[0]) != m.Datastore {
				t.Errorf("Invalid number of datastores per datacenter: %d", len(datastores[0]))
			}
		}
		return nil
	})
	if err != nil {
		t.Errorf("Failed to run simulation: %s", err.Error())
	}
}

func TestContainerViewConcurrentFolderUpdates(t *testing.T) {
	ctx := NewContext()
	writer := *ctx // Concurrent requests must have separate lock ownership.
	dc := new(mo.Datacenter)
	ctx.Map.Put(dc)
	root, folder := new(mo.Folder), new(mo.Folder)
	ctx.Map.PutEntity(dc, root)
	folderPutChild(ctx, root, folder)
	stable := new(mo.VirtualMachine)
	folderPutChild(ctx, root, stable)
	vms := []*mo.VirtualMachine{new(mo.VirtualMachine), new(mo.VirtualMachine)}
	for _, vm := range vms {
		folderPutChild(ctx, folder, vm)
	}

	manager := new(ViewManager)
	manager.init(ctx.Map)
	req := &types.CreateContainerView{
		Container: root.Reference(),
		Type:      []string{"VirtualMachine"},
		Recursive: true,
	}

	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			vm := vms[i%len(vms)]
			// Rotate the first child to the end. Removal overwrites the
			// backing array; insertion also updates existing view handlers.
			folderRemoveReference(&writer, folder, vm.Reference())
			folderPutChild(&writer, folder, vm)
		}
	}()
	defer func() {
		close(stop)
		<-done
	}()

	for i := 0; i < 1000; i++ {
		body := manager.CreateContainerView(ctx, req).(*methods.CreateContainerViewBody)
		if body.Fault() != nil {
			t.Fatal(body.Fault())
		}
		v := ctx.Session.Get(body.Res.Returnval).(*ContainerView)
		ctx.WithLock(v, func() {
			if FindReference(v.View, stable.Reference()) == nil {
				t.Error("view is missing the stable VM")
			}
			for _, ref := range v.View {
				if ref != stable.Reference() && ref != vms[0].Reference() && ref != vms[1].Reference() {
					t.Errorf("unexpected view member: %v", ref)
				}
			}
			// SOAP dispatch also holds the view lock during DestroyView.
			v.DestroyView(ctx, &types.DestroyView{This: body.Res.Returnval})
		})
	}
}

func TestListViewModify(t *testing.T) {
	Test(func(ctx context.Context, c *vim25.Client) {
		list, err := view.NewManager(c).CreateListView(ctx, nil)
		if err != nil {
			log.Fatal(err)
		}

		defer list.Destroy(ctx)

		add := []types.ManagedObjectReference{
			c.ServiceContent.RootFolder,
			{Type: "Folder", Value: "invalid"},
		}

		refs, err := list.Add(ctx, add)
		if err != nil {
			log.Fatal(err)
		}

		if len(refs) != 1 {
			t.Errorf("unresolved refs=%s", refs)
		}

		refs, err = list.Remove(ctx, add)
		if err != nil {
			log.Fatal(err)
		}

		if len(refs) != 0 {
			t.Errorf("unresolved refs=%s", refs)
		}
	})
}

func TestListViewResetOnlyReportsNewObjects(t *testing.T) {
	Test(func(ctx context.Context, c *vim25.Client) {
		cv, err := view.NewManager(c).CreateContainerView(ctx, c.ServiceContent.RootFolder, []string{"VirtualMachine"}, true)
		if err != nil {
			t.Fatal(err)
		}
		vms, err := cv.Find(ctx, []string{"VirtualMachine"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(vms) < 3 {
			t.Fatalf("need 3 VMs, have %d", len(vms))
		}

		list, err := view.NewManager(c).CreateListView(ctx, vms[:2])
		if err != nil {
			t.Fatal(err)
		}

		pc, err := property.DefaultCollector(c).Create(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = pc.Destroy(ctx) }()

		// Same shape as view.TaskView: objects via the ListView, plus a
		// directly watched object that is not part of the traversal.
		filter := new(property.WaitFilter).
			Add(list.Reference(), "VirtualMachine", []string{"name"}, list.TraversalSpec()).
			Add(c.ServiceContent.RootFolder, "Folder", []string{"name"})
		if _, err = pc.CreateFilter(ctx, filter.CreateFilter); err != nil {
			t.Fatal(err)
		}

		enters := func(version string) ([]types.ManagedObjectReference, string) {
			res, err := methods.WaitForUpdatesEx(ctx, c, &types.WaitForUpdatesEx{
				This:    pc.Reference(),
				Version: version,
				Options: &types.WaitOptions{MaxWaitSeconds: types.NewInt32(1)},
			})
			if err != nil {
				t.Fatal(err)
			}
			if res.Returnval == nil {
				return nil, version
			}
			var refs []types.ManagedObjectReference
			for _, fs := range res.Returnval.FilterSet {
				for _, o := range fs.ObjectSet {
					if o.Kind == types.ObjectUpdateKindEnter {
						refs = append(refs, o.Obj)
					}
				}
			}
			return refs, res.Returnval.Version
		}

		initial, v := enters("")
		if len(initial) != 3 {
			t.Fatalf("initial enter=%v", initial)
		}

		// Reset the ListView with the same 2 VMs plus a new one:
		// only the new VM should be reported, not every object again.
		if _, err = list.Reset(ctx, vms[:3]); err != nil {
			t.Fatal(err)
		}

		updated, _ := enters(v)
		if len(updated) != 1 || updated[0] != vms[2] {
			t.Errorf("after reset enter=%v, want only %s", updated, vms[2])
		}
	})
}
