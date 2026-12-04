package commands

import (
	"bytes"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
)

func TestChatNoActiveEngine(t *testing.T) {
	ctx := testRunContext(t, diagnoseRuntime)
	if err := ctx.Cache.SetActiveEngine(""); err != nil {
		t.Fatal(err)
	}

	cmd := Chat(ctx)
	cmd.SetArgs([]string{})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	err := cmd.Execute()
	if want := common.NoEngineSelected(); err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}
