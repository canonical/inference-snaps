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
	activeEngine, err := getActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	services, err := getServiceStatuses(ctx)
	if err != nil {
		return nil, err
	}
	entrypoints, err := getEntrypoints(ctx)
	if err != nil {
		return nil, err
	}
	model, notices, modelErr := getModelStatus(ctx, activeEngine)
	if modelErr != nil && modelErr != ErrNoActiveModel {
		return nil, modelErr
	}
	engineNotices, err := findBetterEngines(ctx, activeEngine)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: unable to check for better engines: %v\n", err)
	} else {
		notices = append(notices, engineNotices...)
	}

	return &Status{
		Engine:      activeEngine,
		Services:    services,
		Entrypoints: entrypoints,
		Model:       model,
		Notices:     notices,
	}, modelErr
}

func getActiveEngine(ctx *Context) (string, error) {
	activeEngineName, err := ctx.Cache.GetActiveEngine()
	if err != nil {
		return "", fmt.Errorf("%s: %w", LookingUpActiveEngine, err)
	}
	if activeEngineName == "" {
		return "", ErrNoActiveEngine
	}
	return activeEngineName, nil
}

func getServiceStatuses(ctx *Context) (map[string]string, error) {
	services, err := ctx.Snap.ServiceStatuses()
	if err != nil {
		return nil, fmt.Errorf("getting service statuses: %v", err)
	}
	return services, nil
}

func getEntrypoints(ctx *Context) (Entrypoints, error) {
	entrypoints, err := ServerEntrypoints(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting server entrypoints: %v", err)
	}
	for name, entrypoint := range entrypoints {
		entrypoint.Url, err = ReportedURL(entrypoint.Url)
		if err != nil {
			return nil, fmt.Errorf("formatting server entrypoint %q: %w", name, err)
		}
		entrypoints[name] = entrypoint
	}
	return entrypoints, nil
}

func getModelStatus(ctx *Context, activeEngine string) (*map[string]string, []string, error) {
	modelStatus, err := ModelStatus(ctx)
	if err == ErrNoActiveModel {
		// ErrNoActiveModel is also the normal state for engines that define no
		// model, so only flag disk exhaustion when a model was actually expected.
		engineManifest, manifestErr := engines.LoadManifest(ctx.EnginesDir, activeEngine)
		if manifestErr != nil {
			return nil, nil, fmt.Errorf("loading engine manifest: %w", manifestErr)
		}
		if len(engineManifest.Model.Options) > 0 {
			notice := fmt.Sprintf("Could not pick a model for %s engine that fits system requirements. Run '%s use-engine --auto' for details", activeEngine, ctx.Snap.InstanceName())
			return nil, []string{notice}, err
		}
		return nil, nil, err
	}
	if err != nil {
		return nil, nil, fmt.Errorf("getting model status: %v", err)
	}
	return &modelStatus, nil, nil
}

func findBetterEngines(ctx *Context, activeEngine string) ([]string, error) {
	observable, err := ctx.Snap.HardwareObservable()
	if err != nil {
		return nil, fmt.Errorf("checking hardware observability: %w", err)
	}
	if !observable {
		return nil, nil
	}

	scored, _, warnings, err := ScoreEngines(ctx)
	if ctx.Verbose {
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("scoring engines: %w", err)
	}
	notice, err := betterEngineNotice(activeEngine, scored)
	if err != nil {
		return nil, err
	}
	if notice == "" {
		return nil, nil
	}
	return []string{notice}, nil
}

func betterEngineNotice(activeEngine string, scored []engines.ScoredManifest) (string, error) {
	var active *engines.ScoredManifest
	for i := range scored {
		if scored[i].Name == activeEngine {
			active = &scored[i]
			break
		}
	}
	if active == nil {
		return "", fmt.Errorf("active engine %q not found among scored engines", activeEngine)
	}

	best, err := selector.TopEngine(scored)
	if errors.Is(err, selector.ErrorNoCompatibleEngine) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("selecting best engine: %w", err)
	}
	if best.Score > active.Score {
		return SuggestBetterEngine(best.Name), nil
	}
	return "", nil
}
