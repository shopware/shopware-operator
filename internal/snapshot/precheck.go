package snapshot

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/shopware/shopware-operator/internal/config"
	"github.com/shopware/shopware-operator/internal/logging"
	"github.com/shopware/shopware-operator/internal/util"
	"go.uber.org/zap"
)

// BucketSizer reports S3 sizes: the current-object size of a bucket (live keys
// only) and the footprint of a ZIP archive stored as a single object.
type BucketSizer interface {
	BucketUsage(ctx context.Context, bucket string) (bytes int64, objects int64, err error)
	ArchiveUsage(ctx context.Context, bucket, object string) (ArchiveUsage, error)
}

type minioBucketSizer struct {
	client *minio.Client
}

func (m minioBucketSizer) BucketUsage(ctx context.Context, bucket string) (int64, int64, error) {
	return sumObjectSizes(m.client.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Recursive: true,
	}))
}

// ArchiveUsage reads the archive's ZIP central directory with ranged GETs,
// without downloading the file data.
func (m minioBucketSizer) ArchiveUsage(ctx context.Context, bucket, object string) (ArchiveUsage, error) {
	info, err := m.client.StatObject(ctx, bucket, object, minio.StatObjectOptions{})
	if err != nil {
		return ArchiveUsage{}, err
	}

	opts := minio.GetObjectOptions{}
	// Pin the version we stat'ed, so an overwrite mid-read fails instead of
	// mixing two archives.
	if info.ETag != "" {
		if err := opts.SetMatchETag(info.ETag); err != nil {
			return ArchiveUsage{}, err
		}
	}
	obj, err := m.client.GetObject(ctx, bucket, object, opts)
	if err != nil {
		return ArchiveUsage{}, err
	}
	//nolint:errcheck
	defer obj.Close()

	return zipArchiveUsage(newWindowReaderAt(obj, info.Size, zipReadWindow), info.Size)
}

// DefaultDBCompressionRatio is the assumed zstd compression ratio of the
// MySQL Shell dump relative to the table data size.
const DefaultDBCompressionRatio = 3.0

// DatabaseSizer reports the data size (rows without indexes) of a schema.
type DatabaseSizer interface {
	SchemaDataBytes(ctx context.Context, schema string) (int64, error)
}

type sqlDatabaseSizer struct {
	spec util.DatabaseSpec
}

func (d sqlDatabaseSizer) SchemaDataBytes(ctx context.Context, schema string) (int64, error) {
	db, err := util.OpenSQLDB(&d.spec)
	if err != nil {
		return 0, fmt.Errorf("open database: %w", err)
	}
	//nolint:errcheck
	defer db.Close()

	size, err := util.SchemaDataBytes(ctx, db, schema)
	if err != nil {
		return 0, err
	}

	logger := logging.FromContext(ctx).With(
		zap.String("schema", schema),
		zap.String("serverVersion", size.ServerVersion),
		zap.Bool("mariadb", size.MariaDB),
	)
	switch {
	case size.MariaDB:
		logger.Infow("Read table statistics from MariaDB")
	case size.StatsRefreshed:
		logger.Infow("Read fresh table statistics from MySQL")
	default:
		logger.Warnw("Could not refresh MySQL table statistics, using the server's cached values")
	}
	return size.DataBytes, nil
}

func (s *SnapshotService) resolveDatabaseSizer(cfg *config.SnapshotConfig) (DatabaseSizer, error) {
	if s.dbSizer != nil {
		return s.dbSizer, nil
	}
	spec, err := databaseSpecFromConfig(cfg.Database)
	if err != nil {
		return nil, err
	}
	return sqlDatabaseSizer{spec: spec}, nil
}

