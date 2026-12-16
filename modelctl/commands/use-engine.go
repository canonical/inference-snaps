package commands

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/models"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/runtimes"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/selector"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/host"
	"github.com/spf13/cobra"
)

type useEngineCommand struct {
	*common.Context

	// flags
	auto                bool
	fix                 bool
	fallback            string
	assumeYes           bool
	noRestart           bool
	noInstallComponents bool
	considerComponents  bool
}

func UseEngine(ctx *common.Context) *cobra.Command {
	var cmd useEngineCommand
	cmd.Context = ctx

	cobraCmd := &cobra.Command{
		Use:   "use-engine [<engine>]",
		Short: "Select an engine",
		// Args
		// modelctl use-engine <engine> requires 1 argument
		// modelctl use-engine --auto does not support any arguments
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmd.validateArgs,
		RunE:              cmd.run,
	}

	// flags
	cobraCmd.Flags().BoolVar(&cmd.auto, "auto", false, "automatically select a compatible engine")
	cobraCmd.Flags().BoolVar(&cmd.fix, "fix", false, "fix issues with the currently active engine")
	cobraCmd.Flags().StringVar(&cmd.fallback, "fallback", "", "fallback engine to use when hardware information or previously used engine are unavailable (requires --auto or --fix)")
	cobraCmd.Flags().BoolVar(&cmd.assumeYes, "assume-yes", false, "assume yes for all prompts")
	cobraCmd.Flags().BoolVar(&cmd.noRestart, "no-restart", false, "do not restart the snap after changing engine")
	cobraCmd.Flags().BoolVar(&cmd.noInstallComponents, "no-install-components", false, "do not install missing components")
	cobraCmd.Flags().BoolVar(&cmd.considerComponents, "components", false, "consider pre-installed components (requires --auto)")

	return cobraCmd
}

func (cmd *useEngineCommand) validateArgs(_ *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	manifests, err := engines.LoadManifests(cmd.EnginesDir)
	if err != nil {
		fmt.Printf("Error loading engines: %v\n", err)
		return nil, cobra.ShellCompDirectiveError
	}

	var engineNames []cobra.Completion
	for i := range manifests {
		engineNames = append(engineNames, manifests[i].Name)
	}

	return engineNames, cobra.ShellCompDirectiveNoSpace
}

func (cmd *useEngineCommand) run(_ *cobra.Command, args []string) error {
	if !utils.IsRootUser() {
		return common.ErrPermissionDenied
	}

	if cmd.fallback != "" && !cmd.auto && !cmd.fix {
		return fmt.Errorf("--fallback must be used together with --auto or --fix")
	}

	if cmd.considerComponents && !cmd.auto {
		return fmt.Errorf("--components must be used together with --auto")
	}

	if cmd.auto {
		if len(args) != 0 {
			return fmt.Errorf("cannot specify both engine name and --auto flag")
		}
		return cmd.autoSelectEngine()
	} else if cmd.fix {
		if len(args) != 0 {
			return fmt.Errorf("cannot specify both engine name and --fix flag")
		}

		if err := cmd.migrateConfig(); err != nil {
			return err
		}

		err := cmd.fixActiveEngine()
		if errors.Is(err, common.ErrNoActiveEngine) { // If no engine is active, there's nothing to fix
			return nil
		}
		return err
	} else {
		if len(args) == 1 {
			observable, err := cmd.Snap.HardwareObservable()
			if err != nil {
				return fmt.Errorf("checking hardware observability: %v", err)
			}
			if !observable {
				return cmd.switchEngine(args[0])
			}
			machine, _, err := machine.Get(host.Real(), true, true)
			if err != nil {
				return fmt.Errorf("getting machine info: %v", err)
			}
			return cmd.switchEngineWithMachine(args[0], machine)
		} else {
			return fmt.Errorf("engine name not specified")
		}
	}
}

