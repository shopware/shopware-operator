package snapshot

import (
	"archive/zip"
	"bytes"
	"context"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gi = int64(1024 * 1024 * 1024)

type zipTestEntry struct {
	name string
	data []byte
	dir  bool
}

func buildZip(t *testing.T, entries []zipTestEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		if e.dir {
			_, err := zw.Create(e.name + "/")
			require.NoError(t, err)
			continue
		}
		// Same header setup as addFilesToZip: Deflate, sizes written after
		// the data (data descriptor), so only the central directory has them.
		w, err := zw.CreateHeader(&zip.FileHeader{Name: e.name, Method: zip.Deflate})
		require.NoError(t, err)
		_, err = w.Write(e.data)
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// countingReaderAt records the ReadAt calls, standing in for ranged S3 GETs.
type countingReaderAt struct {
	r     io.ReaderAt
	calls int
	bytes int64
	minAt int64
}

func (c *countingReaderAt) ReadAt(p []byte, off int64) (int, error) {
	c.calls++
	if c.calls == 1 || off < c.minAt {
		c.minAt = off
	}
	n, err := c.r.ReadAt(p, off)
	c.bytes += int64(n)
	return n, err
}

func TestZipArchiveUsageCountsExtractedContent(t *testing.T) {
	compressible := bytes.Repeat([]byte("a"), 10*1024*1024)
	archive := buildZip(t, []zipTestEntry{
		{name: "database", dir: true},
		{name: "database/dump.sql", data: compressible},
		{name: "public/small.txt", data: []byte("hello")},
		{name: "private/empty", data: nil},
	})

	usage, err := zipArchiveUsage(bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)

	assert.Equal(t, int64(len(archive)), usage.ArchiveBytes)
	// 10Mi exactly, "hello" rounded up to one block, empty file 0, dir skipped.
	assert.Equal(t, int64(len(compressible))+extractBlockSize, usage.ExtractedBytes)
	assert.Equal(t, 3, usage.Files)
	// Deflate shrinks this far below half, so the old archive x 2 under-sized it.
	assert.Greater(t, usage.ExtractedBytes, 2*usage.ArchiveBytes)
}

func TestZipArchiveUsageZip64(t *testing.T) {
	// Over 65535 entries forces a Zip64 end of central directory record.
	entries := make([]zipTestEntry, 70000)
	for i := range entries {
		entries[i] = zipTestEntry{name: "public/f" + strconv.Itoa(i), data: []byte("x")}
	}
	archive := buildZip(t, entries)

	usage, err := zipArchiveUsage(bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	assert.Equal(t, 70000, usage.Files)
	assert.Equal(t, int64(70000*extractBlockSize), usage.ExtractedBytes)
}

func TestZipArchiveUsageInvalidArchive(t *testing.T) {
	data := []byte("this is not a zip archive")
	_, err := zipArchiveUsage(bytes.NewReader(data), int64(len(data)))
	require.ErrorContains(t, err, "read zip central directory")
}

func TestZipArchiveUsageReadsOnlyTheCentralDirectory(t *testing.T) {
	// Incompressible data in front, so the file data dominates the archive.
	data := make([]byte, 4*1024*1024)
	_, err := rand.NewChaCha8([32]byte{1}).Read(data)
	require.NoError(t, err)
	const mediaFiles = 2000
	entries := make([]zipTestEntry, 0, mediaFiles+1)
	entries = append(entries, zipTestEntry{name: "database/dump.zst", data: data})
	for i := range mediaFiles {
		entries = append(entries, zipTestEntry{name: "public/media/file-" + strconv.Itoa(i) + ".jpg", data: []byte("img")})
	}
	archive := buildZip(t, entries)

	counter := &countingReaderAt{r: bytes.NewReader(archive)}
	var usage ArchiveUsage
	usage, err = zipArchiveUsage(newWindowReaderAt(counter, int64(len(archive)), zipReadWindow), int64(len(archive)))
	require.NoError(t, err)
	assert.Equal(t, mediaFiles+1, usage.Files)

	// The end record (two tail reads) plus the directory in one window.
	assert.LessOrEqual(t, counter.calls, 3)
	// The large first entry's data is never fetched.
	assert.Greater(t, counter.minAt, int64(len(data)))
	assert.Less(t, counter.bytes, int64(len(data)))
}

func TestWindowReaderAt(t *testing.T) {
	src := make([]byte, 100)
	for i := range src {
		src[i] = byte(i)
	}
	counter := &countingReaderAt{r: bytes.NewReader(src)}
	w := newWindowReaderAt(counter, int64(len(src)), 16)

	p := make([]byte, 4)
	n, err := w.ReadAt(p, 10)
	require.NoError(t, err)
	assert.Equal(t, 4, n)
	assert.Equal(t, []byte{10, 11, 12, 13}, p)
	// Served from the cached window [10, 26).
	_, err = w.ReadAt(p, 20)
	require.NoError(t, err)
	assert.Equal(t, 1, counter.calls)

	// A read crossing the window end refills from the miss offset.
	_, err = w.ReadAt(p, 24)
	require.NoError(t, err)
	assert.Equal(t, []byte{24, 25, 26, 27}, p)
	assert.Equal(t, 2, counter.calls)

	// A read larger than the window is fetched in one go.
	big := make([]byte, 40)
	n, err = w.ReadAt(big, 50)
	require.NoError(t, err)
	assert.Equal(t, 40, n)
	assert.Equal(t, byte(89), big[39])
	assert.Equal(t, 3, counter.calls)

	// Reading past the end returns what exists and io.EOF.
	n, err = w.ReadAt(p, 98)
	assert.Equal(t, 2, n)
	assert.ErrorIs(t, err, io.EOF)

	_, err = w.ReadAt(p, -1)
	require.Error(t, err)
}

func TestWindowReaderAtShortRead(t *testing.T) {
	// The underlying object is shorter than the size we were told.
	w := newWindowReaderAt(bytes.NewReader([]byte("abc")), 10, 16)
	_, err := w.ReadAt(make([]byte, 4), 0)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestCheckRestoreTempSpace(t *testing.T) {
	archive := buildZip(t, []zipTestEntry{
		{name: "database/dump.sql", data: bytes.Repeat([]byte("a"), 1024*1024)},
	})
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	archiveBytes := int64(len(archive))
	required := archiveBytes + 1024*1024

	ctx := context.Background()
	require.NoError(t, checkRestoreTempSpace(ctx, archiveBytes, zr.File, required))
	require.NoError(t, checkRestoreTempSpace(ctx, archiveBytes, zr.File, 0))

	// The old archive x 2 estimate would have accepted this temp size.
	tooSmall := required - 1
	require.Greater(t, tooSmall, 2*archiveBytes)
	err = checkRestoreTempSpace(ctx, archiveBytes, zr.File, tooSmall)
	require.ErrorIs(t, err, ErrInsufficientTempSpace)
	assert.Contains(t, err.Error(), "extracted 1Mi")
}

func TestExtractZipFilesRejectsEntryLargerThanDeclared(t *testing.T) {
	// A crafted entry whose stored data is larger than its declared size must
	// not write past the size the precheck reserved for it.
	data := bytes.Repeat([]byte("b"), 10*1024)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.CreateRaw(&zip.FileHeader{
		Name:               "public/lie.bin",
		Method:             zip.Store,
		CRC32:              crc32.ChecksumIEEE(data),
		CompressedSize64:   uint64(len(data)),
		UncompressedSize64: 10,
	})
	require.NoError(t, err)
	_, err = w.Write(data)
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)

	dest := t.TempDir()
	err = (&SnapshotService{}).extractZipFiles(zr.File, dest)
	require.ErrorIs(t, err, zip.ErrFormat)

	// Nothing beyond the declared size reaches the disk.
	info, err := os.Stat(filepath.Join(dest, "public", "lie.bin"))
	require.NoError(t, err)
	assert.LessOrEqual(t, info.Size(), int64(10))
}
