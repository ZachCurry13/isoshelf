package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// copyLocal brings a finished file from somewhere else on the network (a
// torrent client's completed folder, as a share) into the partial folder,
// hashing as it goes, so what happens next - the checksum check, the
// signature, the rename into place - is exactly what a download gets. The
// source is only read. Only a regular file is taken: a link could name
// anything the process can read.
func copyLocal(ctx context.Context, src, part, name string, progress func(Progress)) (*downloadState, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("the finished file can't be read: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s isn't a plain file", name)
	}
	out, err := os.Create(part)
	if err != nil {
		return nil, err
	}
	sum := sha256.New()
	buf := make([]byte, 1<<20)
	var n, told int64
	for {
		if err := ctx.Err(); err != nil {
			out.Close()
			os.Remove(part)
			return nil, err
		}
		got, rerr := f.Read(buf)
		if got > 0 {
			if _, err := out.Write(buf[:got]); err != nil {
				out.Close()
				os.Remove(part)
				return nil, err
			}
			sum.Write(buf[:got])
			n += int64(got)
			if n-told >= 8<<20 {
				progress(Progress{Stage: Downloading, Filename: name, Done: n, Total: info.Size()})
				told = n
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			os.Remove(part)
			return nil, rerr
		}
	}
	if err := out.Close(); err != nil {
		os.Remove(part)
		return nil, err
	}
	progress(Progress{Stage: Downloading, Filename: name, Done: n, Total: info.Size()})
	return &downloadState{size: n, sha256: hex.EncodeToString(sum.Sum(nil))}, nil
}
