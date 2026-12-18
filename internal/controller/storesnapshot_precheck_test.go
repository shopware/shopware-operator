package controller

import (
	"context"
	"errors"
	"fmt"
	"testing"

	shopv1 "github.com/shopware/shopware-operator/api/v1"
	"github.com/shopware/shopware-operator/internal/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

const testGi = int64(1024 * 1024 * 1024)

func precheckTestSetup(t *testing.T) (*StoreSnapshotBaseReconciler, client.Client, shopv1.Store, *shopv1.StoreSnapshotCreate) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, shopv1.AddToScheme(scheme))

	store := shopv1.Store{ObjectMeta: metav1.ObjectMeta{Name: "store", Namespace: cleanupTestNamespace}}
	snap := &shopv1.StoreSnapshotCreate{
		ObjectMeta: metav1.ObjectMeta{Name: "snap", Namespace: cleanupTestNamespace, UID: "snap-uid"},
		Spec: shopv1.StoreSnapshotSpec{
			StoreNameRef: "store",
			Path:         "s3://backups/snap.zip",
			Container:    shopv1.ContainerSpec{Image: "shopware:snapshot"},
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(snap).Build()
	r := &StoreSnapshotBaseReconciler{
		Client:   cl,
		Scheme:   scheme,
		Recorder: record.NewFakeRecorder(10),
		Logger:   zap.NewNop().Sugar(),
	}
	return r, cl, store, snap
}

// finishPrecheck marks the precheck Job as succeeded with the given result,
// as the Job controller and kubelet would.
func finishPrecheck(t *testing.T, ctx context.Context, cl client.Client, store shopv1.Store, snap *shopv1.StoreSnapshotCreate, requiredBytes int64) {
	t.Helper()
	precheck, err := job.GetSnapshotPrecheckJob(ctx, cl, store, snap.ObjectMeta, snap.Spec, "create")
	require.NoError(t, err)

	precheck.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"job-name": precheck.Name}}
	require.NoError(t, cl.Update(ctx, precheck))
	precheck.Status.Succeeded = 1
	require.NoError(t, cl.Status().Update(ctx, precheck))

	require.NoError(t, cl.Create(ctx, &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      precheck.Name + "-pod",
			Namespace: precheck.Namespace,
			Labels:    map[string]string{"job-name": precheck.Name},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodSucceeded,
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: job.CONTAINER_NAME_SNAPSHOT,
				State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 0,
					Reason:   "Completed",
					Message:  fmt.Sprintf(`{"requiredBytes":%d}`, requiredBytes),
				}},
			}},
		},
	}))
}

func TestReconcilePrecheckSizesTempVolume(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.Empty(t, snap.Status.TempSize)

	var jobs batchv1.JobList
	require.NoError(t, cl.List(ctx, &jobs))
	require.Len(t, jobs.Items, 1)
	assert.Equal(t, "snapshot-create-precheck-snap", jobs.Items[0].Name)

	finishPrecheck(t, ctx, cl, store, snap, 123*testGi+1)

	done, err = r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, "130Gi", snap.Status.TempSize)

	snapshotJob := job.SnapshotCreateJob(store, *snap)
	assert.Contains(t, snapshotJob.Spec.Template.Spec.Containers[0].Args, "130Gi")
}

func TestReconcilePrecheckFallsBackToDefaultWhenNothingMeasured(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 0)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, job.DEFAULT_TEMP_SIZE, snap.Status.TempSize)
}

func TestReconcilePrecheckFailsAboveLimit(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 501*testGi)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Contains(t, snap.Status.Message, "exceeds the limit of 500Gi")
	assert.Empty(t, snap.Status.TempSize)
}

func TestReconcilePrecheckRequeuesOnTransientResultError(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 10*testGi)

	// The first pod list (job state) succeeds, the second (reading the
	// result) times out, as a throttled or overloaded API server would.
	listErr := errors.New("context deadline exceeded")
	podLists := 0
	r.Client = interceptor.NewClient(cl.(client.WithWatch), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if _, ok := list.(*corev1.PodList); ok {
				podLists++
				if podLists == 2 {
					return listErr
				}
			}
			return c.List(ctx, list, opts...)
		},
	})

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.ErrorIs(t, err, listErr)
	assert.False(t, done)
	assert.NotEqual(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Empty(t, snap.Status.TempSize)

	// The next reconcile reads the result and sizes the volume.
	done, err = r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, "10Gi", snap.Status.TempSize)
}

