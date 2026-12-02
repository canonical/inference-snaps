package engines

import (
	"strings"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/constants"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
)

func TestDeviceType(t *testing.T) {

	t.Run("Type CPU", func(t *testing.T) {
		arch := constants.Amd64
		device := Device{
			Type:         "cpu",
			Architecture: &arch,
		}

		err := device.validate()
		if err != nil {
			t.Fatalf("Type cpu should be valid: %v", err)
		}
	})
	t.Run("Type GPU", func(t *testing.T) {
		device := Device{Type: "gpu"}

		err := device.validate()
		if err != nil {
			t.Fatalf("Type gpu should be valid: %v", err)
		}
	})
	t.Run("Type NPU", func(t *testing.T) {
		device := Device{Type: "npu"}

		err := device.validate()
		if err != nil {
			t.Fatalf("Type npu should be valid: %v", err)
		}
	})
	t.Run("Type empty", func(t *testing.T) {
		device := Device{Type: ""}

		err := device.validate()
		if err != nil {
			t.Fatalf("Empty type should be valid: %v", err)
		}
	})
	t.Run("Type invalid", func(t *testing.T) {
		device := Device{Type: "test"}

		err := device.validate()
		if err == nil {
			t.Fatalf("Invalid type should be invalid: %v", err)
		}
		t.Log(err)
	})
}

func TestDeviceGpu(t *testing.T) {
	device := Device{}
	device.Type = "gpu"
	device.Bus = ""

	t.Run("GPU valid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue

		vram := "1G"
		device.VRam = &vram

		computeCap := "12.4"
		device.ComputeCapability = &computeCap

		err := device.validate()
		if err != nil {
			t.Fatalf("GPU fields should be valid: %v", err)
		}
	})

	t.Run("GPU invalid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue

		vram := "1G"
		device.VRam = &vram

		manufacturer := "test"
		device.ManufacturerId = &manufacturer

		err := device.validate()
		if err == nil {
			t.Fatal("GPU fields should be invalid")
		}
		t.Log(err)
	})

	t.Run("GPU valid compute-capability constraint", func(t *testing.T) {
		device := Device{Type: "gpu", Bus: "pci"}
		computeCap := ">=6.0, <7.0"
		device.ComputeCapability = &computeCap

		err := device.validate()
		if err != nil {
			t.Fatalf("GPU compute-capability constraint should be valid: %v", err)
		}
	})

	t.Run("GPU invalid compute-capability constraint", func(t *testing.T) {
		device := Device{Type: "gpu", Bus: "pci"}
		computeCap := ">=not-a-version"
		device.ComputeCapability = &computeCap

		err := device.validate()
		if err == nil {
			t.Fatal("GPU compute-capability constraint should be invalid")
		}
		t.Log(err)
	})

	t.Run("GPU valid driver-version", func(t *testing.T) {
		vendorID := utils.HexInt(constants.PciVendorNvidia)
		driverVersion := ">=550, <580"
		device := Device{
			Type:          "gpu",
			Bus:           "pci",
			VendorId:      &vendorID,
			DriverVersion: &driverVersion,
		}

		err := device.validate()
		if err != nil {
			t.Fatalf("GPU driver-version should be valid: %v", err)
		}
	})

	t.Run("GPU driver-version must specify branches only", func(t *testing.T) {
		vendorID := utils.HexInt(constants.PciVendorNvidia)
		driverVersion := ">=550.54.14"
		device := Device{
			Type:          "gpu",
			Bus:           "pci",
			VendorId:      &vendorID,
			DriverVersion: &driverVersion,
		}

		err := device.validate()
		if err == nil || !strings.Contains(err.Error(), "branch-only") {
			t.Fatalf("expected branch-only constraint error, got: %v", err)
		}
	})

	t.Run("GPU driver-version with unsupported vendor", func(t *testing.T) {
		vendorID := utils.HexInt(constants.PciVendorAmd)
		driverVersion := ">=550"
		device := Device{
			Type:          "gpu",
			Bus:           "pci",
			VendorId:      &vendorID,
			DriverVersion: &driverVersion,
		}

		err := device.validate()
		if err == nil {
			t.Fatal("GPU driver-version with unsupported vendor should be invalid")
		}
		if !strings.Contains(err.Error(), "unsupported vendor") {
			t.Fatalf("expected unsupported vendor error, got: %v", err)
		}
		t.Log(err)
	})

	t.Run("GPU driver-version without vendor ID", func(t *testing.T) {
		driverVersion := ">=550"
		device := Device{
			Type:          "gpu",
			Bus:           "pci",
			DriverVersion: &driverVersion,
		}

		err := device.validate()
		if err == nil {
			t.Fatal("GPU driver-version without vendor ID should be invalid")
		}
		if !strings.Contains(err.Error(), "missing vendor ID") {
			t.Fatalf("expected missing vendor ID error, got: %v", err)
		}
		t.Log(err)
	})
}

func TestDeviceNpu(t *testing.T) {
	device := Device{}
	device.Type = "npu"
	device.Bus = ""

	t.Run("NPU valid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue

		err := device.validate()
		if err != nil {
			t.Fatalf("NPU fields should be valid: %v", err)
		}
	})

	t.Run("NPU invalid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue

		vram := "1G"
		device.VRam = &vram

		computeCap := "12.4"
		device.ComputeCapability = &computeCap

		err := device.validate()
		if err == nil {
			t.Fatal("NPU fields should be invalid")
		}
		t.Log(err)
	})

	t.Run("NPU fastrpc valid fields", func(t *testing.T) {
		device = Device{Type: "npu", Bus: "fastrpc"}

		err := device.validate()
		if err != nil {
			t.Fatalf("NPU fastrpc fields should be valid: %v", err)
		}
	})

	t.Run("NPU fastrpc invalid fields", func(t *testing.T) {
		device = Device{Type: "npu", Bus: "fastrpc"}
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue

		err := device.validate()
		if err == nil {
			t.Fatal("NPU fastrpc fields should be invalid")
		}
		t.Log(err)
	})
}

func TestDeviceTypeless(t *testing.T) {
	device := Device{}
	device.Type = ""
	device.Bus = "pci"

	t.Run("PCI valid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue
		err := device.validate()
		if err != nil {
			t.Fatalf("PCI device fields should be valid: %v", err)
		}
	})

	t.Run("PCI invalid fields", func(t *testing.T) {
		hexValue := utils.HexInt(0xAA)
		device.VendorId = &hexValue
		device.DeviceId = &hexValue
		device.Features = []string{"one", "two"}
		err := device.validate()
		if err == nil {
			t.Fatal("PCI device fields should be invalid")
		}
		t.Log(err)
	})
}
