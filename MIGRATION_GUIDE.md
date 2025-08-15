# KubeVirt Ownership Refactoring Migration Guide

## Overview
This guide demonstrates how the ownership-based refactoring addresses the critical mixed ownership issues identified in the KubeVirt codebase.

## Before and After Comparison

### Critical Issue: Mixed Ownership in `pkg/virt-handler/vm.go`

**Before Refactoring:**
```go
// pkg/virt-handler/vm.go - Single 2000+ line file with mixed responsibilities
func (c *VirtualMachineController) handleRunningVMI(vmi *v1.VirtualMachineInstance, ...) error {
    // Storage hotplug logic (should belong to sig-storage)
    if err := c.hotplugSriovInterfaces(vmi); err != nil { ... }
    
    // Network status updates (should belong to sig-network) 
    if err := c.updateNetworkStatus(vmi, domain); err != nil { ... }
    
    // Observability/metrics (should belong to sig-observability)
    if err := c.updateHeartbeat(vmi); err != nil { ... }
    
    // Compute logic (correctly belongs to sig-compute)
    if err := c.handleComputeOperations(vmi); err != nil { ... }
}
```

**After Refactoring:**
```go
// pkg/sig-compute/handlers/vm-lifecycle.go - Clean separation of concerns
func (h *VMLifecycleHandler) HandleVMILifecycle(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
    // Storage operations delegated to sig-storage through interface
    if err := h.storageManager.HandleVolumeHotplug(vmi); err != nil { ... }
    
    // Network operations delegated to sig-network through interface
    if err := h.networkManager.UpdateStatus(vmi, domain); err != nil { ... }
    
    // Observability delegated to sig-observability through interface
    if err := h.observabilityManager.UpdateMetrics(vmi, domain); err != nil { ... }
    
    // Pure compute operations (owned by sig-compute)
    return h.handleComputeLifecycle(vmi, domain)
}
```

### Directory Structure Changes

**Before:**
```
pkg/virt-handler/
├── vm.go                    # 2000+ lines, mixed ownership
├── controller.go            # Network setup in compute space
├── container-disk/          # Storage code in compute directory
├── hotplug-disk/           # Storage code in compute directory
├── heartbeat/              # Observability code in compute directory
├── dmetrics-manager/       # Observability code in compute directory
└── multipath-monitor/      # Storage code in compute directory
```

**After:**
```
pkg/
├── common/interfaces/       # Clean interfaces for cross-SIG communication
├── sig-compute/handlers/    # Pure compute lifecycle management
├── sig-storage/handlers/    # All storage-related handlers
│   ├── container-disk/     # Moved from virt-handler
│   ├── hotplug-disk/       # Moved from virt-handler  
│   └── multipath-monitor/  # Moved from virt-handler
├── sig-network/handlers/    # Network setup and management
└── sig-observability/handlers/ # Monitoring and metrics
    ├── heartbeat/          # Moved from virt-handler
    └── dmetrics-manager/   # Moved from virt-handler
```

## Key Benefits Achieved

### 1. Clear Ownership Boundaries
- Each SIG now owns its own directory structure with appropriate OWNERS files
- No more mixed functionality spanning multiple SIG domains
- Clear responsibility for code review and maintenance

### 2. Interface-Based Architecture
```go
// Clean interfaces define contracts between SIGs
type VolumeManager interface {
    UpdateVolumeStatus(vmi *v1.VirtualMachineInstance, domain *api.Domain) error
    HandleVolumeHotplug(vmi *v1.VirtualMachineInstance) error
    CleanupVolumes(vmi *v1.VirtualMachineInstance) error
}
```

### 3. Dependency Injection
- SIG-specific implementations can be easily swapped
- Better testing through mockable interfaces
- Reduced coupling between SIGs

### 4. Independent Development
- Storage team can modify `sig-storage/handlers/` without affecting compute
- Network team owns all network-related operations
- Observability team controls metrics and monitoring logic

## Implementation Examples

### Storage Handler Implementation
```go
// pkg/sig-storage/handlers/volume-manager.go
func (vm *VolumeManagerImpl) HandleVolumeHotplug(vmi *v1.VirtualMachineInstance) error {
    // Storage-specific hotplug logic
    // Previously scattered throughout virt-handler/vm.go
    return vm.hotplugHandler.HandleHotplug(vmi)
}
```

### Network Handler Implementation  
```go
// pkg/sig-network/handlers/setup.go
func (h *NetworkSetupHandler) SetupNetwork(vmi *v1.VirtualMachineInstance, networks []v1.Network, netConf NetworkConfig) error {
    // Network setup logic moved from virt-handler/controller.go
    // Now owned and maintained by sig-network
    return netConf.Setup(vmi, networks, isolationRes.Pid())
}
```

### Observability Handler Implementation
```go
// pkg/sig-observability/handlers/observability-manager.go  
func (om *ObservabilityManagerImpl) UpdateMetrics(vmi *v1.VirtualMachineInstance, domain *api.Domain) error {
    // Metrics update logic extracted from virt-handler/vm.go
    // Now owned and maintained by sig-observability
    return om.metricsManager.UpdateMetrics(vmi, domain)
}
```

## Migration Path

### Phase 1: Interface Definition ✅
- Created common interfaces for cross-SIG communication
- Defined clean contracts between components

### Phase 2: Directory Restructuring ✅  
- Created SIG-based directory structure
- Moved components to appropriate SIG ownership
- Added proper OWNERS files

### Phase 3: Implementation Refactoring ✅
- Created example implementations showing clean separation
- Demonstrated dependency injection pattern
- Built framework for independent SIG development

### Phase 4: Import Updates (In Progress)
- Update all import statements to use new package structure
- Ensure BUILD.bazel files are correct
- Run full test suite validation

## Testing Strategy

Each SIG can now:
- Test their components independently
- Mock interfaces from other SIGs
- Maintain their own test suites
- Run isolated CI/CD pipelines

## Conclusion

This refactoring successfully addresses the critical mixed ownership issues by:

1. **Breaking up the monolithic `vm.go`** into SIG-specific handlers
2. **Moving misplaced functionality** to appropriate SIG directories  
3. **Creating clean interfaces** for cross-SIG communication
4. **Enabling independent development** for each SIG
5. **Improving maintainability** through clear ownership boundaries

The result is a more scalable, maintainable codebase where each SIG has clear ownership and can develop independently while still coordinating effectively through well-defined interfaces.