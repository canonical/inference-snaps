package common

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/models"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/testfixtures"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/cpu"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"github.com/canonical/lscompute/pkg/machine/disk"
	"github.com/canonical/lscompute/pkg/machine/memory"
)

// writeModelYAML creates a model manifest at modelsDir/<name>/model.yaml with the given content.
func writeModelYAML(t *testing.T, modelsDir, name, content string) {
	t.Helper()
	dir := filepath.Join(modelsDir, name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "model.yaml"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile model.yaml: %v", err)
	}
}

// makeModelStatusCtx builds a Context with the given active model and a temp modelsDir.
func makeModelStatusCtx(t *testing.T, modelsDir, modelName string) *Context {
	t.Helper()
	cache := storage.NewMockCache()
	if err := cache.SetActiveModel(modelName); err != nil {
		t.Fatalf("SetActiveModel: %v", err)
	}
	return &Context{
		ModelsDir: modelsDir,
		Cache:     cache,
	}
}

func TestModelStatus_ModelNameWithEqualsInValue(t *testing.T) {
	modelsDir := t.TempDir()
	writeModelYAML(t, modelsDir, "my-model", `name: my=model`)
	ctx := makeModelStatusCtx(t, modelsDir, "my-model")

	status, err := ModelStatus(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status["name"] != "my=model" {
		t.Errorf("expected name %q, got %q", "my=model", status["name"])
	}
}

func TestModelStatus_NonExistentModel(t *testing.T) {
	modelsDir := t.TempDir()
	ctx := makeModelStatusCtx(t, modelsDir, "non-existent")

	_, err := ModelStatus(ctx)
	if err == nil {
		t.Fatal("expected error for non-existent model, got nil")
	}
}

func TestGetModelManifestByNameOrAlias(t *testing.T) {
	tests := []struct {
		name         string
		activeEngine string
		modelYAML    string // empty means don't write a model manifest
		engineYAML   string // empty means don't write an engine manifest
		query        string
		wantName     string // non-empty: expect this Name in the returned manifest
		wantAlias    string // non-empty: expect this Alias in the returned manifest
		wantErr      bool   // true: expect any non-nil error
	}{
		{
			name:         "found by alias",
			activeEngine: "my-engine",
			modelYAML:    "name: my-model-id\nalias: my-model\ndisk-size: 1G\n",
			engineYAML:   "name: my-engine\nmodel:\n  options:\n    - my-model-id\n",
			query:        "my-model",
			wantName:     "my-model-id",
		},
		{
			name:         "found by name",
			activeEngine: "my-engine",
			modelYAML:    "name: my-model-id\nalias: my-model\ndisk-size: 1G\n",
			engineYAML:   "name: my-engine\nmodel:\n  options:\n    - my-model-id\n",
			query:        "my-model-id",
			wantAlias:    "my-model",
		},
		{
			name:         "no active engine",
			activeEngine: "",
			query:        "my-model",
			wantErr:      true,
		},
		{
			name:         "incompatible with active engine",
			activeEngine: "my-engine",
			modelYAML:    "id: other-model-id\nname: other-model\ndisk-size: 1G\n",
			engineYAML:   "name: my-engine\nmodel:\n  options:\n    - some-other-model-id\n",
			query:        "other-model",
			wantErr:      true,
		},
		{
			name:         "model does not exist",
			activeEngine: "my-engine",
			engineYAML:   "name: my-engine\nmodel:\n  options: []\n",
			query:        "nonexistent-model",
			wantErr:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			modelsDir := t.TempDir()
			enginesDir := t.TempDir()

			if tc.modelYAML != "" {
				writeModelYAML(t, modelsDir, "my-model", tc.modelYAML)
			}
			if tc.engineYAML != "" {
				writeEngineYAML(t, enginesDir, "my-engine", tc.engineYAML)
			}

			cache := storage.NewMockCache()
			if err := cache.SetActiveEngine(tc.activeEngine); err != nil {
				t.Fatalf("SetActiveEngine: %v", err)
			}
			ctx := &Context{ModelsDir: modelsDir, EnginesDir: enginesDir, Cache: cache}

			manifest, err := GetModelManifestByNameOrAlias(ctx, tc.query)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantName != "" && manifest.Name != tc.wantName {
				t.Errorf("expected Name %q, got %q", tc.wantName, manifest.Name)
			}
			if tc.wantAlias != "" && manifest.Alias != tc.wantAlias {
				t.Errorf("expected Alias %q, got %q", tc.wantAlias, manifest.Alias)
			}
		})
	}
}

