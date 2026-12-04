package commands

import (
	"bytes"
	"errors"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
)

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
		noEngine   bool
		cacheErr   error
		wantErr    error
		wantErrMsg string
	}{
		{
			name:       "no active engine",
			noEngine:   true,
			wantErrMsg: "No active engine is set. Please set an active engine and try again.",
		},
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
			if tt.noEngine {
				if err := ctx.Cache.SetActiveEngine(""); err != nil {
					t.Fatal(err)
				}
			}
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
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
