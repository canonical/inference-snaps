package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/shardfile"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/utils"
)

type shardMount func(dir, name string, source *shardfile.File) (unmount func() error, err error)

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
	dir, err := os.MkdirTemp(base, "mount-")
	if err != nil {
		return nil, errors.Join(err, source.Close())
	}
	name := filepath.Base(target)
	unmount, err := mount(dir, name, source)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("mounting %q: %w", dir, err), source.Close(), os.Remove(dir))
	}
	cleanupMount := func() error {
		unmountErr := unmount()
		closeErr := source.Close()
		if unmountErr != nil {
			return errors.Join(fmt.Errorf("unmounting %q: %w", dir, unmountErr), closeErr)
		}
		return errors.Join(closeErr, os.Remove(dir))
	}
	mountedFile := filepath.Join(dir, name)
	if err := utils.CreateTempSymlink(mountedFile, target); err != nil {
		return nil, errors.Join(err, cleanupMount())
	}
	return func() error {
		// Do not remove another instance's link if it replaced ours.
		current, err := os.Readlink(target)
		if err == nil && current == mountedFile {
			_, err = utils.RemoveTempSymlink(target)
		} else if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		return errors.Join(err, cleanupMount())
	}, nil
}
