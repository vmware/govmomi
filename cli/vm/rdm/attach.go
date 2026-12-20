// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package rdm

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/vmware/govmomi/cli"
	"github.com/vmware/govmomi/cli/flags"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/vim25/types"
)

var (
	compatModes  = types.VirtualDiskCompatibilityMode("").Strings()
	diskModes    = types.VirtualDiskMode("").Strings()
	sharingModes = types.VirtualDiskSharing("").Strings()
)

type attach struct {
	*flags.DatastoreFlag
	*flags.VirtualMachineFlag

	device     string
	vmdk       string
	controller string
	compatMode string
	diskMode   string
	sharing    string
}

func init() {
	cli.Register("vm.rdm.attach", &attach{})
}

func (cmd *attach) Register(ctx context.Context, f *flag.FlagSet) {
	cmd.DatastoreFlag, ctx = flags.NewDatastoreFlag(ctx)
	cmd.DatastoreFlag.Register(ctx, f)
	cmd.VirtualMachineFlag, ctx = flags.NewVirtualMachineFlag(ctx)
	cmd.VirtualMachineFlag.Register(ctx, f)

	f.StringVar(&cmd.device, "device", "", "Device Name")
	f.StringVar(&cmd.vmdk, "vmdk", "", "Existing RDM mapping VMDK path")
	f.StringVar(&cmd.controller, "controller", "", "SCSI controller name")
	f.StringVar(&cmd.compatMode, "compatibility", "",
		fmt.Sprintf("Compatibility mode for -vmdk (%s; leave unset for existing RDM)", strings.Join(compatModes, "|")))
	f.StringVar(&cmd.diskMode, "mode", "",
		fmt.Sprintf("Disk mode for virtualMode -vmdk (%s)", strings.Join(diskModes, "|")))
	f.StringVar(&cmd.sharing, "sharing", "", fmt.Sprintf("Sharing (%s)", strings.Join(sharingModes, "|")))
}

func (cmd *attach) Description() string {
	return `Attach DEVICE or existing RDM mapping VMDK to VM with RDM.

Specify either -device to create a new physical-mode RDM mapping for a raw LUN,
or -vmdk to attach an existing RDM mapping VMDK file (without recreating it).

Examples:
  govc vm.rdm.attach -vm VM -device /vmfs/devices/disks/naa.000000000000000000000000000000000
  govc vm.rdm.attach -vm VM -ds DS -vmdk path/to/mapping.vmdk
  govc vm.rdm.attach -vm VM -vmdk "[DS] path/to/shared-rdm.vmdk" -sharing sharingMultiWriter`
}

func (cmd *attach) Process(ctx context.Context) error {
	if err := cmd.DatastoreFlag.Process(ctx); err != nil {
		return err
	}
	if err := cmd.VirtualMachineFlag.Process(ctx); err != nil {
		return err
	}
	return nil
}

func (cmd *attach) validateFlags() error {
	switch {
	case cmd.device == "" && cmd.vmdk == "":
		return fmt.Errorf("error: either -device or -vmdk must be specified")
	case cmd.device != "" && cmd.vmdk != "":
		return fmt.Errorf("error: -device and -vmdk are mutually exclusive")
	case cmd.compatMode != "" && !slices.Contains(compatModes, cmd.compatMode):
		return fmt.Errorf("invalid compatibility mode %q (expected one of: %s)",
			cmd.compatMode, strings.Join(compatModes, ", "))
	case cmd.diskMode != "" && !slices.Contains(diskModes, cmd.diskMode):
		return fmt.Errorf("invalid disk mode %q (expected one of: %s)",
			cmd.diskMode, strings.Join(diskModes, ", "))
	case cmd.sharing != "" && !slices.Contains(sharingModes, cmd.sharing):
		return fmt.Errorf("invalid sharing mode %q (expected one of: %s)",
			cmd.sharing, strings.Join(sharingModes, ", "))
	case cmd.device != "" && (cmd.compatMode != "" || cmd.diskMode != ""):
		return fmt.Errorf("error: -compatibility and -mode are only supported with -vmdk")
	case cmd.diskMode != "" && cmd.compatMode == string(types.VirtualDiskCompatibilityModePhysicalMode):
		return fmt.Errorf("error: -mode is only supported for virtualMode raw disk mappings")
	}
	return nil
}

