package interfaces

import (
	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// NetworkManager defines the interface for network operations across SIGs
type NetworkManager interface {
	// Setup configures networking for a VMI
	Setup(vmi *v1.VirtualMachineInstance, networks []v1.Network, launcherPid int) error
	
	// Teardown cleans up networking for a VMI
	Teardown(vmi *v1.VirtualMachineInstance) error
	
	// UpdateStatus updates network status for a VMI
	UpdateStatus(vmi *v1.VirtualMachineInstance, domain *api.Domain) error
}

// NetworkHandler defines the interface for network-related operations in virt-handler
type NetworkHandler interface {
	// HotplugInterface handles network interface hotplug
	HotplugInterface(vmi *v1.VirtualMachineInstance) error
	
	// ConfigureNetworking sets up network configuration
	ConfigureNetworking(vmi *v1.VirtualMachineInstance) error
	
	// MonitorNetworking monitors network status
	MonitorNetworking(vmi *v1.VirtualMachineInstance) error
}