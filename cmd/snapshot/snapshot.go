package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/shopware/shopware-operator/internal/config"
	"github.com/shopware/shopware-operator/internal/logging"
	"github.com/shopware/shopware-operator/internal/snapshot"
	"github.com/shopware/shopware-operator/internal/util"
	"github.com/urfave/cli/v3"
	"go.uber.org/zap"
	"k8s.io/apimachinery/pkg/api/resource"
)

var (
	version    = "dev"
	commit     = "none"
	date       = "unknown"
	backupFile = fmt.Sprintf("shopware-snapshot-%s.zip", time.Now().Format("2006-01-02-15-04-05"))
	tempDir    = os.TempDir()
	includeDB  = true
	includeS3  = true
	tempSize   = "100Gi"
	labels     []string

	dbCompressionRatio = snapshot.DefaultDBCompressionRatio

	precheckOperation  = "create"
	precheckResultFile = "/dev/termination-log"
)

// Write errors into this file: /dev/termination-log when running in k8s
// Termination Message
// Kubernetes supports writing to /dev/termination-log inside the container.
// Whatever is written there ends up in the Pod status under .status.containerStatuses[].state.terminated.message.
// Your operator can grab this message once the Pod is done.
// This is a neat way to get a short result string directly without extra objects.
func main() {
	ctx := context.Background()
	cfg, err := config.LoadSnapshotConfig(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(11)
	}

	logger := logging.NewLogger(cfg.LogLevel, cfg.LogFormat).
		With(zap.String("service", "shopware-snapshot")).
		With(zap.String("operator_version", version)).
		With(zap.String("operator_date", date)).
		With(zap.String("operator_commit", commit))

	ctx = logging.WithLogger(ctx, logger)
	logger.Debugw("Configuration loaded", zap.Any("config", cfg))

	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "tempdir",
				Value:       tempDir,
				Usage:       "Directory for a temporary snapshot",
				Destination: &tempDir,
			},
			&cli.StringFlag{
				Name:        "backup-file",
				Value:       backupFile,
				Usage:       "File for the snapshot, or s3 URL",
				Destination: &backupFile,
			},
			&cli.BoolFlag{
				Name:        "include-db",
				Usage:       "Include database backup",
				Value:       true,
				Destination: &includeDB,
			},
			&cli.BoolFlag{
				Name:        "include-s3",
				Usage:       "Include S3 backup",
				Value:       true,
				Destination: &includeS3,
			},
			&cli.StringFlag{
				Name:        "temp-size",
				Value:       tempSize,
				Usage:       "Allocated temp volume size compared against listed S3 object size (K8s format, default 100Gi)",
				Destination: &tempSize,
			},
			&cli.FloatFlag{
				Name:        "db-compression-ratio",
				Value:       dbCompressionRatio,
				Usage:       "Assumed compression ratio of the database dump, used to estimate its size from the table data size (1 = no compression)",
				Destination: &dbCompressionRatio,
			},
			&cli.StringSliceFlag{
				Name:        "label",
				Usage:       "Labels to attach to the snapshot (format: key=value)",
				Destination: &labels,
			},
		},
		Name:  "snapshot",
		Usage: "creates an snapshot for a given shopware store",
		Commands: []*cli.Command{
			{
				Name:  "create",
				Usage: "Create a snapshot",
				Action: func(ctx context.Context, c *cli.Command) error {
					snapshotDir, err := os.MkdirTemp(tempDir, "snapshot-")
					if err != nil {
						logger.Errorw("TempDir creation failed", zap.Error(err))
						exitOnFatalSnapshotError(logger, err)
						os.Exit(14)
					}
					defer cleanupSnapshotTempDir(logger, snapshotDir)

					var tempMeta any
					err = json.Unmarshal([]byte(cfg.MetaStoreJson), &tempMeta)
					if err != nil {
						logger.Warnw("MetaStoreJson unmarshal failed, skip metadata creation", zap.Error(err))
					}
					b, err := json.MarshalIndent(tempMeta, "", "  ")
					if err != nil {
						logger.Warnw("MetaStoreJson parsing failed, skip metadata creation", zap.Error(err))
					}
					err = os.WriteFile(fmt.Sprintf("%s/metadata.json", snapshotDir), b, 0644)
					if err != nil {
						logger.Warnw("Write metadata.json failed, skip metadata creation", zap.Error(err))
					}

					snapshotService := snapshot.NewSnapshotService(cfg, nil)

					parsedLabels := make(map[string]string)
					for _, label := range labels {
						parts := strings.SplitN(label, "=", 2)
						if len(parts) != 2 {
							logger.Warnw("Invalid label format, skipping", zap.String("label", label))
							continue
						}
						if parts[1] == "" {
							continue
						}
						parsedLabels[util.NormalizeSnapshotLabelKey(parts[0])] = parts[1]
					}

					logger.Infow("Starting snapshot create process",
						zap.String("backupFile", backupFile),
						zap.String("temp", snapshotDir),
						zap.Bool("includeDB", includeDB),
						zap.Bool("includeS3", includeS3),
						zap.Any("labels", parsedLabels),
					)

					tempSizeBytes, err := parseTempSize(tempSize)
					if err != nil {
						return err
					}

					now := time.Now()
					if err := snapshotService.CreateBackup(ctx, cfg, &snapshot.SnapshotContext{
						BackupFile:         backupFile,
						TempArchiveDir:     snapshotDir,
						IncludeDB:          includeDB,
						IncludeS3:          includeS3,
						TempSizeBytes:      tempSizeBytes,
						DBCompressionRatio: dbCompressionRatio,
						Labels:             parsedLabels,
					}); err != nil {
						logger.Errorw("Backup failed", zap.Error(err))
						return fmt.Errorf("backup failed: %w", err)
					}

					logger.Infow("Backup completed successfully",
						zap.Duration("duration", time.Since(now)),
					)

					return nil
				},
			},
			{
				Name:  "precheck",
				Usage: "Measure the temp storage a snapshot create or restore needs and write it to the result file",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "operation",
						Value:       precheckOperation,
						Usage:       "Snapshot operation to size: create or restore",
						Destination: &precheckOperation,
					},
					&cli.StringFlag{
						Name:        "result-file",
						Value:       precheckResultFile,
						Usage:       "File the JSON result is written to (the container termination message in k8s)",
						Destination: &precheckResultFile,
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					snapshotService := snapshot.NewSnapshotService(cfg, nil)

					var (
						required int64
						err      error
					)
					switch precheckOperation {
					case util.SnapshotSubCommandCreate:
						required, err = snapshotService.RequiredCreateTempBytes(ctx, cfg, &snapshot.SnapshotContext{
							IncludeDB:          includeDB,
							IncludeS3:          includeS3,
							DBCompressionRatio: dbCompressionRatio,
						})
					case util.SnapshotSubCommandRestore:
						required, err = snapshotService.RequiredRestoreTempBytes(ctx, backupFile)
					default:
						return fmt.Errorf("invalid --operation %q: must be %s or %s",
							precheckOperation, util.SnapshotSubCommandCreate, util.SnapshotSubCommandRestore)
					}
					if err != nil {
						logger.Errorw("Snapshot precheck failed", zap.Error(err))
						return fmt.Errorf("snapshot precheck failed: %w", err)
					}

					b, err := json.Marshal(snapshot.PrecheckResult{RequiredBytes: required})
					if err != nil {
						return fmt.Errorf("marshal precheck result: %w", err)
					}
					if err := os.WriteFile(precheckResultFile, b, 0644); err != nil {
						return fmt.Errorf("write precheck result: %w", err)
					}

					logger.Infow("Snapshot precheck completed",
						zap.String("operation", precheckOperation),
						zap.String("backupFile", backupFile),
						zap.Int64("requiredBytes", required),
					)
					return nil
				},
			},
			{
				Name:  "restore",
				Usage: "Restore a snapshot",
				Action: func(ctx context.Context, c *cli.Command) error {
					snapshotTempDir, err := os.MkdirTemp(tempDir, "snapshot-")
					if err != nil {
						logger.Errorw("TempDir creation failed", zap.Error(err))
						exitOnFatalSnapshotError(logger, err)
						os.Exit(14)
					}
					defer cleanupSnapshotTempDir(logger, snapshotTempDir)

					var tempMeta any
					if err := json.Unmarshal([]byte(cfg.MetaStoreJson), &tempMeta); err != nil {
						logger.Warnw("MetaStoreJson unmarshaling failed", zap.Error(err))
					}
					b, err := json.MarshalIndent(tempMeta, "", "  ")
					if err != nil {
						logger.Warnw("MetaStoreJson parsing failed, skip metadata creation", zap.Error(err))
					}
					err = os.WriteFile(fmt.Sprintf("%s/metadata.json", snapshotTempDir), b, 0644)
					if err != nil {
						logger.Warnw("Write metadata.json failed, skip metadata creation", zap.Error(err))
					}

					tempSizeBytes, err := parseTempSize(tempSize)
					if err != nil {
						return err
					}

					snapshotService := snapshot.NewSnapshotService(cfg, nil)
					logger.Infow("Starting snapshot restore process",
						zap.String("backupFile", backupFile),
						zap.String("temp", snapshotTempDir),
						zap.Bool("includeDB", includeDB),
						zap.Bool("includeS3", includeS3),
						zap.Int64("tempSizeBytes", tempSizeBytes),
					)

					now := time.Now()
					if err := snapshotService.RestoreBackup(ctx, cfg, &snapshot.SnapshotContext{
						BackupFile:     backupFile,
						TempArchiveDir: snapshotTempDir,
						IncludeDB:      includeDB,
						IncludeS3:      includeS3,
						TempSizeBytes:  tempSizeBytes,
					}); err != nil {
						logger.Errorw("Restore failed", zap.Error(err))
						return fmt.Errorf("restore failed: %w", err)
					}

					logger.Infow("Backup restore successfully",
						zap.Duration("duration", time.Since(now)),
					)
					return nil
				},
			},
		},
	}

	if err := cmd.Run(ctx, os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error running command: %v\n", err)
		exitOnFatalSnapshotError(logger, err)
		os.Exit(1)
	}
}

