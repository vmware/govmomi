// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package types

import "reflect"

type ArrayOfPlaceVmsXClusterResultPlacementFaults struct {
	PlaceVmsXClusterResultPlacementFaults []PlaceVmsXClusterResultPlacementFaults `xml:"PlaceVmsXClusterResultPlacementFaults,omitempty"`
}

func init() {
	t["ArrayOfPlaceVmsXClusterResultPlacementFaults"] = reflect.TypeOf((*ArrayOfPlaceVmsXClusterResultPlacementFaults)(nil)).Elem()
}

type ArrayOfPlaceVmsXClusterResultPlacementInfo struct {
	PlaceVmsXClusterResultPlacementInfo []PlaceVmsXClusterResultPlacementInfo `xml:"PlaceVmsXClusterResultPlacementInfo,omitempty"`
}

func init() {
	t["ArrayOfPlaceVmsXClusterResultPlacementInfo"] = reflect.TypeOf((*ArrayOfPlaceVmsXClusterResultPlacementInfo)(nil)).Elem()
}

type ArrayOfPlaceVmsXClusterSpecVmPlacementSpec struct {
	PlaceVmsXClusterSpecVmPlacementSpec []PlaceVmsXClusterSpecVmPlacementSpec `xml:"PlaceVmsXClusterSpecVmPlacementSpec,omitempty"`
}

func init() {
	t["ArrayOfPlaceVmsXClusterSpecVmPlacementSpec"] = reflect.TypeOf((*ArrayOfPlaceVmsXClusterSpecVmPlacementSpec)(nil)).Elem()
}

type ArrayOfPlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks struct {
	PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks []PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks `xml:"PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks,omitempty"`
}

func init() {
	t["ArrayOfPlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks"] = reflect.TypeOf((*ArrayOfPlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks)(nil)).Elem()
}

type PlaceVmsXCluster PlaceVmsXClusterRequestType

func init() {
	t["PlaceVmsXCluster"] = reflect.TypeOf((*PlaceVmsXCluster)(nil)).Elem()
}

type PlaceVmsXClusterRequestType struct {
	This          ManagedObjectReference `xml:"_this"`
	PlacementSpec PlaceVmsXClusterSpec   `xml:"placementSpec"`
}

func init() {
	t["PlaceVmsXClusterRequestType"] = reflect.TypeOf((*PlaceVmsXClusterRequestType)(nil)).Elem()
}

type PlaceVmsXClusterResponse struct {
	Returnval PlaceVmsXClusterResult `xml:"returnval"`
}

type PlaceVmsXClusterResult struct {
	DynamicData

	PlacementInfos []PlaceVmsXClusterResultPlacementInfo   `xml:"placementInfos,omitempty"`
	Faults         []PlaceVmsXClusterResultPlacementFaults `xml:"faults,omitempty"`
}

func init() {
	t["PlaceVmsXClusterResult"] = reflect.TypeOf((*PlaceVmsXClusterResult)(nil)).Elem()
}

type PlaceVmsXClusterResultPlacementFaults struct {
	DynamicData

	ResourcePool ManagedObjectReference  `xml:"resourcePool"`
	VmName       string                  `xml:"vmName"`
	Faults       []LocalizedMethodFault  `xml:"faults,omitempty"`
	Vm           *ManagedObjectReference `xml:"vm,omitempty"`
}

func init() {
	t["PlaceVmsXClusterResultPlacementFaults"] = reflect.TypeOf((*PlaceVmsXClusterResultPlacementFaults)(nil)).Elem()
}

type PlaceVmsXClusterResultPlacementInfo struct {
	DynamicData

	VmName         string                  `xml:"vmName"`
	Recommendation ClusterRecommendation   `xml:"recommendation"`
	Vm             *ManagedObjectReference `xml:"vm,omitempty"`
}

func init() {
	t["PlaceVmsXClusterResultPlacementInfo"] = reflect.TypeOf((*PlaceVmsXClusterResultPlacementInfo)(nil)).Elem()
}

type PlaceVmsXClusterSpec struct {
	DynamicData

	ResourcePools           []ManagedObjectReference              `xml:"resourcePools,omitempty"`
	PlacementType           string                                `xml:"placementType,omitempty"`
	VmPlacementSpecs        []PlaceVmsXClusterSpecVmPlacementSpec `xml:"vmPlacementSpecs,omitempty"`
	HostRecommRequired      *bool                                 `xml:"hostRecommRequired"`
	DatastoreRecommRequired *bool                                 `xml:"datastoreRecommRequired"`
}

