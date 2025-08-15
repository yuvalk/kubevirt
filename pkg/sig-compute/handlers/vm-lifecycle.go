package handlers

import (
	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/log"
	"kubevirt.io/kubevirt/pkg/common/interfaces"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

// VMLifecycleHandler handles VM lifecycle operations with clear SIG boundaries
type VMLifecycleHandler struct {
	logger               *log.FilteredLogger
	storageManager       interfaces.VolumeManager
	networkManager       interfaces.NetworkManager
	observabilityManager interfaces.ObservabilityManager
}

// NewVMLifecycleHandler creates a new VM lifecycle handler with injected dependencies
func NewVMLifecycleHandler(
	logger *log.FilteredLogger,
	storageManager interfaces.VolumeManager,
	networkManager interfaces.NetworkManager,
	observabilityManager interfaces.ObservabilityManager,
) *VMLifecycleHandler {
	return &VMLifecycleHandler{
		logger:               logger,
		storageManager:       storageManager,
		networkManager:       networkManager,
		observabilityManager: observabilityManager,
	}
}

// HandleVMILifecycle manages the overall VMI lifecycle by coordinating with SIG-specific handlers
func (h *VMLifecycleHandler) HandleVMILifecycle(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
	// This is the refactored version of the large handleRunningVMI function
	// Now each SIG handles its own responsibilities through clean interfaces
	
	// Handle storage concerns (delegated to sig-storage)
	if err := h.storageManager.HandleVolumeHotplug(vmi); err != nil {
		h.logger.Object(vmi).Reason(err).Error("Failed to handle volume hotplug")
		return err
	}
	
	// Handle network concerns (delegated to sig-network) 
	if err := h.networkManager.UpdateStatus(vmi, domain); err != nil {
		h.logger.Object(vmi).Reason(err).Error("Failed to update network status")
		return err
	}
	
	// Handle observability concerns (delegated to sig-observability)
	if err := h.observabilityManager.UpdateMetrics(vmi, domain); err != nil {
		h.logger.Object(vmi).Reason(err).Error("Failed to update metrics")
		return err
	}
	
	// Handle pure compute concerns (owned by sig-compute)
	return h.handleComputeLifecycle(vmi, domain)
}

// handleComputeLifecycle handles compute-specific lifecycle operations
func (h *VMLifecycleHandler) handleComputeLifecycle(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
	// Pure compute logic - CPU management, memory management, etc.
	// This remains in sig-compute as it's core compute functionality
	h.logger.Object(vmi).V(4).Info("Handling compute lifecycle operations")
	
	// Example compute operations:
	// - CPU topology management
	// - Memory hotplug (compute aspects)
	// - Device passthrough
	// - Migration coordination (compute aspects)
	
	return nil
}

// UpdateVMIStatus coordinates status updates across all SIGs
func (h *VMLifecycleHandler) UpdateVMIStatus(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
	// Coordinate status updates from all SIG handlers
	// This shows how the mixed responsibilities from the original updateVMIStatusFromDomain
	// are now cleanly separated
	
	if err := h.storageManager.UpdateVolumeStatus(vmi, domain); err != nil {
		return err
	}
	
	if err := h.networkManager.UpdateStatus(vmi, domain); err != nil {
		return err
	}
	
	if err := h.observabilityManager.UpdateMetrics(vmi, domain); err != nil {
		return err
	}
	
	// Update compute-specific status
	return h.updateComputeStatus(vmi, domain)
}

// updateComputeStatus handles compute-specific status updates
func (h *VMLifecycleHandler) updateComputeStatus(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
	// Compute-specific status updates
	h.logger.Object(vmi).V(4).Info("Updating compute status")
	return nil
}