func (cmd *useEngineCommand) autoSelectEngine() error {
	observable, err := cmd.Snap.HardwareObservable()
	if err != nil {
		return fmt.Errorf("checking hardware observability: %v", err)
	}

	if !observable && cmd.fallback != "" {
		fmt.Printf("Hardware information is unavailable; falling back to engine %q.\n", cmd.fallback)
		return cmd.switchEngine(cmd.fallback)
	}

	scoredEngines, machine, err := common.ScoreEnginesWithSpinner(cmd.Context)
	if err != nil {
		return fmt.Errorf("scoring engines: %v", err)
	}

	return cmd.autoSelectScoredEngine(scoredEngines, machine)
}

func (cmd *useEngineCommand) autoSelectScoredEngine(scoredEngines []engines.ScoredManifest, machine *machine.Machine) error {
	selectedEngine, err := selector.TopEngine(scoredEngines)
	if err != nil {
		return err
	}
	selectedEngineName := ""
	if selectedEngine != nil {
		selectedEngineName = selectedEngine.Name
	}

	fmt.Println("Evaluating engines for optimal hardware compatibility:")
	for _, engine := range scoredEngines {
		if engine.Score == 0 {
			fmt.Printf("✘ %s\n", engine.Name)

			// Only print incompatibility reasons if verbose flag is set
			if cmd.Verbose {
				reasons := cmd.engineVerboseIncompatibilityReasons(engine.CompatibilityReport)
				for _, reason := range reasons {
					fmt.Printf("  - %s\n", reason)
				}
			}
		} else if engine.IsExperimental() {
			if cmd.Verbose {
				fmt.Printf("✔ %s: score=%d, experimental\n", engine.Name, engine.Score)
			} else {
				fmt.Printf("✔ %s: experimental\n", engine.Name)
			}
		} else {
			if cmd.Verbose {
				fmt.Printf("✔ %s: score=%d", engine.Name, engine.Score)
				if engine.Name == selectedEngineName {
					fmt.Print(", best match")
				}
			} else {
				fmt.Printf("✔ %s", engine.Name)
				if engine.Name == selectedEngineName {
					fmt.Print(": best match")
				}
			}
			fmt.Println()
		}
	}

	if cmd.considerComponents {
		ok, err := selectEngineForSeededComponents(cmd, scoredEngines, machine)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		// otherwise continue with standard auto selection
	}
	if err := cmd.switchEngineWithMachine(selectedEngine.Name, machine); err != nil {
		return err
	}

	return nil
}

func (cmd *useEngineCommand) switchEngine(engineName string) error {
	return cmd.switchEngineWithMachine(engineName, nil)
}

// switchEngineWithMachine changes the engine and model used by the snap
// By default, the previous model will be used if it is compatible.
// If it is not compatible, another model will be selected based on the engine's default and available disk space.
func (cmd *useEngineCommand) switchEngineWithMachine(engineName string, machine *machine.Machine) error {
	newEngineManifest, err := engines.LoadManifest(cmd.EnginesDir, engineName)
	if err != nil {
		if errors.Is(err, engines.ErrManifestNotFound) {
			if cmd.Verbose {
				fmt.Println(err)
			}
			return fmt.Errorf("%q not found", engineName)
		}
		return fmt.Errorf("loading engine manifest: %v", err)
	}

	activeModelID, err := cmd.Cache.GetActiveModel()
	if err != nil {
		return fmt.Errorf("getting active model: %v", err)
	}

	newModelID := ""
	if slices.Contains(newEngineManifest.Model.Options, activeModelID) {
		newModelID = activeModelID
	} else {
		newModelID = newEngineManifest.Model.Default
	}

	// Active model is not changed when autoselecting a new engine. SelectModel will respect the preferred model if possible.
	if len(newEngineManifest.Model.Options) > 0 && machine != nil {
		var scoredModels []models.ScoredManifest
		newModelID, scoredModels, err = common.SelectModel(cmd.Context, *newEngineManifest, newModelID, machine)
		if err != nil && err != common.ErrInsufficientDiskSpaceForModel && err != common.ErrInsufficientMemoryForModel && err != common.ErrNoSuitableGpuDevice {
			return fmt.Errorf("selecting model: %v", err)
		}

		if cmd.auto {
			fmt.Println()
		}
		cmd.printScoredModels(scoredModels, newModelID)
	}

	return cmd.switchEngineAndModel(engineName, newModelID)
}

