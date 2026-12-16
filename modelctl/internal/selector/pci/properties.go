package pci

import (
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/constants"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/selector/weights"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"github.com/canonical/lscompute/pkg/machine/device/pci/amd"
	"github.com/canonical/lscompute/pkg/machine/device/pci/intel"
	"github.com/canonical/lscompute/pkg/machine/device/pci/nvidia"
)

// GetVRam returns the VRAM value for a supported GPU property type.
func GetVRam(device pci.Device) (uint64, bool) {
	switch properties := device.AdditionalProperties.(type) {
	case *amd.GpuProperties:
		if properties != nil {
			return properties.Vram, true
		}
	case *intel.GpuProperties:
		if properties != nil {
			return properties.Vram, true
		}
	case *nvidia.GpuProperties:
		if properties != nil {
			return properties.Vram, true
		}
	}
	return 0, false
}

func getMicroarchitecture(device pci.Device) (string, bool) {
	properties, ok := device.AdditionalProperties.(*amd.GpuProperties)
	if !ok || properties == nil {
		return "", false
	}
	return properties.Microarchitecture, properties.Microarchitecture != ""
}

func getComputeCapability(device pci.Device) (string, bool) {
	properties, ok := device.AdditionalProperties.(*nvidia.GpuProperties)
	if !ok || properties == nil {
		return "", false
	}
	return properties.ComputeCapability, properties.ComputeCapability != ""
}

func checkProperties(manifestDevice engines.Device, hostPciDevice pci.Device) (int, error) {
	extraScore := 0

	// vram
	if manifestDevice.VRam != nil {
		err := checkVram(manifestDevice, hostPciDevice)
		if err != nil {
			return 0, fmt.Errorf("checking vram: %v", err)
		}
		extraScore += weights.GpuVRam
	}

	// microarchitecture
	if manifestDevice.Microarchitecture != nil {
		err := checkMicroarchitecture(*manifestDevice.Microarchitecture, hostPciDevice)
		if err != nil {
			return 0, fmt.Errorf("checking microarchitecture: %v", err)
		}
		extraScore += weights.GpuMicroarchitecture
	}
	// compute-capability
	if manifestDevice.ComputeCapability != nil {
		err := checkComputeCapability(*manifestDevice.ComputeCapability, hostPciDevice)
		if err != nil {
			return 0, fmt.Errorf("checking compute-capability: %v", err)
		}
		extraScore += weights.GpuComputeCapability
	}

	if manifestDevice.DriverVersion != nil {
		if err := checkDriverVersion(*manifestDevice.DriverVersion, hostPciDevice); err != nil {
			return 0, fmt.Errorf("checking driver-version: %w", err)
		}
	}

	return extraScore, nil
}

func checkVram(manifestDevice engines.Device, hostPciDevice pci.Device) error {
	vramRequired, err := utils.StringToBytes(*manifestDevice.VRam)
	if err != nil {
		return err
	}
	if vram, ok := GetVRam(hostPciDevice); ok && vram != 0 {
		if vram >= vramRequired {
			return nil
		} else {
			return fmt.Errorf("not enough vram: %d", vram)
		}
	} else {
		// Hardware Info does not list available vram
		return fmt.Errorf("vram not reported")
	}
}

func checkMicroarchitecture(microArchRequired string, hostPciDevice pci.Device) error {
	if microArch, ok := getMicroarchitecture(hostPciDevice); ok {
		if microArch == microArchRequired {
			return nil
		} else {
			return fmt.Errorf("microarchitecture does not match: %s", microArch)
		}
	} else {
		// Hardware Info does not list available microarchitecture
		return fmt.Errorf("microarchitecture not reported")
	}
}

// checkComputeCapability compares the reported compute capability with a semver version range (e.g. ">=6.0, <7.0").
func checkComputeCapability(constraintRequired string, hostPciDevice pci.Device) error {
	constraint, err := semver.NewConstraint(constraintRequired)
	if err != nil {
		return fmt.Errorf("parsing constraint %q: %v", constraintRequired, err)
	}

	if cc, ok := getComputeCapability(hostPciDevice); ok {
		version, err := semver.NewVersion(cc)
		if err != nil {
			return fmt.Errorf("parsing compute-capability %q: %v", cc, err)
		}
		if constraint.Check(version) {
			return nil
		}
		return fmt.Errorf("compute-capability %s does not satisfy %s", cc, constraintRequired)
	}

	// Hardware Info does not list a compute capability
	return fmt.Errorf("compute-capability not reported")
}

func checkDriverVersion(constraintRequired string, hostPciDevice pci.Device) error {
	switch hostPciDevice.VendorId {
	case constants.PciVendorNvidia:
		properties, ok := hostPciDevice.AdditionalProperties.(*nvidia.GpuProperties)
		if !ok || properties == nil {
			return fmt.Errorf("NVIDIA driver version not reported")
		}
		driverString := properties.DriverVersion
		if driverString == "" {
			return fmt.Errorf("NVIDIA driver version not reported")
		}
		matches, err := engines.DriverBranchMatches(constraintRequired, driverString)
		if err != nil {
			return err
		}
		if !matches {
			return fmt.Errorf("NVIDIA driver version %s does not satisfy %s", driverString, constraintRequired)
		}
		return nil
	default:
		return fmt.Errorf("driver-version is not supported for vendor 0x%04x", hostPciDevice.VendorId)
	}
}
