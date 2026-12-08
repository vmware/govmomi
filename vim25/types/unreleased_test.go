// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package types_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
	"github.com/vmware/govmomi/vim25/xml"
)

func TestPodVMInfo(t *testing.T) {
	simulator.Test(func(ctx context.Context, c *vim25.Client) {
		host := simulator.Map(ctx).Any("HostSystem").(*simulator.HostSystem)

		host.Runtime.PodVMInfo = &types.PodVMInfo{
			HasPageSharingPodVM: true,
			PodVMOverheadInfo: types.PodVMOverheadInfo{
				PodVMOverheadWithoutPageSharing: int32(50),
				PodVMOverheadWithPageSharing:    int32(25),
			},
		}

		var props mo.HostSystem
		pc := property.DefaultCollector(c)
		err := pc.RetrieveOne(ctx, host.Self, []string{"runtime"}, &props)
		if err != nil {
			t.Fatal(err)
		}

		if *props.Runtime.PodVMInfo != *host.Runtime.PodVMInfo {
			t.Errorf("%#v", props.Runtime.PodVMInfo)
		}
	})
}

// TestExtensionCompatibilityConstraint verifies the read-back property
// config.extensionCompatibilityConstraint round-trips through the
// PropertyCollector (as config.managedBy does), and that the request-side
// write/bypass fields on ConfigSpec and RelocateSpec serialize.
func TestExtensionCompatibilityConstraint(t *testing.T) {
	set := &types.VirtualMachineExtensionCompatibilityConstraintSet{
		Constraint: []types.VirtualMachineExtensionCompatibilityConstraint{
			{
				ConstraintName: "pool-invariant",
				ConstraintType: string(types.VirtualMachineExtensionCompatibilityConstraintTypePOOL),
				ConstraintKind: string(types.VirtualMachineExtensionCompatibilityConstraintKindINVARIANT),
			},
		},
	}

	// Read-back path via PropertyCollector.
	simulator.Test(func(ctx context.Context, c *vim25.Client) {
		vm := simulator.Map(ctx).Any("VirtualMachine").(*simulator.VirtualMachine)
		vm.Config.ExtensionCompatibilityConstraint = set

		var props mo.VirtualMachine
		pc := property.DefaultCollector(c)
		if err := pc.RetrieveOne(ctx, vm.Self, []string{"config"}, &props); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(props.Config.ExtensionCompatibilityConstraint, set) {
			t.Errorf("config.extensionCompatibilityConstraint: %#v", props.Config.ExtensionCompatibilityConstraint)
		}
	})

	// Request-side write + bypass fields (vcsim does not persist these); assert
	// they serialize, and in VMODL sequence order: vpxd parses a DataObject
	// with a forward cursor over the property list, so an element emitted
	// after a later-declared property (e.g. vmProfile) is rejected with
	// "Unexpected element tag".
	skip := true
	b, err := xml.Marshal(types.VirtualMachineConfigSpec{
		ManagedBy:                        &types.ManagedByInfo{ExtensionKey: "ext", Type: "t"},
		ExtensionCompatibilityConstraint: set,
		SkipExtensionCompatibilityChecks: &skip,
		MemoryReservationLockedToMax:     &skip,
		VmProfile:                        []types.BaseVirtualMachineProfileSpec{&types.VirtualMachineDefaultProfileSpec{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pool-invariant", "POOL", "INVARIANT"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("expected %q in marshaled ConfigSpec:\n%s", want, b)
		}
	}
	prev := -1
	for _, name := range []string{
		"managedBy", "extensionCompatibilityConstraint", "skipExtensionCompatibilityChecks",
		"memoryReservationLockedToMax", "vmProfile",
	} {
		i := strings.Index(string(b), "<"+name)
		if i < 0 {
			t.Fatalf("expected %q in marshaled ConfigSpec:\n%s", name, b)
		}
		if i <= prev {
			t.Errorf("%q emitted out of VMODL order in marshaled ConfigSpec:\n%s", name, b)
		}
		prev = i
	}

	if b, err = xml.Marshal(types.VirtualMachineRelocateSpec{SkipExtensionCompatibilityChecks: &skip}); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(b), "skipExtensionCompatibilityChecks") {
		t.Errorf("expected skipExtensionCompatibilityChecks in RelocateSpec:\n%s", b)
	}
}

// TestVirtualMachineComputePolicies verifies the read-back property
// computePolicies round-trips through the PropertyCollector as a boxed
// ArrayOfVirtualMachineComputePolicyInfo.
func TestVirtualMachineComputePolicies(t *testing.T) {
	simulator.Test(func(ctx context.Context, c *vim25.Client) {
		vms := simulator.Map(ctx).All("VirtualMachine")
		if len(vms) < 2 {
			t.Fatalf("need at least 2 VMs, have %d", len(vms))
		}

		want := []types.VirtualMachineComputePolicyInfo{
			{PolicyId: "policy-compliant", ComplianceStatus: "COMPLIANT"},
			{PolicyId: "policy-not-compliant", ComplianceStatus: "NOT_COMPLIANT"},
		}
		vm := vms[0].(*simulator.VirtualMachine)
		vm.ComputePolicies = want

		pc := property.DefaultCollector(c)

		var props mo.VirtualMachine
		if err := pc.RetrieveOne(ctx, vm.Self, []string{"computePolicies"}, &props); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(props.ComputePolicies, want) {
			t.Errorf("computePolicies: %#v", props.ComputePolicies)
		}

		// A VM without any policies has an empty property.
		props = mo.VirtualMachine{}
		other := vms[1].(*simulator.VirtualMachine)
		if err := pc.RetrieveOne(ctx, other.Self, []string{"computePolicies"}, &props); err != nil {
			t.Fatal(err)
		}
		if len(props.ComputePolicies) != 0 {
			t.Errorf("computePolicies: %#v, want none", props.ComputePolicies)
		}
	})
}

func TestVirtualMachineDirectBootInfo(t *testing.T) {
	yes := true
	in := types.VirtualMachineConfigSpec{
		DirectBootInfo: &types.VirtualMachineDirectBootInfo{
			LinuxImage: &types.VirtualMachineDirectBootInfoImageSpec{
				Path:   "[ds] vm/vmlinuz",
				Shared: &yes,
			},
			Initrds: []types.VirtualMachineDirectBootInfoImageSpec{
				{Path: "[ds] vm/initrd.img", Shared: &yes, Checksum: "abc"},
			},
			InitrdPagesShared: &yes,
			Cmdline:           []string{"console=ttyS0", "quiet"},
			Initargs:          []string{"--debug"},
		},
	}

	for _, name := range []string{"VirtualMachineDirectBootInfo", "VirtualMachineDirectBootInfoImageSpec"} {
		if _, ok := types.TypeFunc()(name); !ok {
			t.Errorf("type %s not registered", name)
		}
	}

	b, err := xml.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	x := string(b)
	for _, s := range []string{
		"<directBootInfo>", "<linuxImage>", "<path>[ds] vm/vmlinuz</path>",
		"<initrds>", "<checksum>abc</checksum>",
		"<initrdPagesShared>true</initrdPagesShared>",
		"<cmdline>console=ttyS0</cmdline>", "<initargs>--debug</initargs>",
	} {
		if !strings.Contains(x, s) {
			t.Errorf("missing %q in %s", s, x)
		}
	}
	// unset optional fields must be omitted
	if strings.Contains(x, "defaultInitrds") {
		t.Errorf("unexpected defaultInitrds in %s", x)
	}

	var out types.VirtualMachineConfigSpec
	if err := xml.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in.DirectBootInfo, out.DirectBootInfo) {
		t.Errorf("round trip mismatch:\n%#v\n%#v", in.DirectBootInfo, out.DirectBootInfo)
	}

	// ConfigInfo carries the same field.
	info := types.VirtualMachineConfigInfo{DirectBootInfo: in.DirectBootInfo}
	if b, err = xml.Marshal(info); err != nil || !strings.Contains(string(b), "<directBootInfo>") {
		t.Errorf("ConfigInfo: %v %s", err, b)
	}
}
