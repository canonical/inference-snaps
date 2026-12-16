package selector

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"github.com/canonical/lscompute/pkg/machine/device/pci/nvidia"
	"go.yaml.in/yaml/v4"
)

// Test that the expected engine is chosen from a list of engines
// device, engines, expected engine

type machineTopEngine struct {
	machine   string
	engines   []string
	topEngine string
}

var topEngineSets = []machineTopEngine{
	{
		// Ampere One machine should use ampere engine, not generic arm neon engine
		machine:   "ampere-one-m-banshee-12",
		engines:   []string{"ampere", "arm-neon"},
		topEngine: "ampere",
	},
	{
		// Ampere Altra machine should use ampere-altra engine, not generic arm neon engine
		machine:   "hp-proliant-rl300-gen11-altra",
		engines:   []string{"ampere-altra", "arm-neon"},
		topEngine: "ampere-altra",
	},
	{
		// Old CPU with Intel dGPU and NVIDIA dGPU - using intel-gpu because nvidia requires newer CPU flags
		machine:   "i5-3570k+arc-a580+gtx1080ti",
		engines:   []string{"cpu-avx1", "cuda-generic", "intel-cpu", "intel-gpu"},
		topEngine: "intel-gpu",
	},
	{
		// Machine with Intel CPU and Intel GPU should use GPU
		machine:   "mustang",
		engines:   []string{"cpu-avx1", "cpu-avx2", "cpu-avx512", "intel-cpu", "intel-gpu"},
		topEngine: "intel-gpu",
	},
	{
		// Machine with Intel iGPU and NVIDIA dGPU - always try and offload to dGPU if possible
		machine:   "system76-addw4",
		engines:   []string{"cpu-avx1", "cpu-avx2", "cuda-generic", "intel-cpu", "intel-gpu"},
		topEngine: "cuda-generic",
	},
	{
		// Machine with avx2 should prefer avx2 engine
		machine:   "xps13-7390",
		engines:   []string{"cpu-avx1", "cpu-avx2"},
		topEngine: "cpu-avx2",
	},
	{
		// Machine with Intel CPU should prefer intel-cpu engine above generic cpu engines
		machine:   "xps13-7390",
		engines:   []string{"cpu-avx1", "cpu-avx2", "intel-cpu"},
		topEngine: "intel-cpu",
	},
}

func TestTopEngine(t *testing.T) {
	for _, testSet := range topEngineSets {
		t.Run(testSet.machine+"/"+testSet.topEngine, func(t *testing.T) {
			var manifests []engines.Manifest
			for _, engineName := range testSet.engines {
				manifestFile := fmt.Sprintf("../../test_data/engines/%s/%s", engineName, engines.ManifestFilename)
				data, err := os.ReadFile(manifestFile)
				if err != nil {
					t.Fatal(err)
				}

				var manifest engines.Manifest
				err = yaml.Unmarshal(data, &manifest)
				if err != nil {
					t.Fatal(err)
				}

				manifests = append(manifests, manifest)
			}

			machineInfo, err := machineFixture(testSet.machine)
			if err != nil {
				t.Fatal(err)
			}

			scoredEngines, err := ScoreEngines(machineInfo, manifests)
			if err != nil {
				t.Fatal(err)
			}

			topEngine, err := TopEngine(scoredEngines)
			if err != nil {
				t.Fatal(err)
			}

			if topEngine.Name != testSet.topEngine {
				for _, engine := range scoredEngines {
					t.Logf("%s=%d %v", engine.Name, engine.Score, engine.CompatibilityReport)
				}
				t.Errorf("Top engine name: %s, expected: %s", topEngine.Name, testSet.topEngine)
			}
		})
	}
}

