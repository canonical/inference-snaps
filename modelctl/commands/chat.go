package commands

import (
	"errors"
	"fmt"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/spf13/cobra"
)

type chatCommand struct {
	*common.Context
}

func Chat(ctx *common.Context) *cobra.Command {
	var cmd chatCommand
	cmd.Context = ctx

	cobraCmd := &cobra.Command{
		Use:               "chat",
		Short:             "Start the chat CLI",
		Long:              "Chat with the server via its OpenAI API.\nThis CLI supports text-based prompting only.",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE:              cmd.run,
	}

	return cobraCmd
}

func (cmd *chatCommand) run(_ *cobra.Command, _ []string) error {
	if err := cmd.checkPreconditions(); err != nil {
		return err
	}

	chatBaseUrl, err := common.OpenAiBaseUrl(cmd.Context)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNoActiveEngine):
			return common.ErrNoActiveEngine
		default:
			return fmt.Errorf("getting OpenAI base URL: %w", err)
		}
	}

	if cmd.Snap.InstanceName() != "" {
		// TODO: get app name dynamically
		services, err := cmd.Snap.ServiceStatuses()
		if err != nil {
			return fmt.Errorf("getting services: %v", err)
		}
		status, ok := services["server"]
		if !ok {
			return fmt.Errorf("server service not found")
		}
		if status == "inactive" {
			return fmt.Errorf("server not active\n\n%s",
				common.SuggestStartServer())
		}
	}

	chatClient := common.ChatClient(chatBaseUrl, "", cmd.Verbose)

	return chatClient.Start()
}

// checkPreconditions returns an error if no engine or no model is set, so that
// chat can say what is missing without contacting the server.
func (cmd *chatCommand) checkPreconditions() error {
	_, err := common.EngineSettings(cmd.Context)
	switch {
	case errors.Is(err, common.ErrNoActiveEngine):
		return errors.New("no engine is set: pick an engine and retry")
	case errors.Is(err, common.ErrNoActiveModel):
		return errors.New("no model is set: pick a model and retry")
	}
	return nil
}
