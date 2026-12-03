package snapshot

import (
	"context"
	"fmt"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/shopware/shopware-operator/internal/config"
	"github.com/shopware/shopware-operator/internal/logging"
	"go.uber.org/zap"
)

// BucketSizer reports S3 sizes: the current-object size of a bucket (live keys
// only) and the size of a single object.
type BucketSizer interface {
	BucketUsage(ctx context.Context, bucket string) (bytes int64, objects int64, err error)
	ObjectSize(ctx context.Context, bucket, object string) (int64, error)
}

type minioBucketSizer struct {
	client *minio.Client
}

func (m minioBucketSizer) BucketUsage(ctx context.Context, bucket string) (int64, int64, error) {
	return sumObjectSizes(m.client.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Recursive: true,
	}))
}

func (m minioBucketSizer) ObjectSize(ctx context.Context, bucket, object string) (int64, error) {
	info, err := m.client.StatObject(ctx, bucket, object, minio.StatObjectOptions{})
	if err != nil {
		return 0, err
	}
	return info.Size, nil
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
	if !snapshotCtx.IncludeS3 {
		return nil
	}
	if snapshotCtx.TempSizeBytes <= 0 {
		return fmt.Errorf("s3 size precheck: temp size must be positive")
	}

	total, err := s.listedS3Bytes(ctx, cfg)
	if err != nil {
		return err
	}

	required := requiredTempBytes(total)
	logging.FromContext(ctx).Infow("Snapshot temp storage precheck",
		zap.String("s3Size", formatBytes(total)),
		zap.String("required", formatBytes(required)),
		zap.String("tempSize", formatBytes(snapshotCtx.TempSizeBytes)),
	)
	if required > snapshotCtx.TempSizeBytes {
		return fmt.Errorf("%w: listed %s (S3 current objects + archive) exceeds temp size %s",
			ErrInsufficientTempSpace, formatBytes(required), formatBytes(snapshotCtx.TempSizeBytes))
	}
	return nil
}

// RequiredCreateTempBytes returns the temp storage a snapshot create needs:
// the listed size of the store buckets plus the archive written next to them.
// It returns 0 when S3 is not part of the snapshot.
func (s *SnapshotService) RequiredCreateTempBytes(ctx context.Context, cfg *config.SnapshotConfig, includeS3 bool) (int64, error) {
	if !includeS3 {
		return 0, nil
	}
	total, err := s.listedS3Bytes(ctx, cfg)
	if err != nil {
		return 0, err
	}
	return requiredTempBytes(total), nil
}

// RequiredRestoreTempBytes returns the temp storage a snapshot restore needs:
// the archive plus its extracted content. It returns 0 when the archive is not
// an S3 URL, because a local archive cannot be sized before the pod starts.
func (s *SnapshotService) RequiredRestoreTempBytes(ctx context.Context, backupFile string) (int64, error) {
	bucket, object, err := parseS3URL(backupFile)
	if err != nil {
		return 0, nil
	}

	sizer, err := s.resolveSizer(ctx)
	if err != nil {
		return 0, fmt.Errorf("archive size precheck: %w", err)
	}
	size, err := sizer.ObjectSize(ctx, bucket, object)
	if err != nil {
		return 0, fmt.Errorf("archive size precheck: %s: %w", backupFile, err)
	}

	logging.FromContext(ctx).Infow("Snapshot archive size from S3",
		zap.String("backupFile", backupFile),
		zap.String("archiveSize", formatBytes(size)),
	)
	return requiredTempBytes(size), nil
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

func requiredTempBytes(s3Bytes int64) int64 {
	// Peak on --tempdir is extracted objects plus the zip written next to them.
	return s3Bytes * 2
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