func newMinioClient(ctx context.Context, cfg config.S3Config) (*minio.Client, error) {
	cred, err := getAWSKeysWithAsumeRole(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return minio.New(cfg.Endpoint, &minio.Options{
		Creds:  cred,
		Secure: true,
	})
}

func (s *SnapshotService) resolveSizer(ctx context.Context) (BucketSizer, error) {
	if s.sizer != nil {
		return s.sizer, nil
	}
	client, err := newMinioClient(ctx, s.config.S3)
	if err != nil {
		return nil, err
	}
	return minioBucketSizer{client: client}, nil
}

func (s *SnapshotService) precheckTempStorage(ctx context.Context, cfg *config.SnapshotConfig, snapshotCtx *SnapshotContext) error {
	if !snapshotCtx.IncludeS3 && !snapshotCtx.IncludeDB {
		return nil
	}
	if snapshotCtx.TempSizeBytes <= 0 {
		return fmt.Errorf("temp size precheck: temp size must be positive")
	}

	required, err := s.RequiredCreateTempBytes(ctx, cfg, snapshotCtx)
	if err != nil {
		return err
	}

	logging.FromContext(ctx).Infow("Snapshot temp storage precheck",
		zap.String("required", formatBytes(required)),
		zap.String("tempSize", formatBytes(snapshotCtx.TempSizeBytes)),
	)
	if required > snapshotCtx.TempSizeBytes {
		return fmt.Errorf("%w: estimated %s (S3 current objects + database dump + archive) exceeds temp size %s",
			ErrInsufficientTempSpace, formatBytes(required), formatBytes(snapshotCtx.TempSizeBytes))
	}
	return nil
}

// RequiredCreateTempBytes returns the temp storage a snapshot create needs:
// the listed size of the store buckets and the estimated database dump, plus
// the archive written next to them. S3 and the database are measured only when
// the snapshot includes them, in parallel.
func (s *SnapshotService) RequiredCreateTempBytes(ctx context.Context, cfg *config.SnapshotConfig, snapshotCtx *SnapshotContext) (int64, error) {
	ratio := snapshotCtx.DBCompressionRatio
	if ratio == 0 {
		ratio = DefaultDBCompressionRatio
	}
	if ratio < 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return 0, fmt.Errorf("invalid database compression ratio %v: must be a positive number", ratio)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg           sync.WaitGroup
		s3Bytes      int64
		dbDumpBytes  int64
		s3Err, dbErr error
	)
	if snapshotCtx.IncludeS3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s3Bytes, s3Err = s.listedS3Bytes(ctx, cfg)
			if s3Err != nil {
				cancel()
			}
		}()
	}
	if snapshotCtx.IncludeDB {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dbDumpBytes, dbErr = s.estimatedDBDumpBytes(ctx, cfg, ratio)
			if dbErr != nil {
				cancel()
			}
		}()
	}
	wg.Wait()

	if err := joinSnapshotErrors([]error{s3Err, dbErr}); err != nil {
		return 0, err
	}

	required := requiredCreateTempBytes(s3Bytes + dbDumpBytes)
	logging.FromContext(ctx).Infow("Snapshot create temp storage estimate",
		zap.String("s3Size", formatBytes(s3Bytes)),
		zap.String("dbDumpSize", formatBytes(dbDumpBytes)),
		zap.String("required", formatBytes(required)),
	)
	return required, nil
}

// estimatedDBDumpBytes estimates the compressed dump size: the table data
// size (rows without indexes, which are rebuilt on load) divided by the
// assumed zstd compression ratio, rounded up.
func (s *SnapshotService) estimatedDBDumpBytes(ctx context.Context, cfg *config.SnapshotConfig, ratio float64) (int64, error) {
	sizer, err := s.resolveDatabaseSizer(cfg)
	if err != nil {
		return 0, fmt.Errorf("database size precheck: %w", err)
	}
	dataBytes, err := sizer.SchemaDataBytes(ctx, cfg.Database.Database)
	if err != nil {
		return 0, fmt.Errorf("database size precheck: schema %s: %w", cfg.Database.Database, err)
	}

	dumpBytes := int64(math.Ceil(float64(dataBytes) / ratio))
	logging.FromContext(ctx).Infow("Database size from table statistics",
		zap.String("schema", cfg.Database.Database),
		zap.String("dataSize", formatBytes(dataBytes)),
		zap.Float64("compressionRatio", ratio),
		zap.String("estimatedDumpSize", formatBytes(dumpBytes)),
	)
	return dumpBytes, nil
}

// RequiredRestoreTempBytes returns the temp storage a snapshot restore needs:
// the downloaded archive plus its extracted files, as declared in the ZIP
// central directory. It returns 0 when the archive is not an S3 URL, because
// a local archive cannot be sized before the pod starts.
func (s *SnapshotService) RequiredRestoreTempBytes(ctx context.Context, backupFile string) (int64, error) {
	bucket, object, err := parseS3URL(backupFile)
	if err != nil {
		return 0, nil
	}

	sizer, err := s.resolveSizer(ctx)
	if err != nil {
		return 0, fmt.Errorf("archive size precheck: %w", err)
	}
	usage, err := sizer.ArchiveUsage(ctx, bucket, object)
	if err != nil {
		return 0, fmt.Errorf("archive size precheck: %s: %w", backupFile, err)
	}

	required, err := requiredRestoreTempBytes(usage.ArchiveBytes, usage.ExtractedBytes)
	if err != nil {
		return 0, fmt.Errorf("archive size precheck: %s: %w", backupFile, err)
	}
	logging.FromContext(ctx).Infow("Snapshot archive size from S3",
		zap.String("backupFile", backupFile),
		zap.String("archiveSize", formatBytes(usage.ArchiveBytes)),
		zap.String("extractedSize", formatBytes(usage.ExtractedBytes)),
		zap.Int("files", usage.Files),
		zap.String("required", formatBytes(required)),
	)
	return required, nil
}

