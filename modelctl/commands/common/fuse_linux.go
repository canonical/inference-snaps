package common

import (
	"context"
	"errors"
	"io"
	"os"
	"syscall"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/shardfile"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

type shardRoot struct {
	fs.Inode
	name   string
	source *shardfile.File
}

func (r *shardRoot) OnAdd(ctx context.Context) {
	node := r.NewPersistentInode(ctx, &shardNode{source: r.source}, fs.StableAttr{Mode: fuse.S_IFREG})
	r.AddChild(r.name, node, false)
}

type shardNode struct {
	fs.Inode
	source *shardfile.File
}

func (f *shardNode) Open(_ context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	if flags&syscall.O_ACCMODE != syscall.O_RDONLY {
		return nil, 0, syscall.EROFS
	}
	return nil, fuse.FOPEN_KEEP_CACHE, 0
}

func (f *shardNode) Getattr(_ context.Context, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = fuse.S_IFREG | 0444
	out.Size = uint64(f.source.Size())
	return 0
}

func (f *shardNode) Read(_ context.Context, _ fs.FileHandle, buf []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	n, err := f.source.ReadAt(buf, off)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, syscall.EIO
	}
	return fuse.ReadResultData(buf[:n]), 0
}

func lockFuseMountDir(dir string) (func(), error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return func() { _ = f.Close() }, nil
}

func mountShardFile(dir, name string, source *shardfile.File) (func() error, error) {
	options := &fs.Options{MountOptions: fuse.MountOptions{
		Name:              "modelctl",
		DirectMountStrict: true,
		DirectMountFlags:  syscall.MS_RDONLY | syscall.MS_NODEV | syscall.MS_NOSUID,
	}}
	root := &shardRoot{name: name, source: source}
	server, err := fuse.NewServer(fs.NewNodeFS(root, options), dir, &options.MountOptions)
	if err != nil {
		return nil, err
	}
	go server.Serve()
	if err := server.WaitMount(); err != nil {
		return nil, errors.Join(err, server.Unmount())
	}
	return server.Unmount, nil
}
