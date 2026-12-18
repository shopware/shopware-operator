package job_test

import (
	"context"
	"errors"
	"testing"

	v1 "github.com/shopware/shopware-operator/api/v1"
	"github.com/shopware/shopware-operator/internal/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

const gi = int64(1024 * 1024 * 1024)

func ephemeralVolume(name, size string) corev1.Volume {
	return corev1.Volume{
		Name: name,
		VolumeSource: corev1.VolumeSource{
			Ephemeral: &corev1.EphemeralVolumeSource{
				VolumeClaimTemplate: &corev1.PersistentVolumeClaimTemplate{
					Spec: corev1.PersistentVolumeClaimSpec{
						AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
						Resources: corev1.VolumeResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceStorage: resource.MustParse(size),
							},
						},
					},
				},
			},
		},
	}
}

func snapshotContainer(t *testing.T, j *batchv1.Job) corev1.Container {
	t.Helper()
	for _, c := range j.Spec.Template.Spec.Containers {
		if c.Name == job.CONTAINER_NAME_SNAPSHOT {
			return c
		}
	}
	t.Fatalf("container %s not found", job.CONTAINER_NAME_SNAPSHOT)
	return corev1.Container{}
}

func TestSnapshotTempSizeFromPrecheck(t *testing.T) {
	configured := resource.MustParse("100Gi")
	tests := []struct {
		name     string
		required int64
		want     string
		wantErr  string
	}{
		{name: "unknown keeps configured size", required: 0, want: "100Gi"},
		{name: "one byte rounds to 10Gi", required: 1, want: "10Gi"},
		{name: "exact step is kept", required: 10 * gi, want: "10Gi"},
		{name: "just above step rounds up", required: 10*gi + 1, want: "20Gi"},
		{name: "43.2Gi rounds to 50Gi", required: 43*gi + gi/5, want: "50Gi"},
		{name: "limit is allowed", required: 500 * gi, want: "500Gi"},
		{name: "above limit fails", required: 500*gi + 1, wantErr: "exceeds the limit of 500Gi"},
		{name: "negative fails", required: -1, wantErr: "negative size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := job.SnapshotTempSizeFromPrecheck(tt.required, configured)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.String())
		})
	}
}

func TestSnapshotTempSizeFromPrecheckLimitsConfiguredFallback(t *testing.T) {
	// A local restore measures nothing, so the configured size is used. It
	// must not get around the limit that applies to measured sizes.
	got, err := job.SnapshotTempSizeFromPrecheck(0, resource.MustParse("500Gi"))
	require.NoError(t, err)
	assert.Equal(t, "500Gi", got.String())

	_, err = job.SnapshotTempSizeFromPrecheck(0, resource.MustParse("1Ti"))
	require.ErrorContains(t, err, "configured temp storage of 1Ti exceeds the limit of 500Gi")
}

func TestConfiguredSnapshotTempSize(t *testing.T) {
	assert.Equal(t, "100Gi", func() string {
		q := job.ConfiguredSnapshotTempSize(v1.StoreSnapshotSpec{})
		return q.String()
	}())

	spec := v1.StoreSnapshotSpec{Container: v1.ContainerSpec{
		Volumes:      []corev1.Volume{ephemeralVolume("snapshot-storage", "100Gi")},
		VolumeMounts: []corev1.VolumeMount{{Name: "snapshot-storage", MountPath: "/snapshot-storage"}},
	}}
	q := job.ConfiguredSnapshotTempSize(spec)
	assert.Equal(t, "100Gi", q.String())
}

func TestSnapshotJobUsesPrecheckSizeForDefaultTempDir(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"}}
	snapshot := v1.StoreSnapshotCreate{
		ObjectMeta: metav1.ObjectMeta{Name: "test-snapshot", Namespace: "test"},
		Spec: v1.StoreSnapshotSpec{
			Path:      "s3://bucket/snapshot.zip",
			Container: v1.ContainerSpec{Image: "shopware:snapshot"},
		},
		Status: v1.StoreSnapshotStatus{TempSize: "130Gi"},
	}

	result := job.SnapshotCreateJob(store, snapshot)
	assert.Equal(t, []string{
		"create",
		"--backup-file", "s3://bucket/snapshot.zip",
		"--tempdir", "/temp",
		"--temp-size", "130Gi",
	}, snapshotContainer(t, result).Args)

	var tempdir *corev1.Volume
	for i, volume := range result.Spec.Template.Spec.Volumes {
		if volume.Name == "tempdir" {
			tempdir = &result.Spec.Template.Spec.Volumes[i]
		}
	}
	require.NotNil(t, tempdir)
	assert.Equal(t, "130Gi", tempdir.EmptyDir.SizeLimit.String())
}

