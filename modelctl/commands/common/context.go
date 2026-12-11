package common

import (
	"io"
	"os"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/snap"
	"github.com/canonical/inference-snaps/modelctl/v2/internal/storage"
)

type Context struct {
	EnginesDir  string
	RuntimesDir string
	ModelsDir   string
	Version     string
	Verbose     bool
	Cache       storage.Cache
	Config      storage.Config
	Snap        snap.Snap

	// Stdout and Stderr are optional. When nil, the process streams are used.
	Stdout io.Writer
	Stderr io.Writer
}

// OutOrStdout returns the configured stdout writer, or the current os.Stdout.
func (c *Context) OutOrStdout() io.Writer {
	if c != nil && c.Stdout != nil {
		return c.Stdout
	}
	return os.Stdout //nolint:forbidigo // default when no writer is injected
}

// ErrOrStderr returns the configured stderr writer, or the current os.Stderr.
func (c *Context) ErrOrStderr() io.Writer {
	if c != nil && c.Stderr != nil {
		return c.Stderr
	}
	return os.Stderr //nolint:forbidigo // default when no writer is injected
}
