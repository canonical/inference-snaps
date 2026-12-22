package commands

import (
	"os"
	"strings"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/commands/common"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/snap"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
)

func TestParseKeyValue(t *testing.T) {
	cmd := setCommand{}

	tests := map[string]struct {
		input       string
		wantKey     string
		wantValue   string
		errContains string
	}{
		"empty input": {
			input:       "",
			errContains: "expected key=value",
		},
		"missing equal sign": {
			input:       "model",
			errContains: "expected key=value",
		},
		"starts with equal sign": {
			input:       "=value",
			errContains: "key must not start with an equal sign",
		},
		"simple pair": {
			input:     "model=llama",
			wantKey:   "model",
			wantValue: "llama",
		},
		"value keeps equal signs": {
			input:     "api.endpoint=https://example.com?a=b",
			wantKey:   "api.endpoint",
			wantValue: "https://example.com?a=b",
		},
	}

	for testName, testCase := range tests {
		t.Run(testName, func(t *testing.T) {
			gotKey, gotValue, err := cmd.parseKeyValue(testCase.input)
			if testCase.errContains != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", testCase.errContains)
				}
				if !strings.Contains(err.Error(), testCase.errContains) {
					t.Fatalf("expected error containing %q, got %q", testCase.errContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if gotKey != testCase.wantKey || gotValue != testCase.wantValue {
				t.Fatalf("expected (%q, %q), got (%q, %q)", testCase.wantKey, testCase.wantValue, gotKey, gotValue)
			}
		})
	}
}

func TestParseKeyValues(t *testing.T) {
	cmd := setCommand{}

	tests := map[string]struct {
		input       []string
		want        map[string]string
		errContains string
	}{
		"single pair": {
			input: []string{"model=llama"},
			want: map[string]string{
				"model": "llama",
			},
		},
		"multiple pairs": {
			input: []string{"model=llama", "api.endpoint=https://example.com?a=b"},
			want: map[string]string{
				"model":        "llama",
				"api.endpoint": "https://example.com?a=b",
			},
		},
		"duplicate key": {
			input:       []string{"model=llama", "model=mistral"},
			errContains: "duplicate key",
		},
		"invalid pair is rejected": {
			input:       []string{"model=llama", "invalid"},
			errContains: "expected key=value",
		},
	}

	for testName, testCase := range tests {
		t.Run(testName, func(t *testing.T) {
			got, err := cmd.parseKeyValues(testCase.input)
			if testCase.errContains != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", testCase.errContains)
				}
				if !strings.Contains(err.Error(), testCase.errContains) {
					t.Fatalf("expected error containing %q, got %q", testCase.errContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if len(got) != len(testCase.want) {
				t.Fatalf("expected %d parsed keys, got %d: %#v", len(testCase.want), len(got), got)
			}

			for key, wantValue := range testCase.want {
				gotValue, found := got[key]
				if !found || gotValue != wantValue {
					t.Fatalf("expected key %q to be %q, got %#v", key, wantValue, got)
				}
			}
		})
	}
}

func TestValidateEnvKeys(t *testing.T) {
	tests := map[string]struct {
		input       map[string]string
		errContains string
	}{
		"non-env key with dots is allowed": {
			input: map[string]string{"api.endpoint": "https://example.com"},
		},
		"valid env key": {
			input: map[string]string{"env.my-var": "value"},
		},
		"valid env key with digits": {
			input: map[string]string{"env.my-var-2": "value"},
		},
		"env key with leading hyphen is rejected": {
			input:       map[string]string{"env.-my-llo": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with consecutive hyphens is rejected": {
			input:       map[string]string{"env.my---llo": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with dot is rejected": {
			input:       map[string]string{"env.a.b": "c"},
			errContains: "must start with a lowercase letter",
		},
		"env key with trailing dot is rejected": {
			input:       map[string]string{"env.var.": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with empty name is rejected": {
			input:       map[string]string{"env.": "value"},
			errContains: "must not be empty",
		},
		"env key with uppercase letters is rejected": {
			input:       map[string]string{"env.AAA": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with mixed case is rejected": {
			input:       map[string]string{"env.MyVar": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with underscore is rejected": {
			input:       map[string]string{"env.x_y": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with plus is rejected": {
			input:       map[string]string{"env.x+y": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key with tilde is rejected": {
			input:       map[string]string{"env.x~y": "value"},
			errContains: "must start with a lowercase letter",
		},
		"env key starting with a digit is rejected": {
			input:       map[string]string{"env.1var": "value"},
			errContains: "must start with a lowercase letter",
		},
	}

	for testName, testCase := range tests {
		t.Run(testName, func(t *testing.T) {
			err := validateEnvKeys(testCase.input)
			if testCase.errContains != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", testCase.errContains)
				}
				if !strings.Contains(err.Error(), testCase.errContains) {
					t.Fatalf("expected error containing %q, got %q", testCase.errContains, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %q", err.Error())
			}
		})
	}
}

func TestSetValueSuccessForUserConfig(t *testing.T) {
	mockConfig := storage.NewMockConfig()
	mockConfig.Set("api.endpoint", "https://old.example.com", storage.UserConfig)
	cmd := setCommand{
		noRestart: true,
		Context: &common.Context{
			Config: mockConfig,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{"api.endpoint": "https://new.example.com"})
	if err != nil {
		t.Fatal(err)
	}

	values, err := mockConfig.Get("api.endpoint")
	if err != nil {
		t.Fatal(err)
	}

	if value, found := values["api.endpoint"]; !found || value != "https://new.example.com" {
		t.Fatalf("expected api.endpoint in user config to be set to full value, got %#v", values)
	}
}

func TestSetValueRejectsUnknownKeys(t *testing.T) {
	config := storage.NewMockConfig()
	cmd := setCommand{
		noRestart: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{"api.endpoint": "https://example.com"})
	if err == nil {
		t.Fatal("expected error for unknown key, got nil")
	} else {
		if !strings.Contains(err.Error(), "is not found") {
			t.Fatalf("expected unknown key error, got: %s", err)
		}
	}
}

func TestSetNoPromptIfValueNotChanged(t *testing.T) {
	config := storage.NewMockConfig()
	config.Set("api.port", "8080", storage.UserConfig)
	config.Set("api.endpoint", "https://old.example.com", storage.UserConfig)
	cmd := setCommand{
		noRestart: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{
		"api.endpoint": "https://new.example.com",
		"api.port":     "9090"})
	if err != nil {
		t.Fatalf("setValues returned an unexpected error: %v", err)
	}

	values, err := config.Get("api")
	if err != nil {
		t.Fatal(err)
	}

	if value, found := values["api.endpoint"]; !found || value != "https://new.example.com" {
		t.Fatalf("expected api.endpoint to be updated, got %#v", values)
	}

	if value, found := values["api.port"]; !found || value != "9090" {
		t.Fatalf("expected api.port to be updated, got %#v", values)
	}
}

func TestSetValuesRejectsUnknownKeysAtomically(t *testing.T) {
	config := storage.NewMockConfig()
	config.Set("api.endpoint", "https://old.example.com", storage.UserConfig)
	config.Set("api.port", "8080", storage.UserConfig)
	cmd := setCommand{
		noRestart: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{
		"api.endpoint": "https://new.example.com",
		"unknown.key":  "value"})
	if err == nil {
		t.Fatal("expected unknown key error, got nil")
	}
	expectedErr := "not found"
	if !strings.Contains(err.Error(), expectedErr) {
		t.Fatalf("expected error containing %q, got: %s", expectedErr, err)
	}

	values, err := config.Get("api")
	if err != nil {
		t.Fatal(err)
	}

	if value, found := values["api.endpoint"]; !found || value != "https://old.example.com" {
		t.Fatalf("expected no writes after validation error, got %#v", values)
	}
}

func TestSetAcceptsUnknownEnvKeys(t *testing.T) {
	config := storage.NewMockConfig()
	cmd := setCommand{
		noRestart: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{"env.custom-key": "custom-value"})
	if err != nil {
		t.Fatal(err)
	}

	values, err := config.Get("env.custom-key")
	if err != nil {
		t.Fatal(err)
	}

	if value, found := values["env.custom-key"]; !found || value != "custom-value" {
		t.Fatalf("expected env.custom-key to be set to custom-value, got %#v", values)
	}
}

func TestSet(t *testing.T) {
	cmd := setCommand{
		Context: &common.Context{
			Config: storage.NewMockConfig(),
			Snap:   snap.Mock(),
		},
	}

	t.Run("user", func(t *testing.T) {
		err := cmd.set([]string{"model=llama"})
		if err == nil {
			t.Fatal("expected error for unknown key, got nil")
		}
	})

	t.Run("package", func(t *testing.T) {
		cmd.packageConfig = true
		cmd.engineConfig = false
		err := cmd.set([]string{"model=llama"})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("engine", func(t *testing.T) {
		cmd.packageConfig = false
		cmd.engineConfig = true
		err := cmd.set([]string{"model=llama"})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestSetHttpPort(t *testing.T) {
	const currentPort = "8080"

	tests := map[string]struct {
		key     string
		value   string
		wantErr bool
	}{
		"lowest port":                  {key: "http.port", value: "1"},
		"highest port":                 {key: "http.port", value: "65535"},
		"namespaced port":              {key: "webui.http.port", value: "9090"},
		"other keys are not validated": {key: "api.endpoint", value: "abcd"},
		"zero":                         {key: "http.port", value: "0", wantErr: true},
		"above range":                  {key: "http.port", value: "65536", wantErr: true},
		"negative":                     {key: "http.port", value: "-1", wantErr: true},
		"not a number":                 {key: "http.port", value: "abcd", wantErr: true},
		"decimal":                      {key: "http.port", value: "80.5", wantErr: true},
		"empty":                        {key: "http.port", value: "", wantErr: true},
		"invalid namespaced port":      {key: "webui.http.port", value: "99999", wantErr: true},
	}

	for testName, testCase := range tests {
		t.Run(testName, func(t *testing.T) {
			config := storage.NewMockConfig()
			if err := config.Set(testCase.key, currentPort, storage.UserConfig); err != nil {
				t.Fatal(err)
			}
			cmd := setCommand{
				noRestart: true,
				Context: &common.Context{
					Config: config,
					Snap:   snap.Mock(),
				},
			}

			err := cmd.set([]string{testCase.key + "=" + testCase.value})

			wantValue := testCase.value
			if testCase.wantErr {
				wantValue = currentPort // a rejected value must not be stored
				if err == nil {
					t.Error("expected error, got nil")
				} else if !strings.Contains(err.Error(), "from 1 to 65535") {
					t.Errorf("expected error to state the valid range, got %q", err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %q", err)
			}

			values, err := config.Get(testCase.key)
			if err != nil {
				t.Fatal(err)
			}
			if values[testCase.key] != wantValue {
				t.Errorf("expected %s to be %q, got %q", testCase.key, wantValue, values[testCase.key])
			}
		})
	}
}

func ExampleSet_assumeYesRestartServices() {
	if err := os.Setenv("SNAP_INSTANCE_NAME", "example-snap"); err != nil {
		panic(err)
	}
	defer func() {
		_ = os.Unsetenv("SNAP_INSTANCE_NAME")
	}()

	config := storage.NewMockConfig()
	config.Set("api.endpoint", "https://old.example.com", storage.UserConfig)
	cmd := setCommand{
		assumeYes: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	if err := cmd.setUserConfigs(map[string]string{"api.endpoint": "https://example.com"}); err != nil {
		panic(err)
	}

	// Output:
	// [mock] Restarting all services
}

func ExampleSet_noRestartWhenFinalValueUnchanged() {
	config := storage.NewMockConfig()
	config.Set("api.port", "8080", storage.UserConfig)
	cmd := setCommand{
		assumeYes: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{"api.port": "8080"})
	if err != nil {
		panic(err)
	}

	// Output:
}

func ExampleSet_restartWhenFinalValueChanged() {
	config := storage.NewMockConfig()
	config.Set("api.port", "8080", storage.UserConfig)
	cmd := setCommand{
		assumeYes: true,
		Context: &common.Context{
			Config: config,
			Snap:   snap.Mock(),
		},
	}

	err := cmd.setUserConfigs(map[string]string{"api.port": "9999"})
	if err != nil {
		panic(err)
	}

	// Output:
	// [mock] Restarting all services
}
