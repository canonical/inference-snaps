//go:build !linux

package common

import (
	"errors"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/shardfile"
)

func lockFuseMountDir(string) (func(), error) {
	return func() {}, nil
}

func mountShardFile(_, _ string, _ *shardfile.File) (func() error, error) {
	return nil, errors.New("FUSE layouts are only supported on Linux")
}
