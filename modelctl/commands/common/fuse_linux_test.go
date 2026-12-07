package common

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFuseMountIntegration(t *testing.T) {
	if os.Getenv("MODELCTL_TEST_FUSE_MOUNT") != "1" {
		t.Skip("set MODELCTL_TEST_FUSE_MOUNT=1 in an environment that permits direct FUSE mounts")
	}
	dir := t.TempDir()
	t.Setenv("SNAP_COMMON", dir)
	paths := []string{filepath.Join(dir, "part1"), filepath.Join(dir, "part2")}
	for i, data := range []string{"abc", "def"} {
		if err := os.WriteFile(paths[i], []byte(data), 0400); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(dir, "model.bin")
	clean, err := setupFuseMount(target, paths)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := clean(); err != nil {
			t.Error(err)
		}
	})
	second, err := setupFuseMount(filepath.Join(dir, "other.bin"), paths)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := second(); err != nil {
			t.Error(err)
		}
	})
	f, err := os.Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("closing model file: %v", err)
		}
	}()
	data, err := syscall.Mmap(int(f.Fd()), 0, 6, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(data); err != nil {
			t.Errorf("unmapping model file: %v", err)
		}
	}()
	if string(data) != "abcdef" {
		t.Fatalf("mapped data = %q, want abcdef", data)
	}
}