func TestGetModelDetailsWithoutSuitableGpu(t *testing.T) {
	const modelName = "4b-it-int4-fq-ov"

	for _, test := range []struct {
		name          string
		availableDisk uint64
		wantIssues    []string
	}{
		{name: "enough disk space", availableDisk: 100_000_000_000, wantIssues: []string{"no suitable GPU device found"}},
		{name: "low disk space", availableDisk: 1, wantIssues: []string{"no suitable GPU device found", "insufficient disk space"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("SNAP_COMPONENTS", t.TempDir())

			cache := storage.NewMockCache()
			if err := cache.SetActiveEngine("intel-gpu"); err != nil {
				t.Fatalf("SetActiveEngine: %v", err)
			}
			ctx := &Context{
				ModelsDir:  "../../test_data/models",
				EnginesDir: "../../test_data/engines",
				Cache:      cache,
			}
			machineWithoutGpu, err := testfixtures.Machine("dummy-machine")
			if err != nil {
				t.Fatal(err)
			}
			machineWithoutGpu.Disk[0].Available = test.availableDisk

			modelDetails, err := GetModelDetailsByNameOrAlias(ctx, modelName, machineWithoutGpu)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if modelDetails.Name != modelName {
				t.Errorf("expected name %q, got %q", modelName, modelDetails.Name)
			}
			if !slices.Equal(modelDetails.CompatibilityIssues, test.wantIssues) {
				t.Errorf("expected compatibility issues %q, got %q", test.wantIssues, modelDetails.CompatibilityIssues)
			}
		})
	}
}

func TestSelectModelWithoutSuitableGpu(t *testing.T) {
	t.Setenv("SNAP_COMPONENTS", t.TempDir())

	modelsDir := t.TempDir()
	writeModelYAML(t, modelsDir, "small", "name: small\ndisk-size: 2\nrequired-memory: 0\n")
	hostMachine := &machine.Machine{}
	hostMachine.Memory.TotalRam = 100
	hostMachine.Disk = []disk.Disk{{Path: "/var/lib/snapd/snaps", Available: 100}}
	engine := engines.Manifest{Model: engines.Model{Options: []string{"small"}}}
	engine.Devices.Allof = []engines.Device{{Type: "gpu"}}

	selected, scoredModels, err := SelectModel(&Context{ModelsDir: modelsDir}, engine, "small", hostMachine)
	if !errors.Is(err, ErrInsufficientMemoryForModel) {
		t.Errorf("error = %v, want %v", err, ErrInsufficientMemoryForModel)
	}
	if selected != "" {
		t.Errorf("selected = %q, want no model", selected)
	}
	if len(scoredModels) != 1 {
		t.Fatalf("got %d scored models, want 1", len(scoredModels))
	}
	if report := scoredModels[0].CompatibilityReport; !report.MissingGpu || report.Compatible() {
		t.Errorf("expected model to be incompatible because of the missing GPU, got %+v", report)
	}
}

func TestGetAllModels(t *testing.T) {
	modelsDir := t.TempDir()
	enginesDir := t.TempDir()
	writeModelYAML(t, modelsDir, "model1", "name: model1\nalias: m1\ndisk-size: 1G\n")
	writeModelYAML(t, modelsDir, "model2", "name: model2\nalias: m2\ndisk-size: 2G\n")

	ctx := &Context{ModelsDir: modelsDir, EnginesDir: enginesDir}

	models, err := GetAllModels(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}

	expectedNames := map[string]bool{"model1": true, "model2": true}
	for _, model := range models {
		if !expectedNames[model.Name] {
			t.Errorf("unexpected model name: %s", model.Name)
		}
	}
}

