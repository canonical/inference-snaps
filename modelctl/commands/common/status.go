package common

import (
	"errors"
	"fmt"
	"os"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/selector"
)

type Status struct {
	Engine      string             `json:"engine" yaml:"engine"`
	Services    map[string]string  `json:"services" yaml:"services"`
	Entrypoints Entrypoints        `json:"entrypoints,omitempty" yaml:"entrypoints,omitempty"`
	Model       *map[string]string `json:"model" yaml:"model"`
	Notices     []string           `json:"notices,omitempty" yaml:"notices,omitempty"`
}

func SnapStatus(ctx *Context) (*Status, error) {
	var statusStr Status

	if err := fillActiveEngine(ctx, &statusStr); err != nil {
		return nil, err
	}
	if err := fillServiceStatuses(ctx, &statusStr); err != nil {
		return nil, err
	}
	if err := fillEntrypoints(ctx, &statusStr); err != nil {
		return nil, err
	}
	modelErr := fillModel(ctx, &statusStr)
	if modelErr != nil && modelErr != ErrNoActiveModel {
		return nil, modelErr
	}
	if err := findBetterEngines(ctx, &statusStr); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: unable to check for better engines: %v\n", err)
	}

	return &statusStr, modelErr
}

func fillActiveEngine(ctx *Context, status *Status) error {
	activeEngineName, err := ctx.Cache.GetActiveEngine()
	if err != nil {
		return fmt.Errorf("%s: %w", LookingUpActiveEngine, err)
	}
	if activeEngineName == "" {
		return ErrNoActiveEngine
	}
	status.Engine = activeEngineName
	return nil
}

func fillServiceStatuses(ctx *Context, status *Status) error {
	services, err := ctx.Snap.ServiceStatuses()
	if err != nil {
		return fmt.Errorf("getting service statuses: %v", err)
	}
	status.Services = services
	return nil
}

func fillEntrypoints(ctx *Context, status *Status) error {
	entrypoints, err := ServerEntrypoints(ctx)
	if err != nil {
		return fmt.Errorf("getting server entrypoints: %v", err)
	}
	for name, entrypoint := range entrypoints {
		entrypoint.Url, err = ReportedURL(entrypoint.Url)
		if err != nil {
			return fmt.Errorf("formatting server entrypoint %q: %w", name, err)
		}
		entrypoints[name] = entrypoint
	}
	status.Entrypoints = entrypoints
	return nil
}

func fillModel(ctx *Context, status *Status) error {
	modelStatus, err := ModelStatus(ctx)
	if err == ErrNoActiveModel {
		// ErrNoActiveModel is also the normal state for engines that define no
		// model, so only flag disk exhaustion when a model was actually expected.
		engineManifest, manifestErr := engines.LoadManifest(ctx.EnginesDir, status.Engine)
		if manifestErr != nil {
			return fmt.Errorf("loading engine manifest: %w", manifestErr)
		}
		if len(engineManifest.Model.Options) > 0 {
			status.Notices = append(status.Notices, SuggestNoActiveModel(status.Engine))
		}
		return err
	}
	if err != nil {
		return fmt.Errorf("getting model status: %v", err)
	}
	status.Model = &modelStatus
	return nil
}

func findBetterEngines(ctx *Context, status *Status) error {
	observable, err := ctx.Snap.HardwareObservable()
	if err != nil {
		return fmt.Errorf("checking hardware observability: %w", err)
	}
	if !observable {
		return nil
	}

	scored, _, warnings, err := ScoreEngines(ctx)
	if ctx.Verbose {
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
		}
	}
	if err != nil {
		return fmt.Errorf("scoring engines: %w", err)
	}
	if err := addBetterEngineNotice(status, scored); err != nil {
		return err
	}
	return nil
}

func addBetterEngineNotice(status *Status, scored []engines.ScoredManifest) error {
	var active *engines.ScoredManifest
	for i := range scored {
		if scored[i].Name == status.Engine {
			active = &scored[i]
			break
		}
	}
	if active == nil {
		return fmt.Errorf("active engine %q not found among scored engines", status.Engine)
	}

	best, err := selector.TopEngine(scored)
	if errors.Is(err, selector.ErrorNoCompatibleEngine) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("selecting best engine: %w", err)
	}
	if best.Score > active.Score {
		status.Notices = append(status.Notices, SuggestBetterEngine(best.Name))
	}
	return nil
}
