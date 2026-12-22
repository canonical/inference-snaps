package commands

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/runtimes"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
	"github.com/spf13/cobra"
)

type setCommand struct {
	*common.Context

	// flags
	packageConfig bool
	engineConfig  bool
	assumeYes     bool
	noRestart     bool
}

func Set(ctx *common.Context) *cobra.Command {
	var cmd setCommand
	cmd.Context = ctx

	cobraCmd := &cobra.Command{
		Use:               "set <key=value>...",
		Short:             "Set configurations",
		Long:              "Set a configuration",
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE:              cmd.run,
	}

	// flags
	cobraCmd.Flags().BoolVar(&cmd.packageConfig, "package", false, "set package configurations")
	if err := cobraCmd.Flags().MarkHidden("package"); err != nil {
		panic(err)
	}
	cobraCmd.Flags().BoolVar(&cmd.engineConfig, "engine", false, "set engine configuration")
	if err := cobraCmd.Flags().MarkHidden("engine"); err != nil {
		panic(err)
	}
	cobraCmd.Flags().BoolVar(&cmd.assumeYes, "assume-yes", false, "assume yes for all prompts")
	cobraCmd.Flags().BoolVar(&cmd.noRestart, "no-restart", false, "do not restart the snap after setting the configuration")

	return cobraCmd
}

func (cmd *setCommand) run(_ *cobra.Command, args []string) error {
	if !utils.IsRootUser() {
		return common.ErrPermissionDenied
	}

	return cmd.set(args)
}

func (cmd *setCommand) set(keyValuePairs []string) error {
	keyValues, err := cmd.parseKeyValues(keyValuePairs)
	if err != nil {
		return err
	}

	if err := validateEnvKeys(keyValues); err != nil {
		return err
	}

	if err := validateHttpPorts(keyValues); err != nil {
		return err
	}

	switch {
	case cmd.packageConfig:
		return cmd.setPackageConfigs(keyValues)
	case cmd.engineConfig:
		return cmd.setEngineConfigs(keyValues)
	default:
		return cmd.setUserConfigs(keyValues)
	}
}

func (cmd *setCommand) setPackageConfigs(keyValues map[string]string) error {
	for k, v := range keyValues {
		if err := cmd.Config.Set(k, v, storage.PackageConfig); err != nil {
			return fmt.Errorf("setting %q to %q: %v", k, v, err)
		}
	}
	return nil
}

func (cmd *setCommand) setEngineConfigs(keyValues map[string]string) error {
	for k, v := range keyValues {
		if err := cmd.Config.Set(k, v, storage.EngineConfig); err != nil {
			return fmt.Errorf("setting %q to %q: %v", k, v, err)
		}
	}
	return nil
}

func (cmd *setCommand) setUserConfigs(keyValues map[string]string) error {

	currentValues := map[string]string{}
	currentKnown := map[string]bool{}

	// Validate key values
	for key := range keyValues {
		currentValue, found, err := cmd.getCurrentValue(key)
		if err != nil {
			return err
		}

		currentValues[key] = currentValue
		currentKnown[key] = found
	}

	// Apply configurations
	anyChange := false
	for k, v := range keyValues {
		if err := cmd.Config.Set(k, v, storage.UserConfig); err != nil {
			return fmt.Errorf("setting %q to %q: %v", k, v, err)
		}

		// User keys are known, except for env keys
		if !currentKnown[k] || currentValues[k] != v {
			anyChange = true
		}
	}

	// Restart if configurations were changed
	if anyChange {
		if !cmd.noRestart {
			return common.PromptRestartToApplyChanges(cmd.Context, cmd.assumeYes)
		}
	}

	return nil
}

// envKeyNameRegex matches the allowed format for the name portion of an env key
// (the part after the env prefix). The name must start with a lowercase letter,
// can contain lowercase letters and digits, and may use single hyphens between
// alphanumeric groups. Leading and consecutive hyphens are not allowed.
var envKeyNameRegex = regexp.MustCompile(`^[a-z](?:-?[a-z0-9])*$`)

// validateEnvKeys rejects env keys whose name (the part after the env prefix)
// does not conform to the allowed format. Env keys are normalized when exported
// as environment variables: lowercase letters are uppercased and hyphens are
// replaced with underscores.
func validateEnvKeys(keyValues map[string]string) error {
	for key := range keyValues {
		name, ok := strings.CutPrefix(key, storage.EnvKeyPrefix)
		if !ok {
			continue
		}
		if name == "" {
			return fmt.Errorf("invalid key %q: environment variable name must not be empty", key)
		}
		if !envKeyNameRegex.MatchString(name) {
			return fmt.Errorf("invalid key %q: key must start with a lowercase letter and contain only lowercase letters, digits, and single hyphens", name)
		}
	}
	return nil
}

// validateHttpPorts rejects HTTP port values that are not whole numbers from 1
// to 65535. The port key can have a namespace prefix, e.g. webui.http.port.
func validateHttpPorts(keyValues map[string]string) error {
	for key, value := range keyValues {
		if key != runtimes.HttpPortConfKey && !strings.HasSuffix(key, "."+runtimes.HttpPortConfKey) {
			continue
		}
		// A bit size of 16 limits the value to 65535
		port, err := strconv.ParseUint(value, 10, 16)
		if err != nil || port == 0 {
			return fmt.Errorf("invalid value %q for %q: port must be a whole number from 1 to 65535", value, key)
		}
	}
	return nil
}

func (cmd *setCommand) parseKeyValues(keyValues []string) (map[string]string, error) {
	kvMap := map[string]string{}
	seenKeys := map[string]bool{}

	for _, keyValue := range keyValues {
		key, value, err := cmd.parseKeyValue(keyValue)
		if err != nil {
			return nil, err
		}
		kvMap[key] = value

		if seenKeys[key] {
			return nil, fmt.Errorf("duplicate key: %q", key)
		}
		seenKeys[key] = true
	}
	return kvMap, nil
}

func (cmd *setCommand) parseKeyValue(keyValue string) (key, value string, err error) {
	if keyValue == "" {
		return "", "", fmt.Errorf("expected key=value, got %q", keyValue)
	}

	if keyValue[0] == '=' {
		return "", "", fmt.Errorf("key must not start with an equal sign")
	}

	// The value itself can contain an equal sign, so we split only on the first occurrence
	parts := strings.SplitN(keyValue, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected key=value, got %q", keyValue)
	}
	return parts[0], parts[1], nil
}

func (cmd *setCommand) getCurrentValue(key string) (string, bool, error) {
	currValMap, err := cmd.Config.Get(key)
	if err != nil {
		return "", false, fmt.Errorf("checking existing keys: %s", err)
	}
	currVal, found := currValMap[key]
	if !found && !strings.HasPrefix(key, storage.EnvKeyPrefix) {
		return "", false, fmt.Errorf("key %q is not found\n\n%s", key, common.SuggestKeyNotFound(key))
	}

	if !found {
		return "", false, nil
	}

	return fmt.Sprint(currVal), true, nil
}

func (cmd *setCommand) restartToApply() error {
	if !cmd.noRestart {
		return common.PromptRestartToApplyChanges(cmd.Context, cmd.assumeYes)
	}
	return nil
}