func init() {
	t["PlaceVmsXClusterSpec"] = reflect.TypeOf((*PlaceVmsXClusterSpec)(nil)).Elem()
}

type PlaceVmsXClusterSpecVmPlacementSpec struct {
	DynamicData

	Vm                   *ManagedObjectReference                                `xml:"vm,omitempty"`
	ConfigSpec           VirtualMachineConfigSpec                               `xml:"configSpec"`
	RelocateSpec         *VirtualMachineRelocateSpec                            `xml:"relocateSpec,omitempty"`
	CandidateNetworks    []PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks `xml:"candidateNetworks,omitempty"`
	CandidateVsphereZone string                                                 `xml:"candidateVsphereZone,omitempty"`
}

func init() {
	t["PlaceVmsXClusterSpecVmPlacementSpec"] = reflect.TypeOf((*PlaceVmsXClusterSpecVmPlacementSpec)(nil)).Elem()
}

type PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks struct {
	DynamicData

	Networks []ManagedObjectReference `xml:"networks,omitempty"`
}

func init() {
	t["PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks"] = reflect.TypeOf((*PlaceVmsXClusterSpecVmPlacementSpecCandidateNetworks)(nil)).Elem()
}

const RecommendationReasonCodeXClusterPlacement = RecommendationReasonCode("xClusterPlacement")

type ClusterClusterReconfigurePlacementAction struct {
	ClusterAction
	TargetHost *ManagedObjectReference   `xml:"targetHost,omitempty"`
	Pool       ManagedObjectReference    `xml:"pool"`
	ConfigSpec *VirtualMachineConfigSpec `xml:"configSpec,omitempty"`
}

func init() {
	t["ClusterClusterReconfigurePlacementAction"] = reflect.TypeOf((*ClusterClusterReconfigurePlacementAction)(nil)).Elem()
}

type ClusterClusterRelocatePlacementAction struct {
	ClusterAction
	TargetHost        *ManagedObjectReference     `xml:"targetHost,omitempty"`
	Pool              ManagedObjectReference      `xml:"pool"`
	RelocateSpec      *VirtualMachineRelocateSpec `xml:"relocateSpec,omitempty"`
	AvailableNetworks []ManagedObjectReference    `xml:"availableNetworks,omitempty"`
}

func init() {
	t["ClusterClusterRelocatePlacementAction"] = reflect.TypeOf((*ClusterClusterRelocatePlacementAction)(nil)).Elem()
}

func init() {
	minAPIVersionForType["HostRuntimeInfoPodVMInfo"] = "9.1.0.0"
	Add("HostRuntimeInfoPodVMInfo", reflect.TypeOf((*HostRuntimeInfoPodVMInfo)(nil)).Elem())
}

type HostRuntimeInfoPodVMInfo struct {
	DynamicData

	HasPageSharingPodVM bool              `xml:"hasPageSharingPodVM"`
	PodVMOverheadInfo   PodVMOverheadInfo `xml:"podVMOverheadInfo"`
}

type UpdatePodVMPropertyRequestType struct {
	This ManagedObjectReference `xml:"_this" json:"-"`
	// Indicates the property within PodVMInfo to update
	PropertyPath string `xml:"propertyPath" json:"propertyPath"`
	// Value of propertyPath requested to be updated
	Property AnyType `xml:"property,omitempty,typeattr" json:"property,omitempty"`
}

func init() {
	t["UpdatePodVMPropertyRequestType"] = reflect.TypeOf((*UpdatePodVMPropertyRequestType)(nil)).Elem()
}

type UpdatePodVMProperty UpdatePodVMPropertyRequestType

func init() {
	minAPIVersionForType["UpdatePodVMProperty"] = "9.1.0.0"
	t["UpdatePodVMProperty"] = reflect.TypeOf((*UpdatePodVMProperty)(nil)).Elem()
}

type UpdatePodVMPropertyResponse struct {
}

type BaseClusterClusterInitialPlacementAction interface {
	GetClusterClusterInitialPlacementAction() *ClusterClusterInitialPlacementAction
}

func (a ClusterClusterInitialPlacementAction) GetClusterClusterInitialPlacementAction() *ClusterClusterInitialPlacementAction {
	return &a
}

