package interfaces

import (
	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// VolumeManager defines the interface for storage operations across SIGs
type VolumeManager interface {
	// UpdateVolumeStatus updates the status of volumes for a VMI
	UpdateVolumeStatus(vmi *v1.VirtualMachineInstance, domain *api.Domain) error
	
	// HandleVolumeHotplug manages volume hotplug operations
	HandleVolumeHotplug(vmi *v1.VirtualMachineInstance) error
	
	// CleanupVolumes performs cleanup of volumes for a VMI
	CleanupVolumes(vmi *v1.VirtualMachineInstance) error
}

// StorageHandler defines the interface for storage-related operations in virt-handler
type StorageHandler interface {
	// Setup prepares storage for a VMI
	Setup(vmi *v1.VirtualMachineInstance) error
	
	// Teardown cleans up storage for a VMI
	Teardown(vmi *v1.VirtualMachineInstance) error
	
	// Monitor starts monitoring storage for a VMI
	Monitor(vmi *v1.VirtualMachineInstance) error
}