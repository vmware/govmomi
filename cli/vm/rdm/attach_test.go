// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package rdm

import (
	"context"
	"strings"
	"testing"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/cli"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25/types"
)

func runAttach(t *testing.T, args ...string) int {
	t.Helper()
	cmd := cli.Commands()["vm.rdm.attach"]
	if cmd == nil {
		t.Fatal("vm.rdm.attach command not registered")
	}
	return cli.Run(args)
}

func TestAttachVMDK(t *testing.T) {
	ctx := context.Background()

	model := simulator.VPX()
	defer model.Remove()
	if err := model.Create(); err != nil {
		t.Fatal(err)
	}

	s := model.Service.NewServer()
	defer s.Close()

	// Find first VM and datastore in the simulated VPX inventory.
	gc, err := govmomi.NewClient(ctx, s.URL, true)
	if err != nil {
		t.Fatal(err)
	}
	f := find.NewFinder(gc.Client, true)
	dc, err := f.DefaultDatacenter(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.SetDatacenter(dc)

	vms, err := f.VirtualMachineList(ctx, "*")
	if err != nil || len(vms) == 0 {
		t.Fatalf("failed to list simulated VMs: %v (count=%d)", err, len(vms))
	}
	vm := vms[0]

	dss, err := f.DatastoreList(ctx, "*")
	if err != nil || len(dss) == 0 {
		t.Fatalf("failed to list simulated datastores: %v (count=%d)", err, len(dss))
	}
	ds := dss[0]

	// Seed existing VMDK descriptor files on the simulated datastore.
	// Note: vcsim validates that the backing file exists when FileOperation is unset.
	fm := object.NewFileManager(gc.Client)
	if err := fm.MakeDirectory(ctx, ds.Path("cluster"), dc, true); err != nil {
		t.Fatalf("failed to create simulated directory: %v", err)
	}
	vdm := object.NewVirtualDiskManager(gc.Client)
	for _, rel := range []string{"cluster/shared-sbd-1.vmdk", "cluster/shared-sbd-2.vmdk"} {
		task, err := vdm.CreateVirtualDisk(ctx, ds.Path(rel), dc, &types.FileBackedVirtualDiskSpec{
			CapacityKb: 1024,
		})
		if err != nil {
			t.Fatalf("failed to seed simulated VMDK %s: %v", rel, err)
		}
		if err := task.Wait(ctx); err != nil {
			t.Fatalf("failed waiting for simulated VMDK %s: %v", rel, err)
		}
	}

	t.Run("missing RDM mapping fails instead of creating a new disk", func(t *testing.T) {
		rc := runAttach(t,
			"vm.rdm.attach",
			"-u", s.URL.String(),
			"-k",
			"-vm", vm.InventoryPath,
			"-ds", ds.Name(),
			"-vmdk", "cluster/does-not-exist.vmdk",
		)
		if rc == 0 {
			t.Fatal("expected non-zero exit when attaching a missing RDM mapping VMDK")
		}
	})

	t.Run("default existing RDM mapping leaves compatibility and diskMode unset", func(t *testing.T) {
		relPath := "cluster/shared-sbd-1.vmdk"
		wantFile := ds.Path(relPath)

		rc := runAttach(t,
			"vm.rdm.attach",
			"-u", s.URL.String(),
			"-k",
			"-vm", vm.InventoryPath,
			"-ds", ds.Name(),
			"-vmdk", relPath,
		)
		if rc != 0 {
			t.Fatalf("vm.rdm.attach -vmdk exited with code %d", rc)
		}

		devices, err := vm.Device(ctx)
		if err != nil {
			t.Fatal(err)
		}

		var found *types.VirtualDiskRawDiskMappingVer1BackingInfo
		for _, dev := range devices {
			disk, ok := dev.(*types.VirtualDisk)
			if !ok {
				continue
			}
			b, ok := disk.Backing.(*types.VirtualDiskRawDiskMappingVer1BackingInfo)
			if ok && b.FileName == wantFile {
				found = b
				break
			}
		}
		if found == nil {
			t.Fatalf("expected attached RDM backing with FileName %q", wantFile)
		}
		if found.CompatibilityMode != "" {
			t.Errorf("CompatibilityMode = %q, want empty", found.CompatibilityMode)
		}
		if found.DiskMode != "" {
			t.Errorf("DiskMode = %q, want empty", found.DiskMode)
		}
		if found.Sharing != "" {
			t.Errorf("Sharing = %q, want empty", found.Sharing)
		}
		if found.Datastore == nil || found.Datastore.Value != ds.Reference().Value {
			t.Errorf("Datastore = %+v, want %+v", found.Datastore, ds.Reference())
		}
	})

	t.Run("full datastore path with virtualMode, mode, and sharing", func(t *testing.T) {
		fullPath := ds.Path("cluster/shared-sbd-2.vmdk")

		rc := runAttach(t,
			"vm.rdm.attach",
			"-u", s.URL.String(),
			"-k",
			"-vm", vm.InventoryPath,
			"-vmdk", fullPath,
			"-compatibility", string(types.VirtualDiskCompatibilityModeVirtualMode),
			"-mode", string(types.VirtualDiskModeIndependent_persistent),
			"-sharing", string(types.VirtualDiskSharingSharingMultiWriter),
		)
		if rc != 0 {
			t.Fatalf("vm.rdm.attach -vmdk (virtualMode) exited with code %d", rc)
		}

		devices, err := vm.Device(ctx)
		if err != nil {
			t.Fatal(err)
		}

		var found *types.VirtualDiskRawDiskMappingVer1BackingInfo
		for _, dev := range devices {
			disk, ok := dev.(*types.VirtualDisk)
			if !ok {
				continue
			}
			b, ok := disk.Backing.(*types.VirtualDiskRawDiskMappingVer1BackingInfo)
			if ok && b.FileName == fullPath {
				found = b
				break
			}
		}
		if found == nil {
			t.Fatalf("expected attached RDM backing with FileName %q", fullPath)
		}
		if found.CompatibilityMode != string(types.VirtualDiskCompatibilityModeVirtualMode) {
			t.Errorf("CompatibilityMode = %q, want virtualMode", found.CompatibilityMode)
		}
		if found.DiskMode != string(types.VirtualDiskModeIndependent_persistent) {
			t.Errorf("DiskMode = %q, want independent_persistent", found.DiskMode)
		}
		if found.Sharing != string(types.VirtualDiskSharingSharingMultiWriter) {
			t.Errorf("Sharing = %q, want sharingMultiWriter", found.Sharing)
		}
	})
}

func TestValidateFlags(t *testing.T) {
	tests := []struct {
		name    string
		cmd     attach
		wantErr string
	}{
		{
			name:    "neither device nor vmdk",
			cmd:     attach{},
			wantErr: "either -device or -vmdk",
		},
		{
			name:    "both device and vmdk",
			cmd:     attach{device: "naa.1", vmdk: "a.vmdk"},
			wantErr: "mutually exclusive",
		},
		{
			name:    "invalid compatibility mode",
			cmd:     attach{vmdk: "a.vmdk", compatMode: "bogus"},
			wantErr: "invalid compatibility mode",
		},
		{
			name:    "invalid disk mode",
			cmd:     attach{vmdk: "a.vmdk", diskMode: "bogus"},
			wantErr: "invalid disk mode",
		},
		{
			name:    "invalid sharing mode",
			cmd:     attach{vmdk: "a.vmdk", sharing: "bogus"},
			wantErr: "invalid sharing mode",
		},
		{
			name:    "mode rejected with physicalMode",
			cmd:     attach{vmdk: "a.vmdk", compatMode: "physicalMode", diskMode: "persistent"},
			wantErr: "only supported for virtualMode",
		},
		{
			name:    "compatibility rejected with device",
			cmd:     attach{device: "naa.1", compatMode: "virtualMode"},
			wantErr: "only supported with -vmdk",
		},
		{
			name:    "valid device mode with sharing",
			cmd:     attach{device: "naa.1", sharing: "sharingMultiWriter"},
			wantErr: "",
		},
		{
			name:    "valid vmdk mode minimal",
			cmd:     attach{vmdk: "cluster/rdm.vmdk"},
			wantErr: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cmd.validateFlags()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