func TestGetAllModelsWithEngines(t *testing.T) {
	modelsDir := t.TempDir()
	enginesDir := t.TempDir()

	writeModelYAML(t, modelsDir, "model1", "name: model1\nalias: m1\ndisk-size: 1G\n")
	writeModelYAML(t, modelsDir, "model2", "name: model2\nalias: m2\ndisk-size: 2G\n")
	writeModelYAML(t, modelsDir, "model3", "name: model3\nalias: m3\ndisk-size: 3G\n")
	writeModelYAML(t, modelsDir, "model4", "name: model4\nalias: m4\ndisk-size: 4G\n")

	writeEngineYAML(t, enginesDir, "engine1", "name: engine1\nmodel:\n  options:\n    - model1\n    - model3\n")
	writeEngineYAML(t, enginesDir, "engine2", "name: engine2\nmodel:\n  options:\n    - model1\n    - model2\n")

	ctx := &Context{ModelsDir: modelsDir, EnginesDir: enginesDir}

	modelsWithEngines, err := GetAllModels(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(modelsWithEngines) != 4 {
		t.Fatalf("expected 4 models, got %d", len(modelsWithEngines))
	}

	for _, modelWithEngines := range modelsWithEngines {
		switch modelWithEngines.Name {
		case "model1":
			if len(modelWithEngines.CompatibleEngines) != 2 || modelWithEngines.CompatibleEngines[0] != "engine1" || modelWithEngines.CompatibleEngines[1] != "engine2" {
				t.Errorf("model1 should be compatible with engine1 and engine2, got: %v", modelWithEngines.CompatibleEngines)
			}
		case "model2":
			if len(modelWithEngines.CompatibleEngines) != 1 || modelWithEngines.CompatibleEngines[0] != "engine2" {
				t.Errorf("model2 should be compatible with engine2, got: %v", modelWithEngines.CompatibleEngines)
			}
		case "model3":
			if len(modelWithEngines.CompatibleEngines) != 1 || modelWithEngines.CompatibleEngines[0] != "engine1" {
				t.Errorf("model3 should be compatible with engine1, got: %v", modelWithEngines.CompatibleEngines)
			}
		case "model4":
			if len(modelWithEngines.CompatibleEngines) != 0 {
				t.Errorf("model4 should not be compatible with any engines, got: %v", modelWithEngines.CompatibleEngines)
			}
		default:
			t.Errorf("unexpected model name: %s", modelWithEngines.Name)
		}
	}
}

func TestAvailableDiskSpace(t *testing.T) {
	machine := new(machine.Machine{})
	machine.Disk = []disk.Disk{
		{
			Available:  1024,
			Total:      2048,
			Path:       "/var/lib/snapd/snaps",
			MountPoint: new("/"),
		},
	}

	diskSpace, err := availableDiskSpace(machine)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diskSpace != 1024 {
		t.Errorf("expected positive available disk space, got: %d", diskSpace)
	}
}

func TestSelectModelMemory(t *testing.T) {
	for _, test := range []struct {
		name          string
		options       []string
		preferred     string
		totalMemory   uint64
		availableDisk uint64
		gpu           bool
		vram          any
		wantModel     string
		wantErr       error
	}{
		{name: "preferred exceeds RAM", options: []string{"small", "large"}, preferred: "large", totalMemory: 8, availableDisk: 100, wantModel: "small"},
		{name: "largest exceeds RAM", options: []string{"small", "large"}, totalMemory: 8, availableDisk: 100, wantModel: "small"},
		{name: "exact memory fit", options: []string{"large"}, preferred: "large", totalMemory: 16, availableDisk: 100, wantModel: "large"},
		{name: "no model fits RAM", options: []string{"small", "large"}, totalMemory: 1, availableDisk: 100, wantErr: ErrInsufficientMemoryForModel},
		{name: "no model fits disk", options: []string{"small", "large"}, totalMemory: 100, availableDisk: 1, wantErr: ErrInsufficientDiskSpaceForModel},
		{name: "memory defaults to disk size", options: []string{"implicit"}, totalMemory: 8, availableDisk: 100, wantErr: ErrInsufficientMemoryForModel},
		{name: "preferred exceeds VRAM", options: []string{"small", "large"}, preferred: "large", totalMemory: 100, availableDisk: 100, gpu: true, vram: uint64(8), wantModel: "small"},
		{name: "no model fits VRAM", options: []string{"small", "large"}, totalMemory: 100, availableDisk: 100, gpu: true, vram: uint64(1), wantErr: ErrInsufficientMemoryForModel},
		{name: "exact VRAM fit", options: []string{"large"}, totalMemory: 1, availableDisk: 100, gpu: true, vram: uint64(16), wantModel: "large"},
		{name: "unified memory uses RAM", options: []string{"small", "large"}, preferred: "large", totalMemory: 8, availableDisk: 100, gpu: true, wantModel: "small"},
	} {
		t.Run(test.name, func(t *testing.T) {
			modelsDir := t.TempDir()
			componentsDir := t.TempDir()

			// Set up SNAP_COMPONENTS for InstalledComponents() calls
			oldSnapComponents := os.Getenv("SNAP_COMPONENTS")
			defer func() {
				if oldSnapComponents != "" {
					err := os.Setenv("SNAP_COMPONENTS", oldSnapComponents)
					if err != nil {
						t.Fatalf("failed to restore SNAP_COMPONENTS: %v", err)
					}
				} else {
					err := os.Unsetenv("SNAP_COMPONENTS")
					if err != nil {
						t.Fatalf("failed to unset SNAP_COMPONENTS: %v", err)
					}
				}
			}()
			err := os.Setenv("SNAP_COMPONENTS", componentsDir)
			if err != nil {
				t.Fatalf("failed to set SNAP_COMPONENTS: %v", err)
			}

			writeModelYAML(t, modelsDir, "small", "name: small\ndisk-size: 2\nrequired-memory: 4\n")
			writeModelYAML(t, modelsDir, "large", "name: large\ndisk-size: 4\nrequired-memory: 16\n")
			writeModelYAML(t, modelsDir, "implicit", "name: implicit\ndisk-size: 16\n")
			hostMachine := &machine.Machine{}
			hostMachine.Memory.TotalRam = test.totalMemory
			hostMachine.Disk = []disk.Disk{{Path: "/var/lib/snapd/snaps", Available: test.availableDisk}}
			engine := engines.Manifest{Model: engines.Model{Options: test.options}}
			if test.gpu {
				engine.Devices.Allof = []engines.Device{{Type: "gpu", VendorId: new(utils.HexInt(0x8086))}}
				hostMachine.PCIDevices = []pci.Device{{
					DeviceClass:          0x0300,
					VendorId:             0x8086,
					AdditionalProperties: map[string]any{"vram": test.vram},
				}}
			}
			selected, scoredModels, err := SelectModel(&Context{ModelsDir: modelsDir}, engine, test.preferred, hostMachine)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if selected != test.wantModel {
				t.Errorf("selected = %q, want %q", selected, test.wantModel)
			}
			for _, model := range scoredModels {
				if !model.CompatibilityReport.Compatible() && model.Score != 0 {
					t.Errorf("incompatible model %q has score %d", model.Name, model.Score)
				}
			}
		})
	}
}

func TestGetRequiredDiskSpaceForModelWithSizes(t *testing.T) {
	for _, test := range []struct {
		name                string
		diskSize            string
		components          []string
		installedComponents []string
		componentSizes      map[string]int64 // nil means no precise sizes available
		wantDiskSpace       uint64
		shouldErr           bool
	}{
		{
			name:                "no components in model, full disk required",
			diskSize:            "10G",
			components:          []string{},
			installedComponents: []string{},
			componentSizes:      nil,
			wantDiskSpace:       10 * 1024 * 1024 * 1024,
			shouldErr:           false,
		},
		{
			name:                "all components installed, zero disk required",
			diskSize:            "10G",
			components:          []string{"comp-a", "comp-b"},
			installedComponents: []string{"comp-a", "comp-b"},
			componentSizes:      nil,
			wantDiskSpace:       0,
			shouldErr:           false,
		},
		{
			name:                "one component installed, partial disk required (precise sizes)",
			diskSize:            "10G",
			components:          []string{"comp-a", "comp-b"},
			installedComponents: []string{"comp-a"},
			componentSizes:      map[string]int64{"comp-b": 3 * 1024 * 1024 * 1024},
			wantDiskSpace:       3 * 1024 * 1024 * 1024, // Only comp-b's size
			shouldErr:           false,
		},
		{
			name:                "no components installed, precise sizes available",
			diskSize:            "10G",
			components:          []string{"comp-a", "comp-b"},
			installedComponents: []string{},
			componentSizes:      map[string]int64{"comp-a": 4 * 1024 * 1024 * 1024, "comp-b": 3 * 1024 * 1024 * 1024},
			wantDiskSpace:       7 * 1024 * 1024 * 1024, // comp-a + comp-b
			shouldErr:           false,
		},
		{
			name:                "no components installed, no precise sizes (conservative fallback)",
			diskSize:            "10G",
			components:          []string{"comp-a", "comp-b"},
			installedComponents: []string{},
			componentSizes:      nil,                     // No precise sizes available
			wantDiskSpace:       10 * 1024 * 1024 * 1024, // Falls back to full disk size
			shouldErr:           false,
		},
		{
			name:                "all components installed in different order, zero disk required",
			diskSize:            "5G",
			components:          []string{"comp-a", "comp-b", "comp-c"},
			installedComponents: []string{"comp-c", "comp-a", "comp-b"},
			componentSizes:      nil,
			wantDiskSpace:       0,
			shouldErr:           false,
		},
		{
			name:                "single component installed when model needs it",
			diskSize:            "2G",
			components:          []string{"single-comp"},
			installedComponents: []string{"single-comp"},
			componentSizes:      nil,
			wantDiskSpace:       0,
			shouldErr:           false,
		},
		{
			name:                "single component missing with precise size",
			diskSize:            "2G",
			components:          []string{"single-comp"},
			installedComponents: []string{},
			componentSizes:      map[string]int64{"single-comp": 1500 * 1024 * 1024}, // 1.5G
			wantDiskSpace:       1500 * 1024 * 1024,
			shouldErr:           false,
		},
		{
			name:                "missing component without size info (conservative fallback)",
			diskSize:            "2G",
			components:          []string{"single-comp"},
			installedComponents: []string{},
			componentSizes:      map[string]int64{},     // Component not in sizes map
			wantDiskSpace:       2 * 1024 * 1024 * 1024, // Falls back to full disk size
			shouldErr:           false,
		},
		{
			name:                "extra installed components beyond model requirements",
			diskSize:            "8G",
			components:          []string{"comp-a"},
			installedComponents: []string{"comp-a", "comp-b", "comp-c"},
			componentSizes:      nil,
			wantDiskSpace:       0,
			shouldErr:           false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			modelsDir := t.TempDir()
			componentsStr := ""
			if len(test.components) > 0 {
				componentsStr = "components:\n"
				for _, comp := range test.components {
					componentsStr += "  - " + comp + "\n"
				}
			}

			modelYaml := "name: test-model\n" +
				"disk-size: " + test.diskSize + "\n" +
				componentsStr

			writeModelYAML(t, modelsDir, "test-model", modelYaml)

			manifest, err := models.LoadManifest(modelsDir, "test-model")
			if err != nil {
				t.Fatalf("failed to load model manifest: %v", err)
			}

			got, err := getRequiredDiskSpaceForModelWithSizes(manifest, test.installedComponents, test.componentSizes)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != test.wantDiskSpace {
				t.Errorf("getRequiredDiskSpaceForModelWithSizes() = %d, want %d", got, test.wantDiskSpace)
			}
		})
	}
}

