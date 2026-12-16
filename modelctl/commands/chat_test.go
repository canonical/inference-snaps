package commands

import (
	"bytes"
	"errors"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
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

type chatErrorCache struct {
	storage.Cache
	err error
}

func (c chatErrorCache) GetActiveEngine() (string, error) {
	return "", c.err
}

func TestChatBaseURLErrors(t *testing.T) {
	lookupErr := errors.New("cache unavailable")
	tests := []struct {
		name       string
		cacheErr   error
		wantErr    error
		wantErrMsg string
	}{
		{
			name:       "no OpenAI server",
			wantErr:    common.ErrNoOpenAiServer,
			wantErrMsg: "getting OpenAI base URL: no OpenAI server available",
		},
		{
			name:       "cache lookup failure",
			cacheErr:   lookupErr,
			wantErr:    lookupErr,
			wantErrMsg: "getting OpenAI base URL: getting server entrypoints: loading runtime manifest: looking up active engine: cache unavailable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDITIONAL_FEATURES", "")
			ctx := testRunContext(t, "name: test-runtime\nservers:\n  kserve:\n    protocol: http\n    base-path: /v2\n")
			activateTestModel(t, ctx)
			if tt.cacheErr != nil {
				ctx.Cache = chatErrorCache{Cache: ctx.Cache, err: tt.cacheErr}
			}

			cmd := Chat(ctx)
			cmd.SetArgs([]string{})
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
			err := cmd.Execute()
			if err == nil || err.Error() != tt.wantErrMsg {
				t.Fatalf("error = %v, want %q", err, tt.wantErrMsg)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