func init() {
	minAPIVersionForType["ClusterClusterInitialPlacementActionEx"] = "9.1.0.0"
	t["ClusterClusterInitialPlacementAction"] = reflect.TypeOf((*ClusterClusterInitialPlacementAction)(nil)).Elem()
	t["BaseClusterClusterInitialPlacementAction"] = reflect.TypeOf((*ClusterClusterInitialPlacementAction)(nil)).Elem()
}

// SharedDiskVmGroupInfoSharedDiskVmInfo is a row in SharedDiskVmGroupInfo (vim.vm.SharedDiskVmGroupInfo.SharedDiskVmInfo).
type SharedDiskVmGroupInfoSharedDiskVmInfo struct {
	DynamicData

	DiskKey       int32           `xml:"diskKey" json:"diskKey"`
	VirtualDiskId []VirtualDiskId `xml:"virtualDiskId,omitempty" json:"virtualDiskId,omitempty"`
}

func init() {
	t["SharedDiskVmGroupInfoSharedDiskVmInfo"] = reflect.TypeOf((*SharedDiskVmGroupInfoSharedDiskVmInfo)(nil)).Elem()
}

// SharedDiskVmGroupInfo describes VMs sharing multi-writer or SCSI bus-sharing disks (vim.vm.SharedDiskVmGroupInfo).
type SharedDiskVmGroupInfo struct {
	DynamicData

	SharedDiskVmInfo []SharedDiskVmGroupInfoSharedDiskVmInfo `xml:"sharedDiskVmInfo,omitempty" json:"sharedDiskVmInfo,omitempty"`
}

func init() {
	t["SharedDiskVmGroupInfo"] = reflect.TypeOf((*SharedDiskVmGroupInfo)(nil)).Elem()
}

type FetchVmGroupForMultiwriterDisksRequestType struct {
	This    ManagedObjectReference `xml:"_this" json:"-"`
	DiskIds *ArrayOfInt            `xml:"diskIds,omitempty" json:"diskIds,omitempty"`
}

func init() {
	t["FetchVmGroupForMultiwriterDisksRequestType"] = reflect.TypeOf((*FetchVmGroupForMultiwriterDisksRequestType)(nil)).Elem()
}

// FetchVmGroupForMultiwriterDisks is VirtualMachine#fetchVmGroupForMultiwriterDisks (MultiwriterDiskVMotion).
type FetchVmGroupForMultiwriterDisks FetchVmGroupForMultiwriterDisksRequestType

func init() {
	t["FetchVmGroupForMultiwriterDisks"] = reflect.TypeOf((*FetchVmGroupForMultiwriterDisks)(nil)).Elem()
}

type FetchVmGroupForMultiwriterDisksResponse struct {
	Returnval *SharedDiskVmGroupInfo `xml:"returnval,omitempty" json:"returnval,omitempty"`
}

// InsufficientResourcesQuotaResourceType identifies the type of resource whose quota was exceeded.
type InsufficientResourcesQuotaResourceType string

const (
	// InsufficientResourcesQuotaResourceTypeCpu indicates CPU quota was exceeded (unit: MHz).
	InsufficientResourcesQuotaResourceTypeCpu = InsufficientResourcesQuotaResourceType("cpu")
	// InsufficientResourcesQuotaResourceTypeMemory indicates memory quota was exceeded (unit: bytes).
	InsufficientResourcesQuotaResourceTypeMemory = InsufficientResourcesQuotaResourceType("memory")
)

func (e InsufficientResourcesQuotaResourceType) Values() []InsufficientResourcesQuotaResourceType {
	return []InsufficientResourcesQuotaResourceType{
		InsufficientResourcesQuotaResourceTypeCpu,
		InsufficientResourcesQuotaResourceTypeMemory,
	}
}

func (e InsufficientResourcesQuotaResourceType) Strings() []string {
	return EnumValuesAsStrings(e.Values())
}

func init() {
	t["InsufficientResourcesQuotaResourceType"] = reflect.TypeOf((*InsufficientResourcesQuotaResourceType)(nil)).Elem()
}

// InsufficientResourcesQuotaResourceQuotaType identifies the type of quota that was violated.
type InsufficientResourcesQuotaResourceQuotaType string

