package pci

import (
	"strings"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
)

func TestCheckGpuVendor(t *testing.T) {
	gpuVendorId := utils.HexInt(0xb33f)

	hwInfoGpu := pci.Device{
		DeviceClass:          0x0300,
		VendorId:             uint16(gpuVendorId),
		DeviceId:             0,
		SubvendorId:          nil,
		SubdeviceId:          nil,
		AdditionalProperties: map[string]any{
			//VRam:              nil,
			//ComputeCapability: nil,
		},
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
		DeviceClass: 0x0300,
		VendorId:    0x0,
		DeviceId:    0x0,
		SubvendorId: nil,
		SubdeviceId: nil,
		AdditionalProperties: map[string]any{
			"vram": uint64(5000000000),
		},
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
		DeviceClass: 0x0300,
		AdditionalProperties: map[string]any{
			"compute-capability": "6.1",
		},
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
		{"minimum equal with leading zero", ">=580.95.5", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, ""},
		{"minimum newer", ">=580.95.5", 0x10de, map[string]any{"nvidia-driver-version": "580.95.06"}, ""},
		{"minimum older", ">=580.95.5", 0x10de, map[string]any{"nvidia-driver-version": "580.95.04"}, "does not satisfy"},
		{"maximum equal", "<=580.95.05", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, ""},
		{"maximum newer", "<=580.95.05", 0x10de, map[string]any{"nvidia-driver-version": "581.0.0"}, "does not satisfy"},
		{"exact equal", "=580.95.05", 0x10de, map[string]any{"nvidia-driver-version": "580.95.5"}, ""},
		{"exact different", "=580.95.05", 0x10de, map[string]any{"nvidia-driver-version": "580.95.6"}, "does not satisfy"},
		{"range", ">=580.95.05, <590.0.0", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, ""},
		{"range upper boundary", ">=580.95.05, <590.0.0", 0x10de, map[string]any{"nvidia-driver-version": "590.0.0"}, "does not satisfy"},
		{"missing", ">=580.0", 0x10de, nil, "not reported"},
		{"nil value", ">=580.0", 0x10de, map[string]any{"nvidia-driver-version": nil}, "invalid NVIDIA driver version type"},
		{"wrong type", ">=580.0", 0x10de, map[string]any{"nvidia-driver-version": 580}, "invalid NVIDIA driver version type"},
		{"malformed version", ">=580.0", 0x10de, map[string]any{"nvidia-driver-version": "invalid"}, "parsing NVIDIA driver version"},
		{"malformed constraint", ">=invalid", 0x10de, map[string]any{"nvidia-driver-version": "580.95.05"}, "parsing constraint"},
		{"unsupported Intel vendor", ">=580.0", 0x8086, map[string]any{"nvidia-driver-version": "580.95.05"}, "not supported for vendor 0x8086"},
		{"unsupported AMD vendor", ">=580.0", 0x1002, map[string]any{"nvidia-driver-version": "580.95.05"}, "not supported for vendor 0x1002"},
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

	required := ">=580.0"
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
		DeviceClass: 0x0300,
		AdditionalProperties: map[string]any{
			"microarchitecture": "gfx1152",
		},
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