// switchEngineAndModel changes the engine and model used by the snap
// An error is returned if the model is not supported by the engine
func (cmd *useEngineCommand) switchEngineAndModel(newEngineName string, newModelID string) error {

	activeEngineName, err := cmd.Cache.GetActiveEngine()
	if err != nil {
		return fmt.Errorf("%s: %w", common.LookingUpActiveEngine, err)
	}

	activeModelID, err := cmd.Cache.GetActiveModel()
	if err != nil {
		return fmt.Errorf("getting active model: %v", err)
	}

	newEngineManifest, err := engines.LoadManifest(cmd.EnginesDir, newEngineName)
	if err != nil {
		if errors.Is(err, engines.ErrManifestNotFound) {
			if cmd.Verbose {
				fmt.Println(err)
			}
			return fmt.Errorf("%q not found", newEngineName)
		}
		return fmt.Errorf("loading engine manifest: %v", err)
	}

	var newModelManifest *models.Manifest

	// It is optional for engines to define a model
	// The options slice can therefore be empty, and the default model ID can be an empty string
	if newModelID != "" {
		if !slices.Contains(newEngineManifest.Model.Options, newModelID) {
			return fmt.Errorf("model %q is not supported by engine %q", newModelID, newEngineName)
		}

		newModelManifest, err = models.LoadManifest(cmd.ModelsDir, newModelID)
		if err != nil {
			return fmt.Errorf("loading model manifest: %v", err)
		}
	}

	// Check for missing components. A caller that installs them itself (an
	// install hook, or a service that must not block on snapd) passes
	// --no-install-components and still gets the engine and model selected.
	if !cmd.noInstallComponents {
		cancelledByUser, err := common.InstallMissingComponents(cmd.Context, cmd.assumeYes, newEngineManifest, newModelManifest)
		if err != nil {
			return fmt.Errorf("installing missing components: %v", err)
		}
		if cancelledByUser {
			return nil
		}
	}

	if activeEngineName == newEngineName && activeModelID == newModelID {
		// Neither engine nor model changed. Nothing left to do.
		if newModelID == "" && len(newEngineManifest.Model.Options) > 0 {
			fmt.Println()
			return cmd.noCompatibleModel(*newEngineManifest)
		}
		return nil
	}

	// Unset active engine's configurations
	if activeEngineName != "" {
		err = common.UnsetEngineConfig(activeEngineName, true, cmd.Context)
		if err != nil {
			return fmt.Errorf("un-setting engine configurations: %v", err)
		}
	}

	if err = cmd.Cache.SetActiveEngine(newEngineManifest.Name); err != nil {
		return fmt.Errorf("setting active engine: %v", err)
	}

	if err = common.SetEngineConfig(newEngineManifest, cmd.Context); err != nil {
		return fmt.Errorf("setting new engine configurations: %v", err)
	}

	err = cmd.Cache.SetActiveModel(newModelID)
	if err != nil {
		return fmt.Errorf("setting active model: %v", err)
	}

	fmt.Println()
	fmt.Printf("Engine changed to %q.\n", newEngineName)
	if newModelID != "" && activeModelID != newModelID {
		fmt.Printf("Model changed to %q.\n", newModelID)
	}

	// The engine requires a model but none could be selected
	if newModelID == "" && len(newEngineManifest.Model.Options) > 0 {
		return cmd.noCompatibleModel(*newEngineManifest)
	}

	// Ask if the user wants to restart
	if !cmd.noRestart {
		if !cmd.assumeYes {
			fmt.Println()
		}
		return common.PromptRestartToApplyChanges(cmd.Context, cmd.assumeYes)
	}

	return nil
}

