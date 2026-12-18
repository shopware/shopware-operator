package snapshot

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/shopware/shopware-operator/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubSizer struct {
	usage map[string]struct {
		bytes   int64
		objects int64
	}
	archives map[string]ArchiveUsage
	err      error
}

func (s *stubSizer) BucketUsage(_ context.Context, bucket string) (int64, int64, error) {
	if s.err != nil {
		return 0, 0, s.err
	}
	u := s.usage[bucket]
	return u.bytes, u.objects, nil
}

func (s *stubSizer) ArchiveUsage(_ context.Context, bucket, object string) (ArchiveUsage, error) {
	if s.err != nil {
		return ArchiveUsage{}, s.err
	}
	return s.archives[bucket+"/"+object], nil
}

func TestRequiredCreateTempBytesFormula(t *testing.T) {
	assert.Equal(t, int64(200), requiredCreateTempBytes(100))
}

func TestRequiredRestoreTempBytesFormula(t *testing.T) {
	required, err := requiredRestoreTempBytes(5, 50)
	require.NoError(t, err)
	assert.Equal(t, int64(55), required)

	_, err = requiredRestoreTempBytes(math.MaxInt64, 1)
	require.ErrorContains(t, err, "invalid archive size")
	_, err = requiredRestoreTempBytes(-1, 1)
	require.ErrorContains(t, err, "invalid archive size")
}

func TestFormatBytes(t *testing.T) {
	assert.Equal(t, "0B", formatBytes(0))
	assert.Equal(t, "100B", formatBytes(100))
	assert.Equal(t, "1Ki", formatBytes(1024))
	assert.Equal(t, "1.5Ki", formatBytes(1536))
	assert.Equal(t, "100Gi", formatBytes(100*1024*1024*1024))
	assert.Equal(t, "200Gi", formatBytes(200*1024*1024*1024))
	assert.Equal(t, "95.2Gi", formatBytes(102211734557))
	assert.Equal(t, "190.4Gi", formatBytes(204423469114))
}

func TestSumObjectSizes(t *testing.T) {
	ch := make(chan minio.ObjectInfo, 3)
	ch <- minio.ObjectInfo{Key: "a", Size: 10}
	ch <- minio.ObjectInfo{Key: "dir/", Size: 0}
	ch <- minio.ObjectInfo{Key: "b", Size: 25}
	close(ch)

	size, count, err := sumObjectSizes(ch)
	require.NoError(t, err)
	assert.Equal(t, int64(35), size)
	assert.Equal(t, int64(3), count)
}

func TestSumObjectSizesError(t *testing.T) {
	ch := make(chan minio.ObjectInfo, 2)
	ch <- minio.ObjectInfo{Key: "a", Size: 10}
	ch <- minio.ObjectInfo{Err: fmt.Errorf("list failed")}
	close(ch)

	_, _, err := sumObjectSizes(ch)
	require.EqualError(t, err, "list failed")
}

func TestPrecheckTempStorageSkipsWhenS3Disabled(t *testing.T) {
	svc := NewSnapshotService(&config.SnapshotConfig{}, nil)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     false,
		TempSizeBytes: 1,
	})
	assert.NoError(t, err)
}

func TestPrecheckTempStorageFits(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv", PublicBucket: "pub"},
		},
		&stubSizer{
			usage: map[string]struct {
				bytes   int64
				objects int64
			}{
				"priv": {bytes: 30, objects: 3},
				"pub":  {bytes: 20, objects: 2},
			},
		},
	)
	svc.WithDatabaseSizer(&stubDBSizer{bytes: 0})
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		IncludeDB:     true,
		TempSizeBytes: 100,
	})
	require.NoError(t, err)
}

