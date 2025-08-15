# KubeVirt Ownership-Based Refactoring Project

## Overview
This document outlines a comprehensive refactoring plan to reorganize the KubeVirt codebase to better reflect team ownership structures as defined in the OWNERS_ALIASES file. The goal is to create a more maintainable and scalable code organization where each team has clear ownership boundaries and can independently manage their components.

## Current State Analysis

### Identified Teams from OWNERS_ALIASES
- **Core Teams**:
  - `approvers` - Overall project approvers (11 members)
  - `code-reviewers` - Core reviewers (9 members)

- **Special Interest Groups (SIGs)**:
  - `sig-test` - Testing infrastructure and frameworks
  - `sig-network` - Networking components (4 reviewers, 2 approvers)
  - `sig-scale` - Scalability and performance (1 approver/reviewer)
  - `sig-storage` - Storage-related functionality (4 approvers, 4 reviewers)
  - `sig-api` - API lifecycle and compatibility (currently empty)
  - `sig-compute` - Node-level and cluster-level compute (7 approvers, 6 reviewers)
    - `sig-compute-instancetype` - Instance types sub-project (2 approvers, 1 reviewer)
    - `sig-compute-virtctl` - virtctl tool sub-project (2 approvers, 2 reviewers)
  - `sig-observability` - Metrics, alerts, monitoring (3 approvers, 4 reviewers)
  - `sig-release` - Release process and tooling (2 approvers, 2 reviewers)
  - `sig-buildsystem` - Bazel and build infrastructure (3 approvers, 3 reviewers)
  - `sig-architecture` - Overall architecture (currently empty)

### Current Code Organization Issues

1. **Mixed Ownership**: Many packages contain functionality that spans multiple SIGs
2. **Centralized Structure**: Most code is organized by technical function rather than ownership
3. **Inconsistent OWNERS Files**: Some directories have OWNERS files, others don't
4. **Cross-Cutting Concerns**: Shared utilities and interfaces are scattered

### Key Directories with Mixed Ownership

Based on detailed analysis of the current structure, the following areas show mixed ownership patterns:

#### High-Priority Mixed Ownership Issues

**1. `/pkg/virt-handler/vm.go` - CRITICAL MIXED OWNERSHIP**
- **Current State**: Single 2000+ line file containing logic from multiple SIGs
- **Mixed Imports**:
  - Storage: `hostdisk`, `hotplugdisk`, `storage/reservation`, `storage/types`
  - Network: `network/domainspec`, `network/errors`, `network/setup`, `network/vmispec`
  - Compute: `virt-handler/cgroup`, `device-manager`, `isolation`
  - Observability: `heartbeat`, downward metrics interfaces
- **Functions Spanning Multiple SIGs**:
  - `handleRunningVMI()` - mixes storage hotplug, network setup, and compute management
  - `updateVMIStatusFromDomain()` - combines storage status, network status, and compute status
  - `setupNetwork()` in controller.go - network logic in compute-owned directory

**2. `/pkg/virt-handler/controller.go` - MIXED RESPONSIBILITIES**
- Network setup functionality (`setupNetwork()`) in compute-owned space
- Storage volume management mixed with VM lifecycle
- Device management spanning compute and storage domains

**3. Cross-SIG Dependencies Throughout `/pkg/virt-handler/`:**
- `container-disk/` - Storage functionality in compute directory
- `hotplug-disk/` - Storage functionality in compute directory  
- `device-manager/` - Hardware management crossing compute/storage boundaries
- `multipath-monitor/` - Storage functionality in compute directory

#### Other Mixed Ownership Areas

- `/pkg/network/` - Owned by sig-network but used across SIGs
- `/pkg/storage/` - Owned by sig-storage but has dependencies from other SIGs
- `/pkg/monitoring/` - Owned by sig-observability but monitoring is cross-cutting
- `/cmd/` - Contains executables owned by different SIGs
- `/tests/` - Contains tests spanning all SIGs

#### Specific Mixed Functions Identified

**Storage Functions in Compute Space:**
- `pkg/virt-handler/vm.go:updateVolumeStatus()` - Storage logic in compute controller
- `pkg/virt-handler/hotplug-disk/*` - Entire storage subsystem in compute directory
- `pkg/virt-handler/container-disk/*` - Storage implementation in compute space

**Network Functions in Compute Space:**
- `pkg/virt-handler/controller.go:setupNetwork()` - Network configuration in compute controller
- Network status updates mixed into VM lifecycle management

**Cross-Cutting Monitoring:**
- Metrics collection scattered across multiple SIG-owned directories
- Downward metrics interfaces defined in compute space but used everywhere

## Proposed Refactoring Plan

### Phase 1: Analysis and Planning
1. **Dependency Analysis**: Map current inter-package dependencies
2. **Function Ownership Mapping**: Identify which functions belong to which SIG
3. **Interface Definition**: Define clean interfaces between SIG boundaries
4. **Migration Strategy**: Plan the order of refactoring to minimize disruption

### Phase 2: Directory Structure Design

Create a new organization under `/pkg/` with clear SIG boundaries:

```
pkg/
├── common/                    # Shared utilities (core team)
│   ├── interfaces/           # Cross-SIG interfaces
│   │   ├── storage.go       # Storage interface for all SIGs
│   │   ├── network.go       # Network interface for all SIGs
│   │   └── lifecycle.go     # VM lifecycle interfaces
│   ├── types/               # Common types
│   │   ├── vmi.go          # Common VMI utilities
│   │   └── domain.go       # Common domain types
│   └── utils/               # Shared utility functions
│       ├── safepath.go
│       ├── executor.go
│       └── config.go
├── sig-api/                  # API lifecycle (sig-api)
│   ├── validation/
│   ├── conversion/
│   └── lifecycle/
├── sig-buildsystem/          # Build tools (sig-buildsystem)
│   └── generators/
├── sig-compute/              # Compute functionality (sig-compute)
│   ├── core/                # Core compute logic
│   │   ├── vm-controller.go # Core VM lifecycle (cleaned)
│   │   ├── cgroup/         # Moved from virt-handler
│   │   └── isolation/      # Moved from virt-handler
│   ├── instancetype/        # Instance types (sig-compute-instancetype)
│   ├── virtctl/             # virtctl commands (sig-compute-virtctl)
│   ├── handlers/            # virt-handler core logic
│   │   ├── lifecycle.go    # Pure compute lifecycle
│   │   ├── migration.go    # Compute aspects of migration
│   │   └── devices.go      # Hardware device management
│   └── launchers/           # virt-launcher logic
├── sig-network/              # Network functionality (sig-network)
│   ├── drivers/             # Existing network drivers
│   │   ├── bridge.go
│   │   ├── sriov.go
│   │   └── passt.go
│   ├── policies/            # Network policies
│   ├── configuration/       # Network config
│   ├── handlers/            # Network-specific handler logic
│   │   ├── setup.go        # Moved from virt-handler/controller
│   │   ├── status.go       # Network status updates
│   │   └── hotplug.go      # Network interface hotplug
│   └── controllers/         # Existing network controllers
├── sig-observability/        # Monitoring/metrics (sig-observability)
│   ├── metrics/             # Existing metrics
│   ├── alerts/
│   ├── profiling/
│   ├── handlers/            # Observability in virt-handler
│   │   ├── heartbeat.go    # Moved from virt-handler
│   │   ├── downward-metrics.go
│   │   └── guest-agent.go
│   └── controllers/         # Monitoring controllers
├── sig-release/              # Release tooling (sig-release)
│   └── automation/
├── sig-scale/                # Scalability (sig-scale)
│   └── benchmarks/
├── sig-storage/              # Storage functionality (sig-storage)
│   ├── drivers/             # Existing storage drivers
│   ├── snapshots/           # Existing snapshot logic
│   ├── hotplug/             # Existing hotplug logic
│   ├── handlers/            # Storage-specific handler logic
│   │   ├── container-disk.go  # Moved from virt-handler
│   │   ├── hotplug-disk.go    # Moved from virt-handler
│   │   ├── volume-status.go   # Storage status logic
│   │   └── multipath.go       # Moved from virt-handler
│   └── controllers/         # Existing storage controllers
└── sig-test/                 # Testing infrastructure (sig-test)
    ├── framework/
    └── utilities/
```

#### Key Refactoring Moves

**From `/pkg/virt-handler/` to SIG-specific directories:**

1. **To `sig-storage/handlers/`:**
   - `container-disk/` → `sig-storage/handlers/container-disk.go`
   - `hotplug-disk/` → `sig-storage/handlers/hotplug-disk.go` 
   - `multipath-monitor/` → `sig-storage/handlers/multipath.go`
   - Storage-related functions from `vm.go`

2. **To `sig-network/handlers/`:**
   - `setupNetwork()` from `controller.go` → `sig-network/handlers/setup.go`
   - Network status logic from `vm.go` → `sig-network/handlers/status.go`
   - Network hotplug logic → `sig-network/handlers/hotplug.go`

3. **To `sig-observability/handlers/`:**
   - `heartbeat/` → `sig-observability/handlers/heartbeat.go`
   - `dmetrics-manager/` → `sig-observability/handlers/downward-metrics.go`
   - Guest agent logic → `sig-observability/handlers/guest-agent.go`

4. **Remaining in `sig-compute/`:**
   - Core VM lifecycle management
   - Migration coordination (compute aspects)
   - Device management and isolation
   - virt-handler main controller logic

### Phase 3: Implementation Strategy

1. **Interface Extraction**: Extract clean interfaces for cross-SIG communication
2. **Gradual Migration**: Move packages one by one, starting with least coupled
3. **Update Imports**: Update all import statements throughout the codebase
4. **OWNERS File Creation**: Create appropriate OWNERS files for each SIG directory
5. **Documentation Updates**: Update all documentation and build files

### Phase 4: Validation and Testing

1. **Build Verification**: Ensure all builds continue to work
2. **Test Execution**: Run full test suite to verify functionality
3. **Integration Testing**: Test cross-SIG interactions
4. **Performance Validation**: Ensure no performance regressions

## Benefits of This Refactoring

1. **Clear Ownership**: Each SIG has well-defined code boundaries
2. **Independent Development**: SIGs can work more independently
3. **Easier Onboarding**: New contributors can focus on specific SIG areas
4. **Better Code Review**: Reviews can be more focused and expert-driven
5. **Reduced Merge Conflicts**: Less overlap between team changes
6. **Improved Testing**: Team-specific test suites and CI pipelines

## Migration Timeline

- **Week 1-2**: Complete analysis and finalize design
- **Week 3-4**: Extract interfaces and create common package structure
- **Week 5-8**: Migrate SIG packages (2 SIGs per week)
- **Week 9**: Update all imports and references
- **Week 10**: Final testing and validation
- **Week 11**: Documentation and cleanup

## Risks and Mitigations

**Risk**: Breaking existing functionality during migration
**Mitigation**: Gradual migration with extensive testing at each step

**Risk**: Increased complexity due to interface overhead
**Mitigation**: Keep interfaces minimal and well-documented

**Risk**: Team coordination challenges
**Mitigation**: Regular sync meetings and clear communication channels

## Success Metrics

- All SIGs have clearly defined code boundaries
- Build times remain stable or improve
- Test execution time remains stable
- Number of cross-SIG merge conflicts decreases
- Developer satisfaction with code organization increases

---

*This document will be updated as the refactoring progresses.*