func TestReconcilePrecheckRequeuesWhenSucceededPodNotVisibleYet(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 10*testGi)

	// The Job reports success, but the result read sees no terminated
	// container yet, as a lagging Pod cache would.
	podLists := 0
	r.Client = interceptor.NewClient(cl.(client.WithWatch), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if err := c.List(ctx, list, opts...); err != nil {
				return err
			}
			if pods, ok := list.(*corev1.PodList); ok {
				podLists++
				if podLists == 2 {
					pods.Items = nil
				}
			}
			return nil
		},
	})

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.ErrorContains(t, err, "no succeeded precheck container found yet")
	assert.False(t, done)
	assert.NotEqual(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Empty(t, snap.Status.TempSize)

	// Once the Pod cache catches up, the next reconcile sizes the volume.
	done, err = r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, "10Gi", snap.Status.TempSize)
}

func TestReconcilePrecheckFailsOnMalformedResult(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 0)

	var pod corev1.Pod
	require.NoError(t, cl.Get(ctx, client.ObjectKey{Namespace: cleanupTestNamespace, Name: "snapshot-create-precheck-snap-pod"}, &pod))
	pod.Status.ContainerStatuses[0].State.Terminated.Message = "not json"
	require.NoError(t, cl.Status().Update(ctx, &pod))

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Contains(t, snap.Status.Message, "returned no usable result")
}

func TestReconcilePrecheckFailsWhenConfiguredFallbackExceedsLimit(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)
	// A local restore archive cannot be measured, so the precheck reports 0
	// and the configured 1Ti ephemeral volume would be used as is.
	snap.Spec.Container.Volumes = []corev1.Volume{{
		Name: "snapshot-storage",
		VolumeSource: corev1.VolumeSource{Ephemeral: &corev1.EphemeralVolumeSource{
			VolumeClaimTemplate: &corev1.PersistentVolumeClaimTemplate{
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{
						corev1.ResourceStorage: resource.MustParse("1Ti"),
					}},
				},
			},
		}},
	}}
	snap.Spec.Container.VolumeMounts = []corev1.VolumeMount{{Name: "snapshot-storage", MountPath: "/snapshot-storage"}}

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	finishPrecheck(t, ctx, cl, store, snap, 0)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Contains(t, snap.Status.Message, "configured temp storage of 1Ti exceeds the limit of 500Gi")
	assert.Empty(t, snap.Status.TempSize)
}

// failPrecheckPod adds a failed precheck pod, optionally marking the Job as
// failed the way the Job controller does once its retries are used up.
func failPrecheckPod(t *testing.T, ctx context.Context, cl client.Client, store shopv1.Store, snap *shopv1.StoreSnapshotCreate, jobFailed bool) {
	t.Helper()
	precheck, err := job.GetSnapshotPrecheckJob(ctx, cl, store, snap.ObjectMeta, snap.Spec, "create")
	require.NoError(t, err)

	precheck.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"job-name": precheck.Name}}
	require.NoError(t, cl.Update(ctx, precheck))
	precheck.Status.Failed = 1
	if jobFailed {
		precheck.Status.Conditions = []batchv1.JobCondition{{
			Type:   batchv1.JobFailed,
			Status: corev1.ConditionTrue,
		}}
	}
	require.NoError(t, cl.Status().Update(ctx, precheck))

	require.NoError(t, cl.Create(ctx, &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      precheck.Name + "-failed",
			Namespace: precheck.Namespace,
			Labels:    map[string]string{"job-name": precheck.Name},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodFailed,
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: job.CONTAINER_NAME_SNAPSHOT,
				State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 1,
					Reason:   "Error",
				}},
			}},
		},
	}))
}

func TestReconcilePrecheckWaitsForRetryAfterFailedPod(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	failPrecheckPod(t, ctx, cl, store, snap, false)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.NotEqual(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Contains(t, snap.Status.Message, "waiting for retry")

	// The retry succeeds: the snapshot is sized and can start.
	finishPrecheck(t, ctx, cl, store, snap, 15*testGi)

	done, err = r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, "20Gi", snap.Status.TempSize)
}

func TestReconcilePrecheckFailsWhenJobFailed(t *testing.T) {
	ctx := context.Background()
	r, cl, store, snap := precheckTestSetup(t)

	_, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	failPrecheckPod(t, ctx, cl, store, snap, true)

	done, err := r.reconcilePrecheck(ctx, store, snap, "create")
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, shopv1.SnapshotStateFailed, snap.Status.State)
	assert.Contains(t, snap.Status.Message, "Snapshot storage precheck failed")
}
