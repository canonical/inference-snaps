package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v4"
)

type statusCommand struct {
	*common.Context

	// flags
	format string
}

func Status(ctx *common.Context) *cobra.Command {
	var cmd statusCommand
	cmd.Context = ctx

	cobraCmd := &cobra.Command{
		Use:               "status",
		Short:             "Show the status",
		Long:              "Show the status of the inference snap",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE:              cmd.run,
	}

	// flags
	supportedFormats := []string{"json", "yaml"}
	cobraCmd.Flags().StringVar(
		&cmd.format,
		"format",
		"yaml",
		fmt.Sprintf("output format (%s)", strings.Join(supportedFormats, ", ")),
	)
	cobraCmd.Flags().Bool("wait-for-components", false, "deprecated; has no effect")
	_ = cobraCmd.Flags().MarkDeprecated("wait-for-components", "this flag has no effect")

	return cobraCmd
}

func (cmd *statusCommand) run(_ *cobra.Command, _ []string) error {
	var statusText string
	var err error

	stopProgress := common.StartProgressSpinner("Getting status")
	defer stopProgress()

	switch cmd.format {
	case "json":
		statusText, err = cmd.statusJson()
		if err != nil {
			return fmt.Errorf("getting json status: %v", err)
		}
		statusText += "\n"
	case "yaml":
		statusText, err = cmd.statusYaml()
		if err != nil {
			return fmt.Errorf("getting yaml status: %v", err)
		}
	default:
		return fmt.Errorf("unknown format %q", cmd.format)
	}

	stopProgress()

	fmt.Print(statusText)

	return nil
}

func (cmd *statusCommand) statusYaml() (string, error) {
	statusStr, err := common.SnapStatus(cmd.Context)
	if err != nil && err != common.ErrNoActiveModel {
		return "", fmt.Errorf("getting status: %v", err)
	}
	yamlStr, err := yaml.Marshal(statusStr)
	if err != nil {
		return "", fmt.Errorf("marshalling yaml: %v", err)
	}
	return string(yamlStr), nil
}

func (cmd *statusCommand) statusJson() (string, error) {
	statusStr, err := common.SnapStatus(cmd.Context)
	if err != nil && err != common.ErrNoActiveModel {
		return "", fmt.Errorf("getting status: %v", err)
	}
	jsonStr, err := json.MarshalIndent(statusStr, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshalling json: %v", err)
	}
	return string(jsonStr), nil
}
