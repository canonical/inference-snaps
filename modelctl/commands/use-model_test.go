package commands

import (
	"errors"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/snap"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
)

// newUseModelCmd builds a useModelCommand backed by mock storage and a fresh
// cache, wired to the shared test_data directories.
func newUseModelCmd() *useModelCommand {
	return &useModelCommand{
		assumeYes: true,
		noRestart: true,
		Context: &common.Context{
			EnginesDir:  "../test_data/engines",
			RuntimesDir: "../test_data/runtimes",
			ModelsDir:   "../test_data/models",
			Cache:       storage.NewMockCache(),
			Config:      storage.NewMockConfig(),
			Snap:        snap.Mock(),
		},
	}
}

// --no-install-components selects the model without touching snapd: an install
// hook must not queue components into the seed change.
func TestSwitchModel_noInstallComponentsSkipsInstall(t *testing.T) {
	t.Setenv("SNAP_COMPONENTS", t.TempDir()) // no component installed

	cmd := newUseModelCmd()
	if err := cmd.Cache.SetActiveEngine("cpu"); err != nil {
		t.Fatalf("setting active engine: %v", err)
	}
	installCalls := 0
	cmd.Snap = snap.MockWithInstall(func(string) error {
		installCalls++
		return errors.New("snapd unavailable")
	})
	cmd.noInstallComponents = true

	if err := cmd.switchModel("30b-a3b-q4-k-m-gguf"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if installCalls != 0 {
		t.Errorf("InstallComponent called %d times, want 0", installCalls)
	}
	activeModel, err := cmd.Cache.GetActiveModel()
	if err != nil {
		t.Fatalf("getting active model: %v", err)
	}
	if activeModel != "30b-a3b-q4-k-m-gguf" {
		t.Errorf("active model = %q, want %q", activeModel, "30b-a3b-q4-k-m-gguf")
	}
}

// Without --no-install-components the same switch installs the missing
// components first, and a snapd failure stops it.
func TestSwitchModel_installsComponentsByDefault(t *testing.T) {
	t.Setenv("SNAP_COMPONENTS", t.TempDir()) // no component installed

	cmd := newUseModelCmd()
	if err := cmd.Cache.SetActiveEngine("cpu"); err != nil {
		t.Fatalf("setting active engine: %v", err)
	}
	installCalls := 0
	cmd.Snap = snap.MockWithInstall(func(string) error {
		installCalls++
		return errors.New("snapd unavailable")
	})

	if err := cmd.switchModel("30b-a3b-q4-k-m-gguf"); err == nil {
		t.Fatal("expected an error when the component install fails")
	}
	if installCalls == 0 {
		t.Error("InstallComponent was not called")
	}
}
