package engines

import (
	"fmt"
	"strings"
)

type Layout struct {
	Symlink string   `yaml:"symlink"`
	Fuse    []string `yaml:"fuse,omitempty"`
}

func (layout Layout) Validate(target string) error {
	if target == "" {
		return fmt.Errorf("layout: required field is not set: target")
	}
	if layout.Fuse == nil {
		if layout.Symlink == "" {
			return fmt.Errorf("layout %q: specify either symlink or fuse", target)
		}
		return nil
	}
	if layout.Symlink != "" {
		return fmt.Errorf("layout %q: symlink and fuse are mutually exclusive", target)
	}
	if len(layout.Fuse) == 0 {
		return fmt.Errorf("layout %q: fuse requires at least one shard", target)
	}
	for i, path := range layout.Fuse {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("layout %q: fuse shard %d has an empty path", target, i+1)
		}
	}
	return nil
}

func ValidateLayout(layout map[string]Layout) error {
	for target, entry := range layout {
		if err := entry.Validate(target); err != nil {
			return err
		}
	}
	return nil
}