// listedS3Bytes sums the current-object size of the store's private and public buckets.
func (s *SnapshotService) listedS3Bytes(ctx context.Context, cfg *config.SnapshotConfig) (int64, error) {
	sizer, err := s.resolveSizer(ctx)
	if err != nil {
		return 0, fmt.Errorf("s3 size precheck: %w", err)
	}

	logger := logging.FromContext(ctx)
	buckets := make([]string, 0, 2)
	for _, bucket := range []string{cfg.S3.PrivateBucket, cfg.S3.PublicBucket} {
		if bucket != "" {
			buckets = append(buckets, bucket)
		}
	}
	if len(buckets) == 0 {
		return 0, nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type bucketUsage struct {
		bucket  string
		bytes   int64
		objects int64
		err     error
	}
	results := make(chan bucketUsage, len(buckets))
	var wg sync.WaitGroup
	for _, bucket := range buckets {
		wg.Add(1)
		go func(bucket string) {
			defer wg.Done()
			bytes, objects, err := sizer.BucketUsage(ctx, bucket)
			results <- bucketUsage{bucket: bucket, bytes: bytes, objects: objects, err: err}
			if err != nil {
				cancel()
			}
		}(bucket)
	}
	wg.Wait()
	close(results)

	var total int64
	var errs []error
	for usage := range results {
		if usage.err != nil {
			errs = append(errs, fmt.Errorf("s3 size precheck: bucket %s: %w", usage.bucket, usage.err))
			continue
		}
		total += usage.bytes
		logger.Infow("S3 bucket size from listing",
			zap.String("bucket", usage.bucket),
			zap.String("size", formatBytes(usage.bytes)),
			zap.Int64("objects", usage.objects),
		)
	}
	if err := joinSnapshotErrors(errs); err != nil {
		return 0, err
	}
	return total, nil
}

func sumObjectSizes(objects <-chan minio.ObjectInfo) (int64, int64, error) {
	var size, count int64
	for obj := range objects {
		if obj.Err != nil {
			return 0, 0, obj.Err
		}
		count++
		size += obj.Size
	}
	return size, count, nil
}

func requiredCreateTempBytes(contentBytes int64) int64 {
	// Peak on --tempdir is the downloaded content plus the zip written next
	// to it, which is at most as large as the content.
	return contentBytes * 2
}

func requiredRestoreTempBytes(archiveBytes, extractedBytes int64) (int64, error) {
	// Peak on --tempdir is the downloaded zip plus its extracted files.
	if archiveBytes < 0 || extractedBytes < 0 || archiveBytes > math.MaxInt64-extractedBytes {
		return 0, fmt.Errorf("invalid archive size %d with extracted size %d", archiveBytes, extractedBytes)
	}
	return archiveBytes + extractedBytes, nil
}

func formatBytes(n int64) string {
	if n < 0 {
		return "-" + formatBytes(-n)
	}
	const (
		ki = 1024
		mi = ki * 1024
		gi = mi * 1024
		ti = gi * 1024
	)
	switch {
	case n >= ti:
		return formatByteUnit(n, ti, "Ti")
	case n >= gi:
		return formatByteUnit(n, gi, "Gi")
	case n >= mi:
		return formatByteUnit(n, mi, "Mi")
	case n >= ki:
		return formatByteUnit(n, ki, "Ki")
	default:
		return fmt.Sprintf("%dB", n)
	}
}

func formatByteUnit(n, unit int64, suffix string) string {
	v := float64(n) / float64(unit)
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d%s", int64(v), suffix)
	}
	return fmt.Sprintf("%.1f%s", v, suffix)
}

// PrecheckResult is what the `snapshot precheck` command writes to its
// termination message, so the operator can size the temp volume of the real
// snapshot Job.
type PrecheckResult struct {
	// RequiredBytes is the temp storage the snapshot needs. 0 means it could
	// not be measured (no S3 in the snapshot, or a local restore archive).
	RequiredBytes int64 `json:"requiredBytes"`
}