// noCompatibleModel reports that no model fits the system requirements.
// When auto selecting it only prints a Hint so that it doesn't fail at install time (called by the hooks).
func (cmd *useEngineCommand) noCompatibleModel(engineManifest engines.Manifest) error {
	if !cmd.auto {
		return common.ErrNoCompatibleModelForEngine(engineManifest.Name)
	}

	smallestModelSize := ^uint64(0)
	smallestModelName := ""
	for _, modelName := range engineManifest.Model.Options {
		modelManifest, err := models.LoadManifest(cmd.ModelsDir, modelName)
		if err != nil {
			return fmt.Errorf("loading model manifest: %v", err)
		}
		modelSize, err := utils.StringToBytes(modelManifest.DiskSize)
		if err != nil {
			return fmt.Errorf("parsing model disk size: %v", err)
		}
		if modelSize < smallestModelSize {
			smallestModelSize = modelSize
			smallestModelName = modelManifest.Name
		}
	}
	fmt.Fprintln(os.Stderr, "No model selected.")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, common.SuggestSmallestModel(smallestModelName))
	return nil
}

func (cmd *useEngineCommand) fixActiveEngine() error {
	activeEngineName, err := cmd.Cache.GetActiveEngine()
	if err != nil {
		return fmt.Errorf("%s: %w", common.LookingUpActiveEngine, err)
	}
	if activeEngineName == "" {
		return common.ErrNoActiveEngine
	}

	observable, err := cmd.Snap.HardwareObservable()
	if err != nil {
		return fmt.Errorf("checking hardware observability: %w", err)
	}

	var scoredEngines []engines.ScoredManifest
	var machineInfo *machine.Machine
	if observable {
		scoredEngines, machineInfo, err = common.ScoreEnginesWithSpinner(cmd.Context)
		if err != nil {
			return fmt.Errorf("scoring engines: %w", err)
		}
	}
	return cmd.fixActiveEngineWithScores(activeEngineName, observable, scoredEngines, machineInfo)
}

func (cmd *useEngineCommand) fixActiveEngineWithScores(activeEngineName string, observable bool, scoredEngines []engines.ScoredManifest, machineInfo *machine.Machine) error {
	engineManifest, err := engines.LoadManifest(cmd.EnginesDir, activeEngineName)
	if err != nil && !errors.Is(err, engines.ErrManifestNotFound) {
		return fmt.Errorf("loading active engine manifest: %v", err)
	}

	compatible := func(name string) bool {
		return slices.ContainsFunc(scoredEngines, func(engine engines.ScoredManifest) bool {
			return engine.Name == name && engine.CompatibilityReport.EngineCompatible()
		})
	}
	if engineManifest == nil || (observable && !compatible(activeEngineName)) {
		if cmd.fallback == "" {
			return fmt.Errorf("active engine %q is unavailable or incompatible and no fallback engine was specified", activeEngineName)
		}
		if observable && !compatible(cmd.fallback) {
			return fmt.Errorf("fallback engine %q is unavailable or incompatible", cmd.fallback)
		}
		fmt.Printf("Active engine %q is unavailable or incompatible; falling back to %q.\n", activeEngineName, cmd.fallback)
		return cmd.switchEngineWithMachine(cmd.fallback, machineInfo)
	}

	// Check if the model is supported, otherwise switch to the default
	activeModelId, err := cmd.Cache.GetActiveModel()
	if err != nil {
		return fmt.Errorf("%s: %w", common.LookingUpActiveModel, err)
	}
	if !slices.Contains(engineManifest.Model.Options, activeModelId) {
		activeModelId = engineManifest.Model.Default
	}
	err = cmd.Cache.SetActiveModel(activeModelId)
	if err != nil {
		return fmt.Errorf("setting active model: %v", err)
	}

	var modelManifest *models.Manifest
	if activeModelId != "" {
		modelManifest, err = models.LoadManifest(cmd.ModelsDir, activeModelId)
		if err != nil {
			return fmt.Errorf("loading active model manifest: %v", err)
		}
	}

	// Make sure all components are correctly installed and engine is configured
	if !cmd.noInstallComponents {
		if _, err = common.InstallMissingComponents(cmd.Context, cmd.assumeYes, engineManifest, modelManifest); err != nil {
			return fmt.Errorf("installing missing components: %v", err)
		}
	}

	if err = common.UnsetEngineConfig(activeEngineName, false, cmd.Context); err != nil {
		return fmt.Errorf("un-setting engine configurations: %v", err)
	}
	if err = common.SetEngineConfig(engineManifest, cmd.Context); err != nil {
		return fmt.Errorf("setting engine configurations: %v", err)
	}

	return nil
}

