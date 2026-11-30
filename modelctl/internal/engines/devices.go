package engines

import (
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/constants"
)

func (devices Devices) validate() error {
	for i, device := range devices.Allof {
		err := device.validate()
		if err != nil {
			return fmt.Errorf("invalid device: allof %d/%d: %v", i+1, len(devices.Allof), err)
		}
	}

	for i, device := range devices.Anyof {
		err := device.validate()
		if err != nil {
			return fmt.Errorf("invalid device: anyof %d/%d: %v", i+1, len(devices.Anyof), err)
		}
	}

	return nil
}

func (device Device) validate() error {
	switch device.Type {
	case "cpu":
		err := device.validateCpu()
		if err != nil {
			return fmt.Errorf("cpu: %v", err)
		}
	case "gpu":
		err := device.validateGpu()
		if err != nil {
			return fmt.Errorf("gpu: %v", err)
		}
	case "npu":
		err := device.validateNpu()
		if err != nil {
			return fmt.Errorf("npu: %v", err)
		}
	case "":
		err := device.validateTypelessDevice()
		if err != nil {
			return fmt.Errorf("typeless: %v", err)
		}
	default:
		return fmt.Errorf("invalid device type: %v", device.Type)
	}
	return nil
}

func (device Device) validateGpu() error {
	extraFields := []string{
		"VRam",
		"Microarchitecture",
		"ComputeCapability",
		"DriverVersion",
	}

	err := device.validateBus(extraFields)
	if err != nil {
		return fmt.Errorf("bus: %v", err)
	}

	if device.ComputeCapability != nil {
		if _, err := semver.NewConstraint(*device.ComputeCapability); err != nil {
			return fmt.Errorf("compute-capability: invalid constraint %q: %v", *device.ComputeCapability, err)
		}
	}

	if device.DriverVersion != nil {
		// Without a vendor, only the currently supported NVIDIA constraint syntax is valid.
		vendor := constants.PciVendorNvidia
		if device.VendorId != nil {
			vendor = int(*device.VendorId)
		}
		switch vendor {
		case constants.PciVendorNvidia:
			if _, err := semver.NewConstraint(*device.DriverVersion); err != nil {
				return fmt.Errorf("driver-version: invalid constraint %q: %w", *device.DriverVersion, err)
			}
		default:
			return fmt.Errorf("driver-version: unsupported vendor: 0x%04x", vendor)
		}
	}

	return nil
}

func (device Device) validateNpu() error {
	err := device.validateBus(nil)
	if err != nil {
		return fmt.Errorf("bus: %v", err)
	}
	return nil
}

func (device Device) validateTypelessDevice() error {
	err := device.validateBus(nil)
	if err != nil {
		return fmt.Errorf("bus: %v", err)
	}
	return nil
}