func TestSnapshotJobUsesPrecheckSizeForEphemeralVolume(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"}}
	snapshot := v1.StoreSnapshotRestore{
		ObjectMeta: metav1.ObjectMeta{Name: "test-restore", Namespace: "test"},
		Spec: v1.StoreSnapshotSpec{
			Path: "s3://bucket/snapshot.zip",
			Container: v1.ContainerSpec{
				Image:        "shopware:snapshot",
				Volumes:      []corev1.Volume{ephemeralVolume("snapshot-storage", "100Gi")},
				VolumeMounts: []corev1.VolumeMount{{Name: "snapshot-storage", MountPath: "/snapshot-storage"}},
			},
		},
		Status: v1.StoreSnapshotStatus{TempSize: "260Gi"},
	}

	result := job.SnapshotRestoreJob(store, snapshot)
	assert.Equal(t, []string{
		"restore",
		"--backup-file", "s3://bucket/snapshot.zip",
		"--tempdir", "/snapshot-storage",
		"--temp-size", "260Gi",
	}, snapshotContainer(t, result).Args)

	volume := result.Spec.Template.Spec.Volumes[0]
	request := volume.Ephemeral.VolumeClaimTemplate.Spec.Resources.Requests[corev1.ResourceStorage]
	assert.Equal(t, "260Gi", request.String())

	// The CR spec must not be mutated.
	original := snapshot.Spec.Container.Volumes[0].Ephemeral.VolumeClaimTemplate.Spec.Resources.Requests[corev1.ResourceStorage]
	assert.Equal(t, "100Gi", original.String())
}

func TestSnapshotPrecheckJob(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"}}
	meta := metav1.ObjectMeta{Name: "test-restore", Namespace: "test"}
	spec := v1.StoreSnapshotSpec{
		Path: "s3://bucket/snapshot.zip",
		Container: v1.ContainerSpec{
			Image:              "shopware:snapshot",
			ServiceAccountName: "snapshot",
			Volumes: []corev1.Volume{
				ephemeralVolume("snapshot-storage", "100Gi"),
				{Name: "ca", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}},
			},
			VolumeMounts: []corev1.VolumeMount{
				{Name: "snapshot-storage", MountPath: "/snapshot-storage"},
				{Name: "ca", MountPath: "/ca"},
			},
		},
	}

	result := job.SnapshotPrecheckJob(store, meta, spec, "restore")
	assert.Equal(t, "snapshot-restore-precheck-test-restore", result.Name)
	assert.Equal(t, "snapshot", result.Spec.Template.Spec.ServiceAccountName)

	container := snapshotContainer(t, result)
	assert.Equal(t, []string{
		"precheck",
		"--backup-file", "s3://bucket/snapshot.zip",
		"--operation", "restore",
	}, container.Args)
	assert.Equal(t, []corev1.VolumeMount{{Name: "ca", MountPath: "/ca"}}, container.VolumeMounts)
	require.Len(t, result.Spec.Template.Spec.Volumes, 1)
	assert.Equal(t, "ca", result.Spec.Template.Spec.Volumes[0].Name)
}

func TestSnapshotPrecheckResult(t *testing.T) {
	precheck := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "precheck", Namespace: "test"},
		Spec: batchv1.JobSpec{Selector: &metav1.LabelSelector{
			MatchLabels: map[string]string{"job-name": "precheck"},
		}},
	}
	pod := func(name string, exitCode int32, message string) *corev1.Pod {
		return &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "test", Labels: map[string]string{"job-name": "precheck"}},
			Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{
				Name: job.CONTAINER_NAME_SNAPSHOT,
				State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: exitCode,
					Message:  message,
				}},
			}}},
		}
	}

	c := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(
		pod("failed", 1, "boom"),
		pod("succeeded", 0, `{"requiredBytes":1234}`),
	).Build()
	result, err := job.SnapshotPrecheckResult(context.Background(), c, precheck)
	require.NoError(t, err)
	assert.Equal(t, int64(1234), result.RequiredBytes)

	c = fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(pod("bad", 0, "not json")).Build()
	_, err = job.SnapshotPrecheckResult(context.Background(), c, precheck)
	require.ErrorContains(t, err, "parse precheck result")
	assert.ErrorIs(t, err, job.ErrInvalidPrecheckResult)

	c = fake.NewClientBuilder().WithScheme(scheme.Scheme).Build()
	_, err = job.SnapshotPrecheckResult(context.Background(), c, precheck)
	// The Pod cache can lag behind the Job's status: retryable, not invalid.
	require.ErrorContains(t, err, "no succeeded precheck container found yet")
	assert.NotErrorIs(t, err, job.ErrInvalidPrecheckResult)

	// A failure to list pods is a retrieval error, not an invalid result.
	listErr := errors.New("the server is currently unable to handle the request")
	c = fake.NewClientBuilder().WithScheme(scheme.Scheme).
		WithObjects(pod("succeeded", 0, `{"requiredBytes":1234}`)).
		WithInterceptorFuncs(interceptor.Funcs{
			List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
				return listErr
			},
		}).Build()
	_, err = job.SnapshotPrecheckResult(context.Background(), c, precheck)
	require.ErrorIs(t, err, listErr)
	assert.NotErrorIs(t, err, job.ErrInvalidPrecheckResult)
}

