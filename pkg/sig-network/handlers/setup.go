package handlers

import (
	"fmt"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/kubevirt/pkg/virt-handler/isolation"
)

const (
	failedDetectIsolationFmt = "failed to detect isolation for launcher pod: %v"
)

// NetworkConfig interface for network configuration
type NetworkConfig interface {
	Setup(vmi *v1.VirtualMachineInstance, networks []v1.Network, launcherPid int) error
	Teardown(vmi *v1.VirtualMachineInstance) error
}

// NetworkSetupHandler handles network setup operations for VMIs
type NetworkSetupHandler struct {
	podIsolationDetector isolation.PodIsolationDetector
}

// NewNetworkSetupHandler creates a new network setup handler
func NewNetworkSetupHandler(podIsolationDetector isolation.PodIsolationDetector) *NetworkSetupHandler {
	return &NetworkSetupHandler{
		podIsolationDetector: podIsolationDetector,
	}
}

// SetupNetwork configures networking for a VMI
// Moved from pkg/virt-handler/controller.go
func (h *NetworkSetupHandler) SetupNetwork(vmi *v1.VirtualMachineInstance, networks []v1.Network, netConf NetworkConfig) error {
	if len(networks) == 0 {
		return nil
	}
	isolationRes, err := h.podIsolationDetector.Detect(vmi)
	if err != nil {
		return fmt.Errorf(failedDetectIsolationFmt, err)
	}
	return netConf.Setup(vmi, networks, isolationRes.Pid())
}