const (
	// InsufficientResourcesQuotaResourceQuotaTypeReservation indicates a violation against reservation capacity.
	InsufficientResourcesQuotaResourceQuotaTypeReservation = InsufficientResourcesQuotaResourceQuotaType("reservation")
	// InsufficientResourcesQuotaResourceQuotaTypeConfiguredSize indicates a violation against configured size capacity.
	InsufficientResourcesQuotaResourceQuotaTypeConfiguredSize = InsufficientResourcesQuotaResourceQuotaType("configuredSize")
)

func (e InsufficientResourcesQuotaResourceQuotaType) Values() []InsufficientResourcesQuotaResourceQuotaType {
	return []InsufficientResourcesQuotaResourceQuotaType{
		InsufficientResourcesQuotaResourceQuotaTypeReservation,
		InsufficientResourcesQuotaResourceQuotaTypeConfiguredSize,
	}
}

func (e InsufficientResourcesQuotaResourceQuotaType) Strings() []string {
	return EnumValuesAsStrings(e.Values())
}

func init() {
	t["InsufficientResourcesQuotaResourceQuotaType"] = reflect.TypeOf((*InsufficientResourcesQuotaResourceQuotaType)(nil)).Elem()
}

// InsufficientResourcesQuotaFailureNotificationMode indicates whether the failure is transient or permanent.
type InsufficientResourcesQuotaFailureNotificationMode string

const (
	// InsufficientResourcesQuotaFailureNotificationModeFailureModeTransient indicates the failure is temporary and may be resolved through reallocation.
	InsufficientResourcesQuotaFailureNotificationModeFailureModeTransient = InsufficientResourcesQuotaFailureNotificationMode("failureModeTransient")
	// InsufficientResourcesQuotaFailureNotificationModeFailureModePermanent indicates the failure cannot be resolved.
	InsufficientResourcesQuotaFailureNotificationModeFailureModePermanent = InsufficientResourcesQuotaFailureNotificationMode("failureModePermanent")
)

func (e InsufficientResourcesQuotaFailureNotificationMode) Values() []InsufficientResourcesQuotaFailureNotificationMode {
	return []InsufficientResourcesQuotaFailureNotificationMode{
		InsufficientResourcesQuotaFailureNotificationModeFailureModeTransient,
		InsufficientResourcesQuotaFailureNotificationModeFailureModePermanent,
	}
}

func (e InsufficientResourcesQuotaFailureNotificationMode) Strings() []string {
	return EnumValuesAsStrings(e.Values())
}

func init() {
	t["InsufficientResourcesQuotaFailureNotificationMode"] = reflect.TypeOf((*InsufficientResourcesQuotaFailureNotificationMode)(nil)).Elem()
}

// InsufficientResourcesQuota is thrown when an operation exceeds the quota in an associated resource envelope.
type InsufficientResourcesQuota struct {
	InsufficientResourcesFault

	// ResourceType identifies the type of resource whose quota was exceeded.
	// See InsufficientResourcesQuotaResourceType for supported values.
	ResourceType string `xml:"resourceType" json:"resourceType"`
	// ResourceQuotaType identifies the type of quota that was violated.
	// See InsufficientResourcesQuotaResourceQuotaType for supported values.
	ResourceQuotaType string `xml:"resourceQuotaType" json:"resourceQuotaType"`
	// Available is the amount of the resource still available under the quota
	// (MHz for CPU, bytes for memory).
	Available int64 `xml:"available" json:"available"`
	// Requested is the amount of the resource requested in the failed operation.
	Requested int64 `xml:"requested" json:"requested"`
	// Entity is the identifier of the entity that violated the quota (e.g., a VM or resource envelope).
	Entity string `xml:"entity" json:"entity"`
	// ResourceEnvelope is the identifier of the resource envelope whose quota was exceeded.
	ResourceEnvelope string `xml:"resourceEnvelope" json:"resourceEnvelope"`
	// FailureNotificationMode indicates whether the failure is transient or permanent.
	// See InsufficientResourcesQuotaFailureNotificationMode for supported values.
	FailureNotificationMode string `xml:"failureNotificationMode" json:"failureNotificationMode"`
}

func init() {
	t["InsufficientResourcesQuota"] = reflect.TypeOf((*InsufficientResourcesQuota)(nil)).Elem()
}

type InsufficientResourcesQuotaFault InsufficientResourcesQuota

func init() {
	t["InsufficientResourcesQuotaFault"] = reflect.TypeOf((*InsufficientResourcesQuotaFault)(nil)).Elem()
}

