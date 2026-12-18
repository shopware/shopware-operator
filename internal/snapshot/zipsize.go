package snapshot

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"math"
)

const (
	// extractBlockSize is the filesystem block each extracted file is rounded
	// up to, so archives with many small files are not under-estimated.
	extractBlockSize = 4 * 1024

	// zipReadWindow is how much of the archive windowReaderAt fetches per
	// read. The central directory runs from its offset to the end of the
	// archive, so a directory up to this size is fetched in a single request.
	zipReadWindow = 32 * 1024 * 1024
)

// ArchiveUsage is the temp storage footprint of a snapshot archive.
type ArchiveUsage struct {
	// ArchiveBytes is the size of the ZIP archive itself.
	ArchiveBytes int64
	// ExtractedBytes is the total uncompressed size of the archive's files,
	// each rounded up to extractBlockSize.
	ExtractedBytes int64
	// Files is the number of file entries in the archive.
	Files int
}

// zipArchiveUsage reads the archive's central directory from r and sums the
// declared uncompressed sizes of its files. It reads only the end of the
// archive, not the file data, so r can be backed by ranged S3 requests.
func zipArchiveUsage(r io.ReaderAt, size int64) (ArchiveUsage, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return ArchiveUsage{}, fmt.Errorf("read zip central directory: %w", err)
	}
	extracted, files, err := extractedBytes(zr.File)
	if err != nil {
		return ArchiveUsage{}, err
	}
	return ArchiveUsage{ArchiveBytes: size, ExtractedBytes: extracted, Files: files}, nil
}

// extractedBytes returns the disk space extracting files needs and the number
// of file (non-directory) entries.
func extractedBytes(files []*zip.File) (int64, int, error) {
	var total int64
	var count int
	for _, f := range files {
		if f.Mode().IsDir() {
			continue
		}
		if f.UncompressedSize64 > math.MaxInt64-extractBlockSize {
			return 0, 0, fmt.Errorf("zip entry %s declares an invalid size %d", f.Name, f.UncompressedSize64)
		}
		size := roundUpToBlock(int64(f.UncompressedSize64))
		if total > math.MaxInt64-size {
			return 0, 0, errors.New("zip entries declare a total size that overflows int64")
		}
		total += size
		count++
	}
	return total, count, nil
}

func roundUpToBlock(n int64) int64 {
	return (n + extractBlockSize - 1) / extractBlockSize * extractBlockSize
}

// windowReaderAt serves ReadAt calls from one cached window of the
// underlying reader. On a miss it fetches up to window bytes from the
// requested offset. archive/zip reads the central directory sequentially in
// small chunks; without this, every chunk would be a separate S3 request.
type windowReaderAt struct {
	r      io.ReaderAt
	size   int64
	window int
	bufOff int64
	buf    []byte
}

func newWindowReaderAt(r io.ReaderAt, size int64, window int) *windowReaderAt {
	return &windowReaderAt{r: r, size: size, window: window}
}

func (w *windowReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("windowReaderAt: negative offset")
	}
	n := 0
	for n < len(p) {
		pos := off + int64(n)
		if pos >= w.size {
			return n, io.EOF
		}
		if pos < w.bufOff || pos >= w.bufOff+int64(len(w.buf)) {
			if err := w.fill(pos, len(p)-n); err != nil {
				return n, err
			}
		}
		n += copy(p[n:], w.buf[pos-w.bufOff:])
	}
	return n, nil
}

func (w *windowReaderAt) fill(pos int64, want int) error {
	length := int64(max(want, w.window))
	end := min(w.size, pos+length)
	buf := make([]byte, end-pos)
	n, err := w.r.ReadAt(buf, pos)
	if n < len(buf) {
		if err == nil || err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	w.bufOff, w.buf = pos, buf
	return nil
}
