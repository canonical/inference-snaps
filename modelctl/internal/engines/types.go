package engines

import (
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
)

type CompatibilityReport struct {
	CompatibleMemory bool
	RequiredMemory   uint64
	TotalRAM         uint64
	TotalSwap        uint64

	CompatibleDisk     bool
	RequiredDiskSpace  uint64
	AvailableDiskSpace uint64

	CompatibleDevices bool
}

type ScoredManifest struct {
	Manifest            `yaml:",inline"`
	Score               int                 `yaml:"score" json:"score"`
	CompatibilityReport CompatibilityReport `yaml:"-" json:"-"`
}

type Manifest struct {
	Name         string `yaml:"name" json:"name"`
	Summary      string `yaml:"summary" json:"summary"`
	Description  string `yaml:"description,omitempty" json:"description,omitempty"`
	Vendor       string `yaml:"vendor" json:"vendor"`
	Experimental *bool  `yaml:"experimental,omitempty" json:"experimental,omitempty"`

	Devices Devices `yaml:"devices" json:"devices"`

	Runtime string `yaml:"runtime,omitempty" json:"runtime"`
	Model   Model  `yaml:"model,omitempty" json:"model"`

	Configurations Configurations `yaml:"configurations" json:"configurations"`
}

type Devices struct {
	Anyof []Device `yaml:"anyof,omitempty" json:"anyof"`
	Allof []Device `yaml:"allof,omitempty" json:"allof"`
}

type Device struct {
	// General
	Type string `yaml:"type,omitempty" json:"type,omitempty"` // cpu, gpu, npu or nil
	Bus  string `yaml:"bus,omitempty" json:"bus,omitempty"`   // pci, usb, fastrpc or nil

	// CPUs
	Architecture *string `yaml:"architecture,omitempty" json:"architecture,omitempty"`

	// CPU x86
	ManufacturerId *string  `yaml:"manufacturer-id,omitempty" json:"manufacturer-id,omitempty"`
	Flags          []string `yaml:"flags,omitempty" json:"flags,omitempty"`

	// CPU arm64
	ImplementerId *utils.HexInt `yaml:"implementer-id,omitempty" json:"implementer-id,omitempty"`
	PartNumber    *utils.HexInt `yaml:"part-number,omitempty" json:"part-number,omitempty"`
	Features      []string      `yaml:"features,omitempty" json:"features,omitempty"`

	// PCI
	VendorId *utils.HexInt `yaml:"vendor-id,omitempty" json:"vendor-id,omitempty"`
	DeviceId *utils.HexInt `yaml:"device-id,omitempty" json:"device-id,omitempty"`

	// GPU additional properties
	VRam              *string `yaml:"vram,omitempty" json:"vram,omitempty"`
	Microarchitecture *string `yaml:"microarchitecture,omitempty" json:"microarchitecture,omitempty"`
	ComputeCapability *string `yaml:"compute-capability,omitempty" json:"compute-capability,omitempty"`
	DriverVersion     *string `yaml:"driver-version,omitempty" json:"driver-version,omitempty"`

	// Drivers
	SnapConnections []string `yaml:"snap-connections,omitempty" json:"snap-connections,omitempty"`

	// General
	CompatibilityIssues []string `yaml:"compatibility-issues,omitempty" json:"compatibility-issues,omitempty"`
}

type Configurations map[string]interface{}

type Model struct {
	Default string   `yaml:"default" json:"default"`
	Options []string `yaml:"options" json:"options"`
}

func (manifest Manifest) IsExperimental() bool {
	return manifest.Experimental != nil && *manifest.Experimental
}

func (c CompatibilityReport) EngineCompatible() bool {
	return c.CompatibleMemory && c.CompatibleDisk && c.CompatibleDevices
}
