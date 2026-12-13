package commands

import (
	"bytes"
	"testing"
)

func TestChatPreconditions(t *testing.T) {
	tests := []struct {
		name     string
		noEngine bool
		noModel  bool
		want     string
	}{
		{name: "no engine", noEngine: true, want: "no engine is set: pick an engine and retry"},
		{name: "no model", noModel: true, want: "no model is set: pick a model and retry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testRunContext(t, diagnoseRuntime)
			activateTestModel(t, ctx)
			if tt.noEngine {
				if err := ctx.Cache.SetActiveEngine(""); err != nil {
					t.Fatal(err)
				}
			}
			if tt.noModel {
				if err := ctx.Cache.SetActiveModel(""); err != nil {
					t.Fatal(err)
				}
			}

			cmd := Chat(ctx)
			cmd.SetArgs([]string{})
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
			err := cmd.Execute()
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}