func (cmd *attach) attachVMDK(ctx context.Context, vm *object.VirtualMachine, devices object.VirtualDeviceList,
	controller *types.VirtualSCSIController) error {
	var p object.DatastorePath
	fileName := cmd.vmdk
	if p.FromString(cmd.vmdk) {
		if !cmd.DatastoreFlag.IsSet() {
			cmd.DatastoreFlag.Name = p.Datastore
		}
	}

	ds, err := cmd.Datastore()
	if err != nil {
		return err
	}
	if !p.FromString(cmd.vmdk) {
		fileName = ds.Path(cmd.vmdk)
	}

	dsRef := ds.Reference()
	backing := types.VirtualDiskRawDiskMappingVer1BackingInfo{
		VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{
			FileName:  fileName,
			Datastore: &dsRef,
		},
		CompatibilityMode: cmd.compatMode,
		DiskMode:          cmd.diskMode,
		Sharing:           cmd.sharing,
	}

	device := types.VirtualDisk{
		VirtualDevice: types.VirtualDevice{
			Backing: &backing,
		},
	}
	devices.AssignController(&device, controller)

	spec := types.VirtualMachineConfigSpec{
		DeviceChange: []types.BaseVirtualDeviceConfigSpec{
			&types.VirtualDeviceConfigSpec{
				Device:    &device,
				Operation: types.VirtualDeviceConfigSpecOperationAdd,
			},
		},
	}

	task, err := vm.Reconfigure(ctx, spec)
	if err != nil {
		return err
	}

	if err := task.Wait(ctx); err != nil {
		return fmt.Errorf("error adding RDM mapping %s: %w", fileName, err)
	}
	return nil
}

// This piece of code was developed mainly thanks to the project govmax on github.com
// This file in particular https://github.com/codedellemc/govmax/blob/master/api/v1/vmomi.go
func (cmd *attach) Run(ctx context.Context, f *flag.FlagSet) error {
	if err := cmd.validateFlags(); err != nil {
		return err
	}

	vm, err := cmd.VirtualMachine()
	if err != nil {
		return err
	}

	if vm == nil {
		return flag.ErrHelp
	}

	devices, err := vm.Device(ctx)
	if err != nil {
		return err
	}

	controller, err := devices.FindSCSIController(cmd.controller)
	if err != nil {
		return err
	}

	if cmd.vmdk != "" {
		return cmd.attachVMDK(ctx, vm, devices, controller)
	}

	vmConfigOptions, err := queryConfigTarget(ctx, vm)
	if err != nil {
		return err
	}

	for _, scsiDisk := range vmConfigOptions.ScsiDisk {
		if !strings.Contains(scsiDisk.Disk.CanonicalName, cmd.device) {
			continue
		}
		var backing types.VirtualDiskRawDiskMappingVer1BackingInfo
		backing.CompatibilityMode = string(types.VirtualDiskCompatibilityModePhysicalMode)
		backing.DeviceName = scsiDisk.Disk.DeviceName
		backing.Sharing = cmd.sharing
		for _, descriptor := range scsiDisk.Disk.Descriptor {
			if strings.HasPrefix(descriptor.Id, "vml.") {
				backing.LunUuid = descriptor.Id
				break
			}
		}
		var device types.VirtualDisk
		device.Backing = &backing
		device.ControllerKey = controller.VirtualController.Key

		var unitNumber *int32
		scsiCtrlUnitNumber := controller.VirtualController.UnitNumber
		var u int32
		for u = 0; u < 16; u++ {
			free := true
			for _, d := range devices {
				if d.GetVirtualDevice().ControllerKey == device.GetVirtualDevice().ControllerKey {
					if u == *(d.GetVirtualDevice().UnitNumber) || u == *scsiCtrlUnitNumber {
						free = false
					}
				}
			}
			if free && u != 7 {
				unitNumber = &u
				break
			}
		}
		device.UnitNumber = unitNumber

		spec := types.VirtualMachineConfigSpec{}

		config := &types.VirtualDeviceConfigSpec{
			Device:    &device,
			Operation: types.VirtualDeviceConfigSpecOperationAdd,
		}

		config.FileOperation = types.VirtualDeviceConfigSpecFileOperationCreate

		spec.DeviceChange = append(spec.DeviceChange, config)

		task, err := vm.Reconfigure(ctx, spec)
		if err != nil {
			return err
		}

		err = task.Wait(ctx)
		if err != nil {
			return fmt.Errorf("error adding device %+v \n with backing %+v \nLogged Item:  %s", device, backing, err)
		}
		return nil

	}
	return fmt.Errorf("error: No LUN with device name containing %s found", cmd.device)
}