func TestSelectModelInstalledComponentsLowDisk(t *testing.T) {
	modelsDir := t.TempDir()
	componentsDir := t.TempDir()

	modelYAML := "name: installed-model\n" +
		"disk-size: 4G\n" +
		"required-memory: 2G\n" +
		"components:\n" +
		"  - comp-a\n" +
		"  - comp-b\n"
	writeModelYAML(t, modelsDir, "installed-model", modelYAML)

	writeModelYAML(t, modelsDir, "small", "name: small\ndisk-size: 1G\nrequired-memory: 2G\n")

	if err := os.MkdirAll(filepath.Join(componentsDir, "comp-a"), 0755); err != nil {
		t.Fatalf("MkdirAll comp-a: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(componentsDir, "comp-b"), 0755); err != nil {
		t.Fatalf("MkdirAll comp-b: %v", err)
	}

	oldSnapComponents := os.Getenv("SNAP_COMPONENTS")
	defer func() {
		if oldSnapComponents != "" {
			err := os.Setenv("SNAP_COMPONENTS", oldSnapComponents)
			if err != nil {
				t.Fatalf("failed to restore SNAP_COMPONENTS: %v", err)
			}
		} else {
			err := os.Unsetenv("SNAP_COMPONENTS")
			if err != nil {
				t.Fatalf("failed to unset SNAP_COMPONENTS: %v", err)
			}
		}
	}()
	err := os.Setenv("SNAP_COMPONENTS", componentsDir)
	if err != nil {
		t.Fatalf("failed to set SNAP_COMPONENTS: %v", err)
	}

	hostMachine := &machine.Machine{}
	hostMachine.Memory.TotalRam = 10 * 1024 * 1024 * 1024 // 10 GB
	hostMachine.Disk = []disk.Disk{{Path: "/var/lib/snapd/snaps", Available: 1}}

	engine := engines.Manifest{Model: engines.Model{Options: []string{"installed-model", "small"}}}

	selected, scoredModels, err := SelectModel(
		&Context{ModelsDir: modelsDir},
		engine,
		"installed-model", // Preferred model with all components installed
		hostMachine,
	)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if selected != "installed-model" {
		t.Errorf("selected = %q, want %q (model with installed components should be retained despite low disk)", selected, "installed-model")
	}

	for _, model := range scoredModels {
		if model.Name == "installed-model" {
			if !model.CompatibilityReport.CompatibleDisk {
				t.Errorf("installed-model CompatibleDisk = false, want true (all components installed, so no additional disk needed)")
			}
			if !model.CompatibilityReport.Compatible() {
				t.Errorf("installed-model Compatible() = false, want true")
			}
			break
		}
	}
}
func TestGetTopGpuVram(t *testing.T) {
	m := &machine.Machine{
		CPUs: []cpu.CPU{{
			Architecture:   "amd64",
			ManufacturerId: "GenuineIntel",
			Flags:          []string{"fpu", "vme", "de"},
		}},
		Memory: memory.Memory{TotalRam: 67012501504, TotalSwap: 0},
		Disk: []disk.Disk{{
			Total:     1006451294208,
			Available: 943543738368,
			Path:      "/var/lib/snapd/snaps",
		}},
		PCIDevices: []pci.Device{
			{
				Bus:         "pci",
				Slot:        "0000:00:02.0",
				BusNumber:   0x0,
				DeviceClass: 0x0300,
				VendorId:    0x8086,
				DeviceId:    0x56a0,
				FriendlyNames: pci.FriendlyNames{
					VendorName: "Intel Corporation",
					DeviceName: "UHD Graphics 630",
				},
				AdditionalProperties: map[string]any{
					"vram": uint64(4 * 1024 * 1024 * 1024),
				},
			},
		}}

	arch := "amd64"
	mfg := "GenuineIntel"
	vendorID := utils.HexInt(0x8086)
	deviceID := utils.HexInt(0x56a0)
	vram := strconv.FormatInt(int64(4*1024*1024*1024), 10)

	devices := []engines.Device{
		{
			Type:           "cpu",
			Bus:            "pci",
			Architecture:   &arch,
			ManufacturerId: &mfg,
		},
		{
			Type: "usb",
			Bus:  "usb",
		},
		{
			Type:     "gpu",
			Bus:      "pci",
			VendorId: &vendorID,
			DeviceId: &deviceID,
			VRam:     &vram,
		},
	}
	vramInt, _ := strconv.Atoi(vram)
	topVram, isUnified, err := getTopGpuVram(m, devices)
	if err != nil {
		t.Fatalf("getTopGpuVram returned error: %v", err)
	}
	if topVram != uint64(vramInt) {
		t.Errorf("got top VRAM %d, want %d", topVram, vramInt)
	}
	if isUnified {
		t.Errorf("got isUnified = true, want false")
	}
	m.PCIDevices[0].DeviceId = 0x0000
	topVram, _, err = getTopGpuVram(m, devices)
	if err != ErrNoSuitableGpuDevice {
		t.Fatalf("getTopGpuVram returned error: %v, want ErrNoSuitableGpuDevice", err)
	}
	if topVram != 0 {
		t.Errorf("got top VRAM %d, want %d", topVram, 0)
	}
}

func TestGetTopGpuVramDriverVersion(t *testing.T) {
	constraint := ">=580"
	devices := []engines.Device{{Type: "gpu", DriverVersion: &constraint}}
	m := &machine.Machine{PCIDevices: []pci.Device{
		{Slot: "old", BusNumber: 2, DeviceClass: 0x0300, VendorId: 0x10de, AdditionalProperties: map[string]any{
			"vram": uint64(16_000_000_000), "nvidia-driver-version": "570.0",
		}},
		{Slot: "new", BusNumber: 1, DeviceClass: 0x0300, VendorId: 0x10de, AdditionalProperties: map[string]any{
			"vram": uint64(8_000_000_000), "nvidia-driver-version": "580.95.05",
		}},
	}}
	vram, _, err := getTopGpuVram(m, devices)
	if err != nil || vram != 8_000_000_000 {
		t.Fatalf("got vram %d, error %v; want compatible GPU's vram", vram, err)
	}

	m.PCIDevices[1].AdditionalProperties["nvidia-driver-version"] = "570.0"
	_, _, err = getTopGpuVram(m, devices)
	if !errors.Is(err, ErrNoSuitableGpuDevice) {
		t.Fatalf("got error %v, want ErrNoSuitableGpuDevice", err)
	}
}
