package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/shardfile"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
)

type shardMount func(dir, name string, source *shardfile.File) error

var fuseMountDirName = regexp.MustCompile(`^mount-[0-9]+$`)

func setupFuseMount(target string, shards []string) (func() error, error) {
	return setupFuseLayout(target, shards, mountShardFile)
}

func setupFuseLayout(target string, shards []string, mount shardMount) (func() error, error) {
	common := os.Getenv("SNAP_COMMON")
	if !filepath.IsAbs(common) {
		return nil, errors.New("FUSE layout requires SNAP_COMMON to be an absolute path")
	}
	source, err := shardfile.Open(shards)
	if err != nil {
		return nil, err
	}

	base := filepath.Join(common, "modelctl", "fuse")
	if err := os.MkdirAll(base, 0700); err != nil {
		return nil, errors.Join(err, source.Close())
	}
	name := filepath.Base(target)
	dir, err := createFuseMount(base, name, source, mount)
	if err != nil {
		return nil, errors.Join(err, source.Close())
	}
	mountedFile := filepath.Join(dir, name)
	if err := utils.CreateTempSymlink(mountedFile, target); err != nil {
		return nil, errors.Join(err, source.Close())
	}
	return func() error {
		// Do not remove another instance's link if it replaced ours.
		current, err := os.Readlink(target)
		if err == nil && current == mountedFile {
			_, err = utils.RemoveTempSymlink(target)
		} else if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		return errors.Join(err, source.Close())
	}, nil
}

func createFuseMount(base, name string, source *shardfile.File, mount shardMount) (string, error) {
	// Serialize the sweep and mount so another invocation cannot remove a
	// mountpoint in the gap between MkdirTemp and mount.
	unlock, err := lockFuseMountDir(base)
	if err != nil {
		return "", fmt.Errorf("locking FUSE mount directory %q: %w", base, err)
	}
	defer unlock()

	entries, _ := os.ReadDir(base) // Best effort; still try any entries already read.
	for _, entry := range entries {
		if entry.IsDir() && fuseMountDirName.MatchString(entry.Name()) {
			// Remove only empty directories. Still-mounted paths cannot be removed.
			_ = os.Remove(filepath.Join(base, entry.Name()))
		}
	}
	dir, err := os.MkdirTemp(base, "mount-")
	if err != nil {
		return "", err
	}
	if err := mount(dir, name, source); err != nil {
		_ = os.Remove(dir) // The mount may already be attached if initialization failed.
		return "", fmt.Errorf("mounting %q: %w", dir, err)
	}
	return dir, nil
}