func TestDriverVersionSelection(t *testing.T) {
	m := &machine.Machine{PCIDevices: []pci.Device{
		{Slot: "old", DeviceClass: 0x0300, VendorId: 0x10de,
			AdditionalProperties: &nvidia.GpuProperties{
				Vram:          uint64(16_000_000_000),
				DriverVersion: "570.0.0",
			}},
		{Slot: "new", DeviceClass: 0x0300, VendorId: 0x10de,
			AdditionalProperties: &nvidia.GpuProperties{
				Vram:          uint64(4_000_000_000),
				DriverVersion: "580.95.05",
			}},
	}}

	for _, group := range []string{"allof", "anyof"} {
		t.Run(group, func(t *testing.T) {
			data := fmt.Sprintf("devices:\n  %s:\n    - type: gpu\n      vram: 8G\n      driver-version: '>=580'\n", group)
			var manifest engines.Manifest
			if err := yaml.Unmarshal([]byte(data), &manifest); err != nil {
				t.Fatal(err)
			}
			scored, err := ScoreEngines(m, []engines.Manifest{manifest})
			if err != nil {
				t.Fatal(err)
			}
			if scored[0].CompatibilityReport.CompatibleDevices || scored[0].Score != 0 {
				t.Fatal("properties from different GPUs must not satisfy one device requirement")
			}
			devices := scored[0].Devices.Anyof
			if group == "allof" {
				devices = scored[0].Devices.Allof
			}
			if !strings.Contains(strings.Join(devices[0].CompatibilityIssues, ", "), "driver-version") {
				t.Fatalf("driver incompatibility not reported: %v", devices[0].CompatibilityIssues)
			}

			m.PCIDevices[1].AdditionalProperties.(*nvidia.GpuProperties).Vram = uint64(16_000_000_000)
			scored, err = ScoreEngines(m, []engines.Manifest{manifest})
			if err != nil {
				t.Fatal(err)
			}
			if !scored[0].CompatibilityReport.CompatibleDevices || scored[0].Score == 0 {
				t.Fatal("GPU satisfying both requirements should be compatible")
			}
			m.PCIDevices[1].AdditionalProperties.(*nvidia.GpuProperties).Vram = uint64(4_000_000_000)
		})
	}

	constraint := ">=580"
	vram := "8G"
	fallback := engines.Manifest{Devices: engines.Devices{Anyof: []engines.Device{
		{Type: "gpu", DriverVersion: &constraint, VRam: &vram},
		{Type: "gpu"},
	}}}
	scored, err := ScoreEngines(m, []engines.Manifest{fallback})
	if err != nil {
		t.Fatal(err)
	}
	if !scored[0].CompatibilityReport.CompatibleDevices {
		t.Fatal("anyof should accept a compatible alternative without a driver constraint")
	}
}

func TestMatchReasonsCpu(t *testing.T) {
	manifestFile := fmt.Sprintf("../../test_data/engines/%s/%s", "ampere", engines.ManifestFilename)
	data, err := os.ReadFile(manifestFile)
	if err != nil {
		t.Fatal(err)
	}

	var manifest engines.Manifest
	err = yaml.Unmarshal(data, &manifest)
	if err != nil {
		t.Fatal(err)
	}

	machineInfo, err := machineFixture("xps13-9350")
	if err != nil {
		t.Fatal(err)
	}

	scoredEngines, err := ScoreEngines(machineInfo, []engines.Manifest{manifest})
	if err != nil {
		t.Fatal(err)
	}

	if len(scoredEngines) != 1 {
		t.Fatalf("Scored engines count: %d, expected 1", len(scoredEngines))
	}

	var engine engines.ScoredManifest = scoredEngines[0]
	if engine.CompatibilityReport.EngineCompatible() {
		t.Errorf("Engine should NOT be compatible, but it was marked as compatible: %+v", engine.CompatibilityReport)
	}

	scoredYaml, _ := yaml.Marshal(engine)
	t.Log(string(scoredYaml))
}

func TestMatchReasonsPci(t *testing.T) {
	manifestFile := fmt.Sprintf("../../test_data/engines/%s/%s", "intel-gpu", engines.ManifestFilename)
	data, err := os.ReadFile(manifestFile)
	if err != nil {
		t.Fatal(err)
	}

	var manifest engines.Manifest
	err = yaml.Unmarshal(data, &manifest)
	if err != nil {
		t.Fatal(err)
	}

	machineInfo, err := machineFixture("xps13-9350")
	if err != nil {
		t.Fatal(err)
	}

	scoredEngines, err := ScoreEngines(machineInfo, []engines.Manifest{manifest})
	if err != nil {
		t.Fatal(err)
	}

	if len(scoredEngines) != 1 {
		t.Fatalf("Scored engines count: %d, expected 1", len(scoredEngines))
	}

	var engine engines.ScoredManifest = scoredEngines[0]
	if !engine.CompatibilityReport.EngineCompatible() {
		t.Errorf("Engine should be compatible, but it was marked as incompatible: %+v", engine.CompatibilityReport)
	}

	scoredYaml, _ := yaml.Marshal(engine)
	t.Log(string(scoredYaml))
}
