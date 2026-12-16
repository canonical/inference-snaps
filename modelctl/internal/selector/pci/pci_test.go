package pci

import (
	"strings"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"github.com/canonical/lscompute/pkg/machine/device/pci/amd"
	"github.com/canonical/lscompute/pkg/machine/device/pci/intel"
	"github.com/canonical/lscompute/pkg/machine/device/pci/nvidia"
)

func TestCheckGpuVendor(t *testing.T) {
	gpuVendorId := utils.HexInt(0xb33f)

	hwInfoGpu := pci.Device{
		DeviceClass: 0x0300,
		VendorId:    uint16(gpuVendorId),
		DeviceId:    0,
		SubvendorId: nil,
		SubdeviceId: nil,
	}

	testPciDevices := []pciDevice{{Device: hwInfoGpu}}

	device := engines.Device{
		Type:     "gpu",
		Bus:      "pci",
		VendorId: &gpuVendorId,
	}

	availableDevices := filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	_, scoreIssues := scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("GPU vendor should match: %s", strings.Join(scoreIssues, ", "))
	}

	// Same value, upper case string
	gpuVendorId = utils.HexInt(0xB33F)
	availableDevices = filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	_, scoreIssues = scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("GPU vendor should match: %s", strings.Join(scoreIssues, ", "))
	}

	gpuVendorId = utils.HexInt(0x1337)
	availableDevices = filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	_, scoreIssues = scorePciDevices(device, availableDevices)
	if len(scoreIssues) == 0 {
		t.Fatalf("GPU vendor should NOT match")
	}
}

func TestCheckGpuVram(t *testing.T) {

	hwInfoGpu := pci.Device{
		DeviceClass:          0x0300,
		VendorId:             0x0,
		DeviceId:             0x0,
		SubvendorId:          nil,
		SubdeviceId:          nil,
		AdditionalProperties: &intel.GpuProperties{Vram: 5000000000},
	}

	testPciDevices := []pciDevice{{Device: hwInfoGpu}}

	requiredVram := "4G"
	device := engines.Device{
		Type:     "gpu",
		Bus:      "pci",
		VendorId: nil,
		VRam:     &requiredVram,
	}

	availableDevices := filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues := scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("GPU vram should be enough: %s", strings.Join(scoreIssues, ", "))
	}

	requiredVram = "24G"
	availableDevices = filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues = scorePciDevices(device, availableDevices)
	if len(scoreIssues) == 0 || scoredDevices[0].Score != 0 {
		t.Fatalf("GPU vram should NOT be enough")
	}
}

func TestCheckComputeCapability(t *testing.T) {

	hwInfoGpu := pci.Device{
		DeviceClass:          0x0300,
		AdditionalProperties: &nvidia.GpuProperties{ComputeCapability: "6.1"},
	}

	testPciDevices := []pciDevice{{Device: hwInfoGpu}}

	requiredComputeCapability := ">=6.0, <7.0"
	device := engines.Device{
		Type:              "gpu",
		Bus:               "pci",
		VendorId:          nil,
		ComputeCapability: &requiredComputeCapability,
	}

	availableDevices := filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues := scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("GPU compute-capability should match: %s", strings.Join(scoreIssues, ", "))
	}

	requiredComputeCapability = ">=7.0"
	availableDevices = filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues = scorePciDevices(device, availableDevices)
	if len(scoreIssues) == 0 || scoredDevices[0].Score != 0 {
		t.Fatalf("GPU compute-capability should NOT match")
	}
}

func TestCheckDriverVersion(t *testing.T) {
	tests := []struct {
		name       string
		constraint string
		vendor     uint16
		properties map[string]any
		wantError  string
	}{
		{"branch equal ignores minor and patch", "==580", 0x10de, map[string]any{"nvidia-driver-version": "580.1.0"}, ""},
		{"branch minimum", ">=580", 0x10de, map[string]any{"nvidia-driver-version": "580.159.03"}, ""},
		{"newer branch", ">=580", 0x10de, map[string]any{"nvidia-driver-version": "581.0"}, ""},
		{"older branch", ">=580", 0x10de, map[string]any{"nvidia-driver-version": "579.999.999"}, "does not satisfy"},
		{"branch range rejected", ">=580, <590", 0x10de, map[string]any{"nvidia-driver-version": "589.0.0.1"}, "parsing constraint"},
		{"two-component version", "==580", 0x10de, map[string]any{"nvidia-driver-version": "580.159"}, ""},
		{"four-component version", "==580", 0x10de, map[string]any{"nvidia-driver-version": "580.159.03.1"}, ""},
		{"missing", ">=580", 0x10de, nil, "not reported"},
		{"nil value", ">=580", 0x10de, map[string]any{"nvidia-driver-version": nil}, "invalid NVIDIA driver version type"},
		{"wrong type", ">=580", 0x10de, map[string]any{"nvidia-driver-version": 580}, "invalid NVIDIA driver version type"},
		{"malformed version", ">=580", 0x10de, map[string]any{"nvidia-driver-version": "invalid"}, "parsing driver version"},
		{"malformed constraint", ">=invalid", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, "parsing constraint"},
		{"dotted constraint", ">=580.95.05", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, "branch-only"},
		{"unsupported Intel vendor", ">=580", 0x8086, map[string]any{"nvidia-driver-version": "580.159.03"}, "not supported for vendor 0x8086"},
		{"unsupported AMD vendor", ">=580", 0x1002, map[string]any{"nvidia-driver-version": "580.159.03"}, "not supported for vendor 0x1002"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkDriverVersion(tt.constraint, pci.Device{VendorId: tt.vendor, AdditionalProperties: tt.properties})
			if tt.wantError == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantError != "" && (err == nil || !strings.Contains(err.Error(), tt.wantError)) {
				t.Fatalf("got error %v, want %q", err, tt.wantError)
			}
		})
	}
}