func TestPrecheckTempStorageCountsDatabaseDump(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3:       config.S3Config{PrivateBucket: "priv"},
			Database: config.DatabaseConfig{Database: "shopware"},
		},
		&stubSizer{usage: map[string]struct {
			bytes   int64
			objects int64
		}{"priv": {bytes: 40, objects: 1}}},
	).WithDatabaseSizer(&stubDBSizer{bytes: 30})

	// 2 × (40 S3 + 30/3 dump) = 100 fits exactly; 99 does not.
	ctx := &SnapshotContext{IncludeS3: true, IncludeDB: true, TempSizeBytes: 100}
	require.NoError(t, svc.precheckTempStorage(context.Background(), svc.config, ctx))

	ctx.TempSizeBytes = 99
	err := svc.precheckTempStorage(context.Background(), svc.config, ctx)
	require.ErrorIs(t, err, ErrInsufficientTempSpace)
}

func TestPrecheckTempStorageInsufficient(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv", PublicBucket: "pub"},
		},
		&stubSizer{
			usage: map[string]struct {
				bytes   int64
				objects int64
			}{
				"priv": {bytes: 50, objects: 1},
				"pub":  {bytes: 50, objects: 1},
			},
		},
	)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		TempSizeBytes: 100,
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInsufficientTempSpace)
	assert.True(t, IsNoSpaceError(err))
}

func TestPrecheckTempStorageEmptyBuckets(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv"},
		},
		&stubSizer{usage: map[string]struct {
			bytes   int64
			objects int64
		}{}},
	)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		TempSizeBytes: 100,
	})
	assert.NoError(t, err)
}

func TestPrecheckTempStorageListError(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv"},
		},
		&stubSizer{err: fmt.Errorf("access denied")},
	)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		TempSizeBytes: 100,
	})
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrInsufficientTempSpace)
	assert.Contains(t, err.Error(), "access denied")
}

type cancelOnOtherBucketSizer struct {
	failBucket string
	failErr    error
}

func (s *cancelOnOtherBucketSizer) ArchiveUsage(context.Context, string, string) (ArchiveUsage, error) {
	return ArchiveUsage{}, nil
}

func (s *cancelOnOtherBucketSizer) BucketUsage(ctx context.Context, bucket string) (int64, int64, error) {
	if bucket == s.failBucket {
		return 0, 0, s.failErr
	}
	<-ctx.Done()
	return 0, 0, ctx.Err()
}

func TestPrecheckTempStorageKeepsListingErrorOverCancel(t *testing.T) {
	denied := fmt.Errorf("AccessDenied")
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv", PublicBucket: "pub"},
		},
		&cancelOnOtherBucketSizer{failBucket: "priv", failErr: denied},
	)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		TempSizeBytes: 100,
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, denied)
	assert.NotErrorIs(t, err, context.Canceled)
	assert.Contains(t, err.Error(), "priv")
}

func TestPrecheckTempStorageRunsForMinIOEndpoint(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{
			S3: config.S3Config{PrivateBucket: "priv", Endpoint: "minio.minio.svc:9000"},
		},
		&stubSizer{
			usage: map[string]struct {
				bytes   int64
				objects int64
			}{
				"priv": {bytes: 10, objects: 1},
			},
		},
	)
	err := svc.precheckTempStorage(context.Background(), svc.config, &SnapshotContext{
		IncludeS3:     true,
		TempSizeBytes: 100,
	})
	require.NoError(t, err)
}

func TestIsNoSpaceErrorDetectsInsufficientTempSpace(t *testing.T) {
	err := fmt.Errorf("precheck: %w", ErrInsufficientTempSpace)
	assert.True(t, IsNoSpaceError(err))
}

type stubDBSizer struct {
	bytes  int64
	err    error
	called bool
	schema string
}

func (s *stubDBSizer) SchemaDataBytes(_ context.Context, schema string) (int64, error) {
	s.called = true
	s.schema = schema
	return s.bytes, s.err
}