func cleanupSnapshotTempDir(logger *zap.SugaredLogger, dir string) {
	// The Job's ephemeral PVC is deleted with the pod. Recursively removing
	// hundreds of thousands of objects delays process exit, so the CR stays
	// running and Argo never sees status.state == succeeded.
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		logger.Infow("Skipping snapshot temp dir cleanup; volume is torn down with the pod",
			zap.String("dir", dir),
		)
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		logger.Warnw("failed to clean snapshot temp dir", zap.String("dir", dir), zap.Error(err))
	}
}

func parseTempSize(value string) (int64, error) {
	qty, err := resource.ParseQuantity(value)
	if err != nil {
		return 0, fmt.Errorf("invalid --temp-size %q: %w", value, err)
	}
	if qty.Sign() <= 0 || qty.Cmp(*resource.NewQuantity(1<<63-1, resource.DecimalSI)) > 0 {
		return 0, fmt.Errorf("invalid --temp-size %q: must be a positive quantity within int64 range", value)
	}
	return qty.Value(), nil
}

func exitOnFatalSnapshotError(logger *zap.SugaredLogger, err error) {
	if !snapshot.IsNoSpaceError(err) {
		return
	}
	logger.Errorw("No space left on device, failing without retry",
		zap.Error(err),
		zap.Int("exitCode", snapshot.ExitCodeNoSpace),
	)
	os.Exit(snapshot.ExitCodeNoSpace)
}