func TestDriverVersionCompatibilityAndScore(t *testing.T) {
	host := pci.Device{DeviceClass: 0x0300, VendorId: 0x10de}
	device := engines.Device{Type: "gpu"}
	baseScore, issues := scorePciDevice(device, host)
	if baseScore == 0 || len(issues) != 0 {
		t.Fatalf("unconstrained GPU should match: score %d, issues %v", baseScore, issues)
	}

	required := ">=580"
	device.DriverVersion = &required
	score, issues := scorePciDevice(device, host)
	if score != 0 || len(issues) == 0 || !strings.Contains(issues[0], "not reported") {
		t.Fatalf("missing driver must be reported: score %d, issues %v", score, issues)
	}

	host.AdditionalProperties = map[string]any{"nvidia-driver-version": "580.95.05"}
	score, issues = scorePciDevice(device, host)
	if score != baseScore || len(issues) != 0 {
		t.Fatalf("matching driver should preserve score %d: score %d, issues %v", baseScore, score, issues)
	}
}

func TestCheckNpuDriver(t *testing.T) {
	npuVendorId := utils.HexInt(0x8086)
	npuDeviceId := utils.HexInt(0x643e)

	hwInfo := pci.Device{
		DeviceClass: 0x1200,
		VendorId:    uint16(npuVendorId),
		DeviceId:    uint16(npuDeviceId),
		SubvendorId: nil,
		SubdeviceId: nil,
	}

	testPciDevices := []pciDevice{{Device: hwInfo}}

	device := engines.Device{
		Bus:             "pci",
		VendorId:        &npuVendorId,
		DeviceId:        &npuDeviceId,
		SnapConnections: []string{"intel-npu", "npu-libs"},
	}

	availableDevices := filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	_, scoreIssues := scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("NPU with driver should match: %s", strings.Join(scoreIssues, ", "))
	}

	// TODO test the negative case
}

func TestCheckNpuTypeSignalProcessing(t *testing.T) {
	tests := []struct {
		name     string
		device   pci.Device
		expected bool
	}{
		{"amd xdna2 npu", pci.Device{DeviceClass: 0x1180, VendorId: 0x1022, DeviceId: 0x17f0}, true},
		{"amd xdna1 npu", pci.Device{DeviceClass: 0x1180, VendorId: 0x1022, DeviceId: 0x1502}, true},
		{"other signal processing subclass", pci.Device{DeviceClass: 0x1101, VendorId: 0x8086, DeviceId: 0x0001}, true},
		{"host bridge", pci.Device{DeviceClass: 0x0600, VendorId: 0x1022, DeviceId: 0x17f0}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, typ := range []string{"npu", "tpu"} {
				if got := checkType(typ, tc.device); got != tc.expected {
					t.Errorf("checkType(%q) = %v, want %v", typ, got, tc.expected)
				}
			}
			if checkType("gpu", tc.device) {
				t.Errorf("checkType(gpu) must not match")
			}
		})
	}
}

func TestCheckMicroarchitecture(t *testing.T) {

	hwInfoGpu := pci.Device{
		DeviceClass:          0x0300,
		AdditionalProperties: &amd.GpuProperties{Microarchitecture: "gfx1152"},
	}

	testPciDevices := []pciDevice{{Device: hwInfoGpu}}

	requiredMicroarchitecture := "gfx1152"
	device := engines.Device{
		Type:              "gpu",
		Bus:               "pci",
		VendorId:          nil,
		Microarchitecture: &requiredMicroarchitecture,
	}

	availableDevices := filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues := scorePciDevices(device, availableDevices)
	if len(scoreIssues) != 0 {
		t.Fatalf("GPU microarchitecture should match: %s", strings.Join(scoreIssues, ", "))
	}

	requiredMicroarchitecture = "gfx2200"
	availableDevices = filterPciDevices(testPciDevices, device.VendorId, device.DeviceId)
	scoredDevices, scoreIssues = scorePciDevices(device, availableDevices)
	if len(scoreIssues) == 0 || scoredDevices[0].Score != 0 {
		t.Fatalf("GPU microarchitecture should NOT match")
	}
}

func TestCheckGpuPropertiesNotReported(t *testing.T) {
	if err := checkMicroarchitecture("gfx1152", pci.Device{
		AdditionalProperties: &amd.GpuProperties{},
	}); err == nil || err.Error() != "microarchitecture not reported" {
		t.Errorf("checkMicroarchitecture() error = %v, want microarchitecture not reported", err)
	}

	if err := checkComputeCapability(">=6.0", pci.Device{
		AdditionalProperties: &nvidia.GpuProperties{},
	}); err == nil || err.Error() != "compute-capability not reported" {
		t.Errorf("checkComputeCapability() error = %v, want compute-capability not reported", err)
	}
}