// VirtualMachineExtensionCompatibilityConstraintType enumerates the set of
// constraintType values defined in this release. The value is carried as an
// open string on the wire; these are the named constants.
type VirtualMachineExtensionCompatibilityConstraintType string

const (
	// VirtualMachineExtensionCompatibilityConstraintTypeSERVICE is the virtual machine's vCenter service (cross-vCenter move).
	VirtualMachineExtensionCompatibilityConstraintTypeSERVICE = VirtualMachineExtensionCompatibilityConstraintType("SERVICE")
	// VirtualMachineExtensionCompatibilityConstraintTypeFOLDER is the virtual machine's folder.
	VirtualMachineExtensionCompatibilityConstraintTypeFOLDER = VirtualMachineExtensionCompatibilityConstraintType("FOLDER")
	// VirtualMachineExtensionCompatibilityConstraintTypePOOL is the virtual machine's resource pool.
	VirtualMachineExtensionCompatibilityConstraintTypePOOL = VirtualMachineExtensionCompatibilityConstraintType("POOL")
	// VirtualMachineExtensionCompatibilityConstraintTypeVM_STORAGE_POLICY is the virtual machine-level storage policy.
	VirtualMachineExtensionCompatibilityConstraintTypeVM_STORAGE_POLICY = VirtualMachineExtensionCompatibilityConstraintType("VM_STORAGE_POLICY")
	// VirtualMachineExtensionCompatibilityConstraintTypeDISK_STORAGE_POLICY is per-disk storage policies.
	VirtualMachineExtensionCompatibilityConstraintTypeDISK_STORAGE_POLICY = VirtualMachineExtensionCompatibilityConstraintType("DISK_STORAGE_POLICY")
	// VirtualMachineExtensionCompatibilityConstraintTypeDEVICE is virtual device configuration (for example, device backings).
	VirtualMachineExtensionCompatibilityConstraintTypeDEVICE = VirtualMachineExtensionCompatibilityConstraintType("DEVICE")
)

func (e VirtualMachineExtensionCompatibilityConstraintType) Values() []VirtualMachineExtensionCompatibilityConstraintType {
	return []VirtualMachineExtensionCompatibilityConstraintType{
		VirtualMachineExtensionCompatibilityConstraintTypeSERVICE,
		VirtualMachineExtensionCompatibilityConstraintTypeFOLDER,
		VirtualMachineExtensionCompatibilityConstraintTypePOOL,
		VirtualMachineExtensionCompatibilityConstraintTypeVM_STORAGE_POLICY,
		VirtualMachineExtensionCompatibilityConstraintTypeDISK_STORAGE_POLICY,
		VirtualMachineExtensionCompatibilityConstraintTypeDEVICE,
	}
}

func (e VirtualMachineExtensionCompatibilityConstraintType) Strings() []string {
	return EnumValuesAsStrings(e.Values())
}

func init() {
	t["VirtualMachineExtensionCompatibilityConstraintType"] = reflect.TypeOf((*VirtualMachineExtensionCompatibilityConstraintType)(nil)).Elem()
}

// VirtualMachineExtensionCompatibilityConstraintKind enumerates the set of
// constraintKind values defined in this release. The value is carried as an
// open string on the wire; these are the named constants.
type VirtualMachineExtensionCompatibilityConstraintKind string

const (
	// VirtualMachineExtensionCompatibilityConstraintKindINVARIANT asserts the constrained property must not change from the virtual machine's current value.
	VirtualMachineExtensionCompatibilityConstraintKindINVARIANT = VirtualMachineExtensionCompatibilityConstraintKind("INVARIANT")
)

func (e VirtualMachineExtensionCompatibilityConstraintKind) Values() []VirtualMachineExtensionCompatibilityConstraintKind {
	return []VirtualMachineExtensionCompatibilityConstraintKind{
		VirtualMachineExtensionCompatibilityConstraintKindINVARIANT,
	}
}

func (e VirtualMachineExtensionCompatibilityConstraintKind) Strings() []string {
	return EnumValuesAsStrings(e.Values())
}

func init() {
	t["VirtualMachineExtensionCompatibilityConstraintKind"] = reflect.TypeOf((*VirtualMachineExtensionCompatibilityConstraintKind)(nil)).Elem()
}