func (cmd *useEngineCommand) printScoredModels(scoredModels []models.ScoredManifest, newModelID string) {
	if len(scoredModels) == 0 {
		return
	}
	var compatibleModels []string
	fmt.Println("Selecting a compatible model:")
	for _, model := range scoredModels {
		if model.CompatibilityReport.Compatible() {
			compatibleModels = append(compatibleModels, model.Name)
			fmt.Printf("✔ %s", model.Name)
			if model.Name == newModelID {
				fmt.Printf(": best match")
			}
			fmt.Println()
		} else {
			fmt.Printf("✘ %s:\n", model.Name)
			reasons := cmd.modelVerboseIncompatibilityReasons(model.CompatibilityReport)
			for _, reason := range reasons {
				fmt.Printf("  - %s\n", reason)
			}
		}
	}
}
func (cmd *useEngineCommand) modelVerboseIncompatibilityReasons(report models.CompatibilityReport) []string {
	var reasons []string
	if report.RequiredMemory > report.TotalMemory {
		reasons = append(reasons, fmt.Sprintf("requires %s memory, has %s", utils.FmtBytesShort(report.RequiredMemory), utils.FmtBytesShort(report.TotalMemory)))
	}
	if report.RequiredVram > report.TotalVram {
		reasons = append(reasons, fmt.Sprintf("requires %s VRAM, has %s", utils.FmtBytesShort(report.RequiredVram), utils.FmtBytesShort(report.TotalVram)))
	}
	if !report.CompatibleDisk {
		reasons = append(reasons, fmt.Sprintf("requires %s disk space, has %s", utils.FmtBytesShort(report.RequiredDiskSpace), utils.FmtBytesShort(report.AvailableDiskSpace)))
	}
	return reasons
}

func (cmd *useEngineCommand) engineVerboseIncompatibilityReasons(report engines.CompatibilityReport) []string {
	var reasons []string
	if !report.CompatibleMemory {
		reasons = append(reasons, fmt.Sprintf("requires %s memory, has %s (RAM + swap)", utils.FmtBytesShort(report.RequiredMemory), utils.FmtBytesShort(report.TotalRAM+report.TotalSwap)))
	}
	if !report.CompatibleDisk {
		reasons = append(reasons, fmt.Sprintf("requires %s disk space, has %s", utils.FmtBytesShort(report.RequiredDiskSpace), utils.FmtBytesShort(report.AvailableDiskSpace)))
	}
	if !report.CompatibleDevices {
		reasons = append(reasons, "required device not found")
	}
	return reasons
}

func (cmd *useEngineCommand) migrateConfig() error {
	if err := cmd.Config.Migrate(); err != nil {
		return fmt.Errorf("migrating config: %v", err)
	}
	return nil
}

// engineNames extracts the Name field from a slice of engine manifests using the provided accessor.
func engineNames[T any](items []T, getName func(T) string) []string {
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = getName(item)
	}
	return names
}

