package engines

import (
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestLayoutValidate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		entry string
		valid bool
	}{
		{"symlink", `symlink: /model`, true},
		{"fuse", `fuse: [/part1, /part2]`, true},
		{"neither", `{}`, false},
		{"both", `{symlink: /model, fuse: [/part1]}`, false},
		{"empty list", `fuse: []`, false},
		{"blank shard path", `fuse: [/part1, " "]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var layout Layout
			if err := yaml.Unmarshal([]byte(tc.entry), &layout); err != nil {
				t.Fatal(err)
			}
			if err := layout.Validate("/tmp/model"); (err == nil) != tc.valid {
				t.Fatalf("Validate() = %v, want valid=%t", err, tc.valid)
			}
		})
	}
}