type ArrayOfVirtualMachineExtensionCompatibilityConstraint struct {
	VirtualMachineExtensionCompatibilityConstraint []VirtualMachineExtensionCompatibilityConstraint `xml:"VirtualMachineExtensionCompatibilityConstraint,omitempty" json:"_value"`
}

func init() {
	t["ArrayOfVirtualMachineExtensionCompatibilityConstraint"] = reflect.TypeOf((*ArrayOfVirtualMachineExtensionCompatibilityConstraint)(nil)).Elem()
}

// VirtualMachineExtensionCompatibilityConstraint is a compatibility constraint
// declared by a managing extension on a virtual machine it manages. A
// constraint has two orthogonal dimensions: ConstraintType identifies what
// property is constrained and ConstraintKind identifies how it is evaluated.
// Within a single VM a constraint's identity is the (ConstraintType,
// ConstraintKind) pair; ConstraintName is descriptive only.
type VirtualMachineExtensionCompatibilityConstraint struct {
	DynamicData

	// ConstraintName is an optional descriptive label for the constraint,
	// chosen by the managing extension (for example, "pool-invariant"). It is
	// not required to be unique and is not used to evaluate or identify the
	// constraint.
	ConstraintName string `xml:"constraintName,omitempty" json:"constraintName,omitempty"`
	// ConstraintType is the property that this constraint protects. The values
	// defined today are enumerated by
	// VirtualMachineExtensionCompatibilityConstraintType. An unrecognized value
	// causes the create or reconfigure operation that registers the constraint
	// to fail.
	ConstraintType string `xml:"constraintType" json:"constraintType"`
	// ConstraintKind is how the constraint is evaluated. The only kind defined
	// today is
	// VirtualMachineExtensionCompatibilityConstraintKindINVARIANT. This field is
	// required and must be set explicitly.
	ConstraintKind string `xml:"constraintKind" json:"constraintKind"`
}

func init() {
	t["VirtualMachineExtensionCompatibilityConstraint"] = reflect.TypeOf((*VirtualMachineExtensionCompatibilityConstraint)(nil)).Elem()
}

// VirtualMachineExtensionCompatibilityConstraintSet represents the set of
// VirtualMachineExtensionCompatibilityConstraint objects declared on a virtual
// machine. An empty Constraint array means no constraints are declared.
type VirtualMachineExtensionCompatibilityConstraintSet struct {
	DynamicData

	// Constraint is the extension compatibility constraints in this set.
	Constraint []VirtualMachineExtensionCompatibilityConstraint `xml:"constraint,omitempty" json:"constraint,omitempty"`
}

func init() {
	t["VirtualMachineExtensionCompatibilityConstraintSet"] = reflect.TypeOf((*VirtualMachineExtensionCompatibilityConstraintSet)(nil)).Elem()
}

// A boxed array of `VirtualMachineComputePolicyInfo`. To be used in `Any` placeholders.
type ArrayOfVirtualMachineComputePolicyInfo struct {
	VirtualMachineComputePolicyInfo []VirtualMachineComputePolicyInfo `xml:"VirtualMachineComputePolicyInfo,omitempty" json:"_value"`
}

func init() {
	t["ArrayOfVirtualMachineComputePolicyInfo"] = reflect.TypeOf((*ArrayOfVirtualMachineComputePolicyInfo)(nil)).Elem()
	minAPIVersionForType["ArrayOfVirtualMachineComputePolicyInfo"] = "9.1.0.0"
}

// An external compute policy associated with a virtual machine and the
// most recently recorded compliance status of the virtual machine against
// the policy.
type VirtualMachineComputePolicyInfo struct {
	DynamicData

	// Identifier of the compute policy.
	PolicyId string `xml:"policyId" json:"policyId" vim:"9.1.0.0"`
	// The most recently recorded compliance status.
	//
	// For possible values, see `ComputePolicyStatus.ComplianceStatus`.
	ComplianceStatus string `xml:"complianceStatus" json:"complianceStatus" vim:"9.1.0.0"`
}

func init() {
	t["VirtualMachineComputePolicyInfo"] = reflect.TypeOf((*VirtualMachineComputePolicyInfo)(nil)).Elem()
	minAPIVersionForType["VirtualMachineComputePolicyInfo"] = "9.1.0.0"
}

// A boxed array of `VirtualMachineDirectBootInfoImageSpec`. To be used in `Any` placeholders.
type ArrayOfVirtualMachineDirectBootInfoImageSpec struct {
	VirtualMachineDirectBootInfoImageSpec []VirtualMachineDirectBootInfoImageSpec `xml:"VirtualMachineDirectBootInfoImageSpec,omitempty" json:"_value"`
}