// selectEngineForSeededComponents looks at components that are currently installed,
// tries to match these to an engine and model that are compatible, and switches to it.
func selectEngineForSeededComponents(cmd *useEngineCommand, scoredEngines []engines.ScoredManifest, machine *machine.Machine) (bool, error) {
	fmt.Println("Checking preinstalled components to influence engine and model selection")

	allEngines, err := engines.LoadManifests(cmd.EnginesDir)
	if err != nil {
		return false, err
	}
	allRuntimes, err := runtimes.LoadManifests(cmd.RuntimesDir)
	if err != nil {
		return false, err
	}
	allModels, err := models.LoadManifests(cmd.ModelsDir)
	if err != nil {
		return false, err
	}

	installedComponents, err := common.InstalledComponents()
	if err != nil {
		return false, err
	}

	fmt.Printf("Installed components: %v\n", installedComponents)

	var seededRuntimes []string
	var seededModels []string

	// A runtime or model is considered seeded if any of its components are currently installed

	for _, runtime := range allRuntimes {
		for _, component := range runtime.Components {
			if slices.Contains(installedComponents, component) {
				seededRuntimes = append(seededRuntimes, runtime.Name)
				break
			}
		}
	}
	fmt.Printf("Seeded runtimes: %v\n", seededRuntimes)

	for _, model := range allModels {
		for _, component := range model.Components {
			if slices.Contains(installedComponents, component) {
				seededModels = append(seededModels, model.Name)
				break
			}
		}
	}
	fmt.Printf("Seeded models: %v\n", seededModels)

	// Check which engines have a seeded runtime and/or a seeded model
	var fullySeededEngines []engines.Manifest
	var partiallySeededEngines []engines.Manifest
	for _, engine := range allEngines {
		hasSeededRuntime := slices.Contains(seededRuntimes, engine.Runtime)
		hasSeededModel := false
		for _, option := range engine.Model.Options {
			if slices.Contains(seededModels, option) {
				hasSeededModel = true
				break
			}
		}
		if hasSeededRuntime && hasSeededModel {
			fullySeededEngines = append(fullySeededEngines, engine)
		} else if hasSeededRuntime || hasSeededModel {
			partiallySeededEngines = append(partiallySeededEngines, engine)
		}
	}

	fmt.Printf("Partially seeded engines: %v\n",
		engineNames(partiallySeededEngines,
			func(e engines.Manifest) string {
				return e.Name
			},
		),
	)

	fmt.Printf("Fully seeded engines: %v\n",
		engineNames(fullySeededEngines,
			func(e engines.Manifest) string {
				return e.Name
			},
		),
	)

	// filterCompatible returns the subset of engines that are compatible
	filterCompatible := func(candidates []engines.Manifest) []engines.ScoredManifest {
		var compatible []engines.ScoredManifest
		for _, candidate := range candidates {
			for _, scoredEngine := range scoredEngines {
				if scoredEngine.Name == candidate.Name && scoredEngine.Score > 0 {
					compatible = append(compatible, scoredEngine)
					break
				}
			}
		}
		return compatible
	}

	// Prefer engines with both a seeded runtime and a seeded model
	compatibleSeededEngines := filterCompatible(fullySeededEngines)
	if len(compatibleSeededEngines) == 0 {
		compatibleSeededEngines = filterCompatible(partiallySeededEngines)
	}
	fmt.Printf("Compatible seeded engines: %v\n", engineNames(compatibleSeededEngines, func(e engines.ScoredManifest) string { return e.Name }))

	// Seeded components do not target any compatible engine
	if len(compatibleSeededEngines) == 0 {
		fmt.Printf("No compatible seeded engines found; falling back to standard auto selection.\n")
		return false, nil
	}

	// If multiple seeded engines, find the top one
	topEngine, err := selector.TopEngine(compatibleSeededEngines)
	if err != nil {
		return false, fmt.Errorf("finding top engine: %v", err)
	}
	fmt.Printf("Using seeded engine: %v\n", topEngine.Name)

	// If multiple models were seeded, prefer the engine's default
	seededModelForEngine := ""
	for _, option := range topEngine.Model.Options {
		if slices.Contains(seededModels, option) {
			seededModelForEngine = option
			if option == topEngine.Model.Default {
				break
			}
		}
	}

	if seededModelForEngine == "" {
		err = cmd.switchEngineWithMachine(topEngine.Name, machine)
		if err != nil {
			return false, fmt.Errorf("switching engine: %v", err)
		}
	} else {
		fmt.Printf("Using seeded model: %v\n", seededModelForEngine)
		err = cmd.switchEngineAndModel(topEngine.Name, seededModelForEngine)
		if err != nil {
			return false, fmt.Errorf("switching engine and model: %v", err)
		}
	}

	return true, nil
}