func TestSnapshotPrecheckJobKeepsUnrelatedEphemeralVolumes(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"}}
	meta := metav1.ObjectMeta{Name: "test-snapshot", Namespace: "test"}
	spec := v1.StoreSnapshotSpec{
		Path: "s3://bucket/snapshot.zip",
		Container: v1.ContainerSpec{
			Image: "shopware:snapshot",
			Volumes: []corev1.Volume{
				ephemeralVolume("sidecar-scratch", "10Gi"),
				ephemeralVolume("snapshot-storage", "100Gi"),
			},
			VolumeMounts: []corev1.VolumeMount{
				{Name: "snapshot-storage", MountPath: "/snapshot-storage"},
			},
			ExtraContainers: []corev1.Container{{
				Name: "sidecar",
				VolumeMounts: []corev1.VolumeMount{
					{Name: "sidecar-scratch", MountPath: "/scratch"},
					{Name: "snapshot-storage", MountPath: "/snapshot-storage"},
				},
			}},
			InitContainers: []corev1.Container{{
				Name:         "prepare",
				VolumeMounts: []corev1.VolumeMount{{Name: "snapshot-storage", MountPath: "/snapshot-storage"}},
			}},
		},
	}

	result := job.SnapshotPrecheckJob(store, meta, spec, "create")
	podSpec := result.Spec.Template.Spec

	require.Len(t, podSpec.Volumes, 1)
	assert.Equal(t, "sidecar-scratch", podSpec.Volumes[0].Name)

	// Every mount in every container must reference a volume of the pod.
	volumes := map[string]struct{}{}
	for _, volume := range podSpec.Volumes {
		volumes[volume.Name] = struct{}{}
	}
	for _, c := range append(append([]corev1.Container{}, podSpec.InitContainers...), podSpec.Containers...) {
		for _, mount := range c.VolumeMounts {
			assert.Contains(t, volumes, mount.Name, "container %s mounts missing volume %s", c.Name, mount.Name)
		}
	}

	for _, c := range podSpec.Containers {
		if c.Name == "sidecar" {
			assert.Equal(t, []corev1.VolumeMount{{Name: "sidecar-scratch", MountPath: "/scratch"}}, c.VolumeMounts)
		}
	}
	assert.Empty(t, snapshotContainer(t, result).VolumeMounts)

	// The CR spec must not be changed.
	assert.Len(t, spec.Container.Volumes, 2)
	assert.Len(t, spec.Container.ExtraContainers[0].VolumeMounts, 2)
	assert.Len(t, spec.Container.InitContainers[0].VolumeMounts, 1)
}

func TestSnapshotPrecheckJobMountsDatabaseTLS(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"}}
	store.Spec.Database.TLS.SecretName = "db-tls"
	meta := metav1.ObjectMeta{Name: "test-snapshot", Namespace: "test"}
	spec := v1.StoreSnapshotSpec{
		Path:      "s3://bucket/snapshot.zip",
		Container: v1.ContainerSpec{Image: "shopware:snapshot"},
	}

	result := job.SnapshotPrecheckJob(store, meta, spec, "create")

	assert.Equal(t, store.GetDatabaseTLSVolumes(), result.Spec.Template.Spec.Volumes)
	assert.Equal(t, store.GetDatabaseTLSVolumeMounts(), snapshotContainer(t, result).VolumeMounts)
	assert.Empty(t, spec.Container.Volumes, "CR spec must not be changed")
}