func init() {
	t["ArrayOfVirtualMachineDirectBootInfoImageSpec"] = reflect.TypeOf((*ArrayOfVirtualMachineDirectBootInfoImageSpec)(nil)).Elem()
	minAPIVersionForType["ArrayOfVirtualMachineDirectBootInfoImageSpec"] = "9.1.0.0"
}

// Configuration for a directBoot Linux VM.
//
// All fields besides `VirtualMachineDirectBootInfo.linuxImage` are optional
// when initially configuring. The entire directBoot configuration can be
// purged by setting an empty linuxImage path and leaving all other fields
// unset.
//
// During reconfigure, unset fields will be left unchanged in the VM.
// Reconfiguring any of the list fields will completely replace the existing
// list and leaving any unset will preserve the existing list. The only way to
// clear the lists is by purging the directBoot configuration.
type VirtualMachineDirectBootInfo struct {
	DynamicData

	// DirectBoot Linux image.
	//
	// Setting this enables directBoot. Setting an empty path disables directBoot
	// and purges the directBoot configuration for the VM. If setting an empty
	// path, none of the other `VirtualMachineDirectBootInfo` fields may be set.
	LinuxImage *VirtualMachineDirectBootInfoImageSpec `xml:"linuxImage,omitempty" json:"linuxImage,omitempty" vim:"9.1.0.0"`
	// List of default initrd images (guestos-settings defined, initrd0).
	//
	// Read-only, ignored on write.
	DefaultInitrds []VirtualMachineDirectBootInfoImageSpec `xml:"defaultInitrds,omitempty" json:"defaultInitrds,omitempty" vim:"9.1.0.0"`
	// List of configurable initrd images (initrd1).
	//
	// When booting, these are loaded after the default initrd images. Image
	// path and shared flag may not be omitted. Empty by default if left unset
	// during VM creation.
	Initrds []VirtualMachineDirectBootInfoImageSpec `xml:"initrds,omitempty" json:"initrds,omitempty" vim:"9.1.0.0"`
	// Whether or not to share initrd pages with other directBoot VMs.
	//
	// Unshared by default if left unset during VM creation.
	InitrdPagesShared *bool `xml:"initrdPagesShared" json:"initrdPagesShared,omitempty" vim:"9.1.0.0"`
	// List of Linux kernel command line parameters.
	//
	// Empty by default if left unset during VM creation. This field should not
	// be used to pass secrets to the guest since its contents will be visible
	// in the logs and VM config.
	Cmdline []string `xml:"cmdline,omitempty" json:"cmdline,omitempty" vim:"9.1.0.0"`
	// List of init arguments.
	//
	// Empty by default if left unset during VM creation. This field should not
	// be used to pass secrets to the guest since its contents will be visible
	// in the logs and VM config.
	Initargs []string `xml:"initargs,omitempty" json:"initargs,omitempty" vim:"9.1.0.0"`
}

func init() {
	t["VirtualMachineDirectBootInfo"] = reflect.TypeOf((*VirtualMachineDirectBootInfo)(nil)).Elem()
	minAPIVersionForType["VirtualMachineDirectBootInfo"] = "9.1.0.0"
}

// Specification for an image.
type VirtualMachineDirectBootInfoImageSpec struct {
	DynamicData

	// Datastore path of the image file.
	//
	// A `FileNotFound` fault will be thrown if the image does not already exist.
	Path string `xml:"path" json:"path" vim:"9.1.0.0"`
	// Whether or not the image is shared.
	//
	// Unshared images must be placed in the VM home directory, and their
	// lifecycle will be managed by the VM. Must be set if the path is
	// non-empty.
	Shared *bool `xml:"shared" json:"shared,omitempty" vim:"9.1.0.0"`
	// SHA-384 image checksum.
	//
	// Read-only, ignored on write.
	Checksum string `xml:"checksum,omitempty" json:"checksum,omitempty" vim:"9.1.0.0"`
}

func init() {
	t["VirtualMachineDirectBootInfoImageSpec"] = reflect.TypeOf((*VirtualMachineDirectBootInfoImageSpec)(nil)).Elem()
	minAPIVersionForType["VirtualMachineDirectBootInfoImageSpec"] = "9.1.0.0"
}