func TestRequiredCreateTempBytes(t *testing.T) {
	tests := []struct {
		name      string
		includeS3 bool
		includeDB bool
		ratio     float64
		want      int64
	}{
		{name: "nothing included", want: 0},
		{name: "s3 only", includeS3: true, want: 2 * 50},
		{name: "db only with default ratio", includeDB: true, want: 2 * 10},
		{name: "s3 and db", includeS3: true, includeDB: true, want: 2 * (50 + 10)},
		{name: "ratio 1 gives no compression credit", includeDB: true, ratio: 1, want: 2 * 30},
		{name: "dump estimate rounds up", includeDB: true, ratio: 4, want: 2 * 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbSizer := &stubDBSizer{bytes: 30}
			svc := NewSnapshotService(
				&config.SnapshotConfig{
					S3:       config.S3Config{PrivateBucket: "priv", PublicBucket: "pub"},
					Database: config.DatabaseConfig{Database: "shopware"},
				},
				&stubSizer{
					usage: map[string]struct {
						bytes   int64
						objects int64
					}{
						"priv": {bytes: 30, objects: 3},
						"pub":  {bytes: 20, objects: 2},
					},
				},
			).WithDatabaseSizer(dbSizer)

			required, err := svc.RequiredCreateTempBytes(context.Background(), svc.config, &SnapshotContext{
				IncludeS3:          tt.includeS3,
				IncludeDB:          tt.includeDB,
				DBCompressionRatio: tt.ratio,
			})
			require.NoError(t, err)
			assert.Equal(t, tt.want, required)
			assert.Equal(t, tt.includeDB, dbSizer.called, "database queried only when included")
			if tt.includeDB {
				assert.Equal(t, "shopware", dbSizer.schema)
			}
		})
	}
}

func TestRequiredCreateTempBytesDatabaseError(t *testing.T) {
	svc := NewSnapshotService(
		&config.SnapshotConfig{Database: config.DatabaseConfig{Database: "shopware"}},
		&stubSizer{},
	).WithDatabaseSizer(&stubDBSizer{err: fmt.Errorf("access denied")})

	_, err := svc.RequiredCreateTempBytes(context.Background(), svc.config, &SnapshotContext{
		IncludeS3: true,
		IncludeDB: true,
	})
	require.ErrorContains(t, err, "database size precheck: schema shopware: access denied")
}

func TestRequiredCreateTempBytesInvalidRatio(t *testing.T) {
	svc := NewSnapshotService(&config.SnapshotConfig{}, &stubSizer{}).WithDatabaseSizer(&stubDBSizer{})

	_, err := svc.RequiredCreateTempBytes(context.Background(), svc.config, &SnapshotContext{
		IncludeDB:          true,
		DBCompressionRatio: -1,
	})
	require.ErrorContains(t, err, "invalid database compression ratio")
}

func TestRequiredRestoreTempBytes(t *testing.T) {
	svc := NewSnapshotService(&config.SnapshotConfig{}, &stubSizer{
		archives: map[string]ArchiveUsage{"backups/store/snapshot.zip": {
			ArchiveBytes: 5 * gi, ExtractedBytes: 50 * gi, Files: 3,
		}},
	})

	// A 5Gi archive that expands to 50Gi needs 55Gi, not 2 x 5Gi.
	required, err := svc.RequiredRestoreTempBytes(context.Background(), "s3://backups/store/snapshot.zip")
	require.NoError(t, err)
	assert.Equal(t, 55*gi, required)
}

func TestRequiredRestoreTempBytesLocalArchive(t *testing.T) {
	svc := NewSnapshotService(&config.SnapshotConfig{}, &stubSizer{err: fmt.Errorf("must not be called")})

	required, err := svc.RequiredRestoreTempBytes(context.Background(), "/backups/snapshot.zip")
	require.NoError(t, err)
	assert.Equal(t, int64(0), required)
}

func TestRequiredRestoreTempBytesStatError(t *testing.T) {
	svc := NewSnapshotService(&config.SnapshotConfig{}, &stubSizer{err: fmt.Errorf("not found")})

	_, err := svc.RequiredRestoreTempBytes(context.Background(), "s3://backups/snapshot.zip")
	require.ErrorContains(t, err, "not found")
}
