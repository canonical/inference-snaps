package common

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/shardfile"
)

func TestSetupFuseLayout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SNAP_COMMON", dir)
	first, second := filepath.Join(dir, "shard-1"), filepath.Join(dir, "shard-2")
	for path, content := range map[string]string{first: "abc", second: "def"} {
		if err := os.WriteFile(path, []byte(content), 0400); err != nil {
			t.Fatal(err)
		}
	}

	for _, occupied := range []bool{false, true} {
		name := "published"
		if occupied {
			name = "occupied"
		}
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "model.bin")
			if occupied {
				if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var mountDir string
			clean, err := setupFuseLayout(target, []string{first, second}, func(dir, name string, file *shardfile.File) (func() error, error) {
				mountDir = dir
				buf, err := io.ReadAll(io.NewSectionReader(file, 0, file.Size()))
				if err != nil {
					return nil, err
				}
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, buf, 0400); err != nil {
					return nil, err
				}
				return func() error { return os.Remove(path) }, nil
			})
			if filepath.Dir(mountDir) != filepath.Join(dir, "modelctl", "fuse") {
				t.Errorf("wrong mount directory: %q", mountDir)
			}
			if occupied {
				if err == nil || clean != nil {
					t.Fatal("expected setup to fail rather than replace a regular file")
				}
				if data, err := os.ReadFile(target); err != nil || string(data) != "keep" {
					t.Errorf("existing file was not preserved: %q, %v", data, err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if got, err := os.Readlink(target); err != nil || got != filepath.Join(mountDir, "model.bin") {
					t.Errorf("unexpected layout symlink: %q, %v", got, err)
				}
				if data, err := os.ReadFile(target); err != nil || string(data) != "abcdef" {
					t.Errorf("unexpected linked file content: %q, %v", data, err)
				}
				if err := clean(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("symlink not removed: %v", err)
				}
			}
			if _, err := os.Stat(mountDir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("mount directory not removed: %v", err)
			}
		})
	}
}

func TestSetupFuseLayoutRemovesStaleMountDirectories(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SNAP_COMMON", dir)
	base := filepath.Join(dir, "modelctl", "fuse")
	stale := filepath.Join(base, "mount-100")
	busy := filepath.Join(base, "mount-200")
	unrelated := filepath.Join(base, "other")
	for _, path := range []string{stale, busy, unrelated} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{filepath.Join(busy, "model.bin"), filepath.Join(base, "mount-300")} {
		if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	shard := filepath.Join(dir, "shard")
	if err := os.WriteFile(shard, []byte("abc"), 0400); err != nil {
		t.Fatal(err)
	}

	clean, err := setupFuseLayout(filepath.Join(dir, "model.bin"), []string{shard}, func(_, _ string, _ *shardfile.File) (func() error, error) {
		if _, err := os.Lstat(stale); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("stale directory should be gone before mounting: %v", err)
		}
		return func() error { return nil }, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := clean(); err != nil {
			t.Error(err)
		}
	})
	for _, path := range []string{filepath.Join(busy, "model.bin"), filepath.Join(base, "mount-300"), unrelated} {
		if _, err := os.Lstat(path); err != nil {
			t.Errorf("%s should be preserved: %v", path, err)
		}
	}
}

func TestSetupFuseLayoutClosesShardsOnUnmountFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SNAP_COMMON", dir)
	shard := filepath.Join(dir, "shard")
	if err := os.WriteFile(shard, []byte("abc"), 0400); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "model.bin")
	unmountErr := errors.New("unmount failed")
	var mountDir string
	var source *shardfile.File
	clean, err := setupFuseLayout(target, []string{shard}, func(dir, _ string, file *shardfile.File) (func() error, error) {
		mountDir, source = dir, file
		t.Cleanup(func() { _ = file.Close() })
		return func() error {
			if _, err := file.ReadAt(make([]byte, 1), 0); err != nil {
				t.Errorf("shard closed before unmount: %v", err)
			}
			return unmountErr
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := clean(); !errors.Is(err, unmountErr) {
		t.Errorf("cleanup error = %v, want %v", err, unmountErr)
	}
	if _, err := source.ReadAt(make([]byte, 1), 0); !errors.Is(err, os.ErrClosed) {
		t.Errorf("shard read after cleanup = %v, want %v", err, os.ErrClosed)
	}
	if _, err := os.Stat(mountDir); err != nil {
		t.Errorf("mount directory should remain after unmount failure: %v", err)
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("layout symlink should be removed: %v", err)
	}
}
