package shardfile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"sort"
)

// File presents regular, immutable files as one read-only byte stream.
// Reads can run concurrently and do not share a file offset.
type File struct {
	parts []part
	size  int64
}

type part struct {
	file  *os.File
	start int64
	end   int64
}

// Open joins the files in the given order without copying their contents.
// The caller must close the returned File.
func Open(paths []string) (_ *File, err error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("opening shards: no paths: %w", fs.ErrInvalid)
	}

	f := &File{parts: make([]part, 0, len(paths))}
	defer func() {
		if err != nil {
			err = errors.Join(err, f.Close())
		}
	}()

	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("opening shard: %w", err)
		}
		f.parts = append(f.parts, part{file: file, start: f.size})
		info, err := file.Stat()
		if err != nil {
			return nil, fmt.Errorf("checking shard: %w", err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("shard %q is not a regular file: %w", path, fs.ErrInvalid)
		}
		if info.Size() > math.MaxInt64-f.size {
			return nil, fmt.Errorf("total size exceeds int64 at shard %q", path)
		}
		f.size += info.Size()
		f.parts[len(f.parts)-1].end = f.size
	}
	return f, nil
}

func (f *File) Size() int64 {
	return f.size
}

func (f *File) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative read offset %d: %w", off, fs.ErrInvalid)
	}
	if len(p) == 0 {
		return 0, nil
	}

	i := sort.Search(len(f.parts), func(i int) bool { return f.parts[i].end > off })
	n := 0
	for ; i < len(f.parts) && n < len(p); i++ {
		part := f.parts[i]
		want := min(int64(len(p)-n), part.end-off)
		if want == 0 {
			continue
		}
		got, err := part.file.ReadAt(p[n:n+int(want)], off-part.start)
		n += got
		off += int64(got)
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return n, fmt.Errorf("reading shard %q: %w", part.file.Name(), err)
		}
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (f *File) Close() error {
	var errs []error
	for _, part := range f.parts {
		if err := part.file.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
