package interfaces

import (
	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// LifecycleManager defines the interface for VM lifecycle operations
type LifecycleManager interface {
	// StartVMI initiates a VMI
	StartVMI(vmi *v1.VirtualMachineInstance) error
	
	// StopVMI terminates a VMI
	StopVMI(vmi *v1.VirtualMachineInstance) error
	
	// PauseVMI pauses a VMI
	PauseVMI(vmi *v1.VirtualMachineInstance) error
	
	// UnpauseVMI resumes a paused VMI
	UnpauseVMI(vmi *v1.VirtualMachineInstance) error
}

// ObservabilityManager defines the interface for observability operations
type ObservabilityManager interface {
	// StartHeartbeat begins heartbeat monitoring for a VMI
	StartHeartbeat(vmi *v1.VirtualMachineInstance) error
	
	// StopHeartbeat stops heartbeat monitoring for a VMI
	StopHeartbeat(vmi *v1.VirtualMachineInstance) error
	
	// UpdateMetrics updates metrics for a VMI
	UpdateMetrics(vmi *v1.VirtualMachineInstance, domain *api.Domain) error
}