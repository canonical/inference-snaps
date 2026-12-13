package shardfile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func writeShards(t *testing.T, contents ...string) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, len(contents))
	for i, content := range contents {
		paths[i] = filepath.Join(dir, fmt.Sprintf("shard-%d", i))
		if err := os.WriteFile(paths[i], []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return paths
}

func TestReadAt(t *testing.T) {
	f, err := Open(writeShards(t, "", "abc", "", "def", "gh", ""))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})
	if got := f.Size(); got != 8 {
		t.Fatalf("Size() = %d, want 8", got)
	}

	for _, tc := range []struct {
		name string
		off  int64
		size int
		want string
		err  error
	}{
		{"within shard", 1, 2, "bc", nil},
		{"at shard boundary", 3, 3, "def", nil},
		{"across shards", 2, 6, "cdefgh", nil},
		{"past end", 5, 6, "fgh", io.EOF},
		{"at end", 8, 3, "", io.EOF},
		{"beyond end", 10, 3, "", io.EOF},
		{"empty buffer", 8, 0, "", nil},
		{"negative offset", -1, 3, "", fs.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			buf := make([]byte, tc.size)
			n, err := f.ReadAt(buf, tc.off)
			if n != len(tc.want) || string(buf[:n]) != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("ReadAt() = %q, %d, %v; want %q, %d, %v", buf[:n], n, err, tc.want, len(tc.want), tc.err)
			}
		})
	}
}

func TestOpenInvalidShards(t *testing.T) {
	paths := writeShards(t, "abc")
	for _, tc := range []struct {
		name  string
		paths []string
		err   error
	}{
		{"no paths", nil, fs.ErrInvalid},
		{"missing shard", []string{paths[0], paths[0] + ".missing"}, fs.ErrNotExist},
		{"directory", []string{paths[0], filepath.Dir(paths[0])}, fs.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := Open(tc.paths)
			if !errors.Is(err, tc.err) || f != nil {
				if f != nil {
					t.Cleanup(func() { _ = f.Close() })
				}
				t.Fatalf("Open() = %v, %v; want nil, %v", f, err, tc.err)
			}
		})
	}
}
