package deployment_test

import (
	"context"
	"strings"
	"testing"

	v1 "github.com/shopware/shopware-operator/api/v1"
	"github.com/shopware/shopware-operator/internal/deployment"
	"github.com/shopware/shopware-operator/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestGetWorkerDeploymentConditionScaling(t *testing.T) {
	store := v1.Store{
		ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"},
		Spec:       v1.StoreSpec{SecretName: "store-secret", Container: v1.ContainerSpec{Replicas: 1}},
	}
	store.Status.QueueState.Transports = []v1.QueueTransportStats{{Name: "async", Count: 500}}

	scheme := runtime.NewScheme()
	require.NoError(t, appsv1.AddToScheme(scheme))

	tests := []struct {
		name     string
		status   appsv1.DeploymentStatus
		expected v1.DeploymentState
	}{
		{
			name:     "partially available counts as running",
			status:   appsv1.DeploymentStatus{Replicas: 3, AvailableReplicas: 1, UnavailableReplicas: 2},
			expected: v1.DeploymentStateRunning,
		},
		{
			name:     "nothing available is scaling",
			status:   appsv1.DeploymentStatus{Replicas: 1, AvailableReplicas: 0, UnavailableReplicas: 1},
			expected: v1.DeploymentStateScaling,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			worker := deployment.WorkerDeployment(store, []string{"async"})
			worker.Status = tt.status
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(client.Object(worker)).Build()

			con := deployment.GetWorkerDeploymentCondition(context.Background(), store, c, true)
			assert.Equal(t, tt.expected, con.State)
		})
	}

	t.Run("no queue transports keeps running with queue error message", func(t *testing.T) {
		emptyStore := store
		emptyStore.Status.QueueState = v1.QueueCondition{Error: "empty messenger:stats output"}
		c := fake.NewClientBuilder().WithScheme(scheme).Build()

		con := deployment.GetWorkerDeploymentCondition(context.Background(), emptyStore, c, true)
		assert.Equal(t, v1.DeploymentStateRunning, con.State)
		assert.Contains(t, con.Message, "empty messenger:stats output")
		assert.Equal(t, "0/0", con.Ready)
	})

	t.Run("keda scale from zero counts as running", func(t *testing.T) {
		kedaStore := store
		kedaStore.Spec.Worker.EnableKedaScaling = true
		kedaStore.Spec.Worker.MinReplicas = 0
		worker := deployment.WorkerDeployment(kedaStore, []string{"async"})
		worker.Status = appsv1.DeploymentStatus{Replicas: 1, AvailableReplicas: 0, UnavailableReplicas: 1}
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(client.Object(worker)).Build()

		con := deployment.GetWorkerDeploymentCondition(context.Background(), kedaStore, c, true)
		assert.Equal(t, v1.DeploymentStateRunning, con.State)
	})
}

func TestGetQueueWorkerDeploymentName(t *testing.T) {
	store := v1.Store{ObjectMeta: metav1.ObjectMeta{Name: "test-store"}}

	t.Run("short queue keeps full name", func(t *testing.T) {
		assert.Equal(t, "test-store-store-worker-low-priority-e718f68a",
			util.GetQueueWorkerDeploymentName(store, "low_priority"))
	})

	t.Run("long queue is truncated to 63 chars with hash", func(t *testing.T) {
		longQueue := strings.Repeat("very_long_queue_", 5)
		name := util.GetQueueWorkerDeploymentName(store, longQueue)
		assert.LessOrEqual(t, len(name), 63)
		assert.True(t, strings.HasPrefix(name, "test-store-store-worker-very-long-queue-"))
	})

	t.Run("long queues stay unique and deterministic", func(t *testing.T) {
		queueA := strings.Repeat("very_long_queue_", 5) + "a"
		queueB := strings.Repeat("very_long_queue_", 5) + "b"
		nameA := util.GetQueueWorkerDeploymentName(store, queueA)
		nameB := util.GetQueueWorkerDeploymentName(store, queueB)
		assert.NotEqual(t, nameA, nameB)
		assert.Equal(t, nameA, util.GetQueueWorkerDeploymentName(store, queueA))
	})
}

func TestWorkerDeployment(t *testing.T) {
	t.Run("test annotation merging", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					Image:           "shopware:latest",
					ImagePullPolicy: "IfNotPresent",
					Annotations: map[string]string{
						"shared.key":     "container-value",
						"container.key":  "container-value",
						"container.only": "stays",
					},
				},
				WorkerDeploymentContainer: v1.ContainerMergeSpec{
					Annotations: map[string]string{
						"shared.key":  "worker-value",
						"worker.key":  "worker-value",
						"worker.only": "added",
					},
				},
				SecretName: "store-secret",
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})

		// Verify annotations are merged correctly
		assert.Equal(t, "worker-value", result.Annotations["shared.key"], "Shared key should be overwritten by worker")
		assert.Equal(t, "container-value", result.Annotations["container.key"], "Container-specific key should be preserved")
		assert.Equal(t, "stays", result.Annotations["container.only"], "Container-only annotation should stay")
		assert.Equal(t, "worker-value", result.Annotations["worker.key"], "Worker-specific key should be added")
		assert.Equal(t, "added", result.Annotations["worker.only"], "Worker-only annotation should be added")
	})

	t.Run("test container merge spec", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					Image:           "shopware:latest",
					ImagePullPolicy: "IfNotPresent",
					Replicas:        1,
					Resources: corev1.ResourceRequirements{
						Limits: corev1.ResourceList{
							"cpu": resource.MustParse("1"),
						},
					},
					VolumeMounts: []corev1.VolumeMount{
						{
							Name:      "container-volume",
							MountPath: "/container",
						},
					},
					ExtraEnvs: []corev1.EnvVar{
						{
							Name:  "CONTAINER_ENV",
							Value: "value",
						},
					},
				},
				WorkerDeploymentContainer: v1.ContainerMergeSpec{
					Image:           "shopware:worker",
					ImagePullPolicy: "Always",
					Replicas:        3,
					Resources: corev1.ResourceRequirements{
						Limits: corev1.ResourceList{
							"memory": resource.MustParse("1Gi"),
						},
					},
					VolumeMounts: []corev1.VolumeMount{
						{
							Name:      "worker-volume",
							MountPath: "/worker",
						},
					},
					ExtraEnvs: []corev1.EnvVar{
						{
							Name:  "WORKER_ENV",
							Value: "value",
						},
						{
							Name:  "CONTAINER_ENV",
							Value: "overwritten",
						},
					},
				},
				SecretName: "store-secret",
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})
		container := result.Spec.Template.Spec.Containers[0]

		// Verify image and policy are overwritten
		assert.Equal(t, "shopware:worker", container.Image)
		assert.Equal(t, corev1.PullPolicy("Always"), container.ImagePullPolicy)

		// Verify replicas
		assert.Equal(t, int32(3), *result.Spec.Replicas)

		// Verify resources are merged
		assert.Equal(t, resource.MustParse("1"), container.Resources.Limits["cpu"])
		assert.Equal(t, resource.MustParse("1Gi"), container.Resources.Limits["memory"])

		// Verify volume mounts are merged
		assert.Len(t, container.VolumeMounts, 2)
		assert.Equal(t, "container-volume", container.VolumeMounts[0].Name)
		assert.Equal(t, "worker-volume", container.VolumeMounts[1].Name)
		assert.Equal(t, "/worker", container.VolumeMounts[1].MountPath)

		// Verify env vars are merged
		hasWorkerEnv := false
		hasContainerEnv := false
		for _, env := range container.Env {
			if env.Name == "WORKER_ENV" {
				hasWorkerEnv = true
				assert.Equal(t, "value", env.Value)
			}
			if env.Name == "CONTAINER_ENV" {
				hasContainerEnv = true
				assert.Equal(t, "overwritten", env.Value)
			}
		}
		assert.True(t, hasWorkerEnv, "Worker env var should be present")
		assert.True(t, hasContainerEnv, "Container env var should be present and overwritten")
	})

	t.Run("test container security context merge", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					SecurityContext: &corev1.PodSecurityContext{
						RunAsUser: util.Int64(1000),
					},
				},
				WorkerDeploymentContainer: v1.ContainerMergeSpec{
					SecurityContext: &corev1.PodSecurityContext{
						RunAsGroup: util.Int64(2000),
					},
				},
				SecretName: "store-secret",
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})

		// Verify security context is overwritten
		assert.NotNil(t, result.Spec.Template.Spec.SecurityContext)
		assert.Equal(t, int64(2000), *result.Spec.Template.Spec.SecurityContext.RunAsGroup)
		assert.Nil(t, result.Spec.Template.Spec.SecurityContext.RunAsUser)
	})

	t.Run("test service account merge", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					ServiceAccountName: "container-sa",
				},
				WorkerDeploymentContainer: v1.ContainerMergeSpec{
					ServiceAccountName: "worker-sa",
				},
				SecretName: "store-secret",
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})

		// Verify service account is overwritten
		assert.Equal(t, "worker-sa", result.Spec.Template.Spec.ServiceAccountName)
	})

	t.Run("test worker command and args", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					Image:           "shopware:latest",
					ImagePullPolicy: "IfNotPresent",
				},
				SecretName: "store-secret",
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})
		container := result.Spec.Template.Spec.Containers[0]

		// Verify worker command and args
		assert.Equal(t, []string{"/bin/sh", "-c"}, container.Command)
		assert.Len(t, container.Args, 1)
		assert.Contains(t, container.Args[0], "bin/console messenger:consume async --time-limit=300")
		assert.NotContains(t, container.Args[0], "--memory-limit")
		assert.Contains(t, container.Args[0], `trap term TERM INT QUIT`)
		assert.Contains(t, container.Args[0], `kill -TERM "$child"`)
		assert.Equal(t, "shopware-worker", container.Name)
		assert.Equal(t, int64(300), *result.Spec.Template.Spec.TerminationGracePeriodSeconds)

		store.Spec.WorkerDeploymentContainer.TerminationGracePeriodSeconds = 600
		result = deployment.WorkerDeployment(store, []string{"async"})
		assert.Equal(t, int64(600), *result.Spec.Template.Spec.TerminationGracePeriodSeconds)
	})

	t.Run("test worker memory limit flag", func(t *testing.T) {
		store := v1.Store{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-store",
				Namespace: "test",
			},
			Spec: v1.StoreSpec{
				Container: v1.ContainerSpec{
					Image: "shopware:latest",
					Resources: corev1.ResourceRequirements{
						Limits: corev1.ResourceList{
							corev1.ResourceMemory: resource.MustParse("1000Mi"),
						},
					},
				},
			},
		}

		result := deployment.WorkerDeployment(store, []string{"async"})
		container := result.Spec.Template.Spec.Containers[0]

		assert.Contains(t, container.Args[0], "--memory-limit=900M")
	})
}

func TestWorkerDeploymentQueueLabels(t *testing.T) {
	store := v1.Store{
		ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"},
		Spec:       v1.StoreSpec{SecretName: "store-secret", Worker: v1.WorkerSpec{EnableKedaScaling: true}},
	}

	t.Run("single queue", func(t *testing.T) {
		result := deployment.WorkerDeployment(store, []string{"low_priority"})

		assert.Equal(t, "test-store-store-worker-low-priority-e718f68a", result.Name)
		assert.Equal(t, "low_priority", result.Spec.Selector.MatchLabels[util.ShopwareKey("worker.queue")])
		assert.Equal(t, "low_priority", result.Spec.Template.Labels[util.ShopwareKey("worker.queues")])
	})

	t.Run("multiple queues", func(t *testing.T) {
		result := deployment.WorkerDeployment(store, []string{"failed", "async", "low_priority"})

		assert.Equal(t, "test-store-store-worker", result.Name)
		assert.NotContains(t, result.Spec.Selector.MatchLabels, util.ShopwareKey("worker.queue"))
		assert.Equal(t, "failed.async.low_priority", result.Labels[util.ShopwareKey("worker.queues")])
		assert.Equal(t, "failed.async.low_priority", result.Spec.Template.Labels[util.ShopwareKey("worker.queues")])
		assert.Contains(t, result.Spec.Template.Spec.Containers[0].Args[0],
			"messenger:consume failed async low_priority --time-limit=300")
	})
}

func TestWorkerQueuesSkipIgnoredTransports(t *testing.T) {
	store := v1.Store{
		ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"},
		Spec:       v1.StoreSpec{SecretName: "store-secret", Container: v1.ContainerSpec{Replicas: 1}},
	}
	store.Status.QueueState.Transports = []v1.QueueTransportStats{
		{Name: "async", Count: 1},
		{Name: deployment.FailureTransportName, Count: 5},
		{Name: "low_priority", Count: 0},
		{Name: deployment.DeadLetterTransportName, Count: 7},
	}

	assert.Equal(t, []string{"async", "low_priority"}, deployment.WorkerQueues(store))

	t.Run("single deployment without keda does not consume failed", func(t *testing.T) {
		workers, err := deployment.WorkerDeployments(store)
		require.NoError(t, err)
		require.Len(t, workers, 1)
		args := strings.Join(workers[0].Spec.Template.Spec.Containers[len(workers[0].Spec.Template.Spec.Containers)-1].Args, " ")
		assert.Contains(t, args, "messenger:consume async low_priority --time-limit=300")
		assert.NotContains(t, args, deployment.FailureTransportName)
		assert.NotContains(t, args, deployment.DeadLetterTransportName)
	})

	t.Run("keda creates no deployment or scaled object for failed", func(t *testing.T) {
		kedaStore := store
		kedaStore.Spec.Worker.EnableKedaScaling = true

		workers, err := deployment.WorkerDeployments(kedaStore)
		require.NoError(t, err)
		require.Len(t, workers, 2)
		for _, w := range workers {
			assert.NotEqual(t, deployment.FailureTransportName, w.Labels[util.ShopwareKey("worker.queue")])
			assert.NotEqual(t, deployment.DeadLetterTransportName, w.Labels[util.ShopwareKey("worker.queue")])
		}

		objects, err := deployment.WorkerScaledObjects(kedaStore, "http://metrics")
		require.NoError(t, err)
		require.Len(t, objects, 2)
		for _, o := range objects {
			assert.NotEqual(t, deployment.FailureTransportName, o.Labels[util.ShopwareKey("worker.queue")])
			assert.NotEqual(t, deployment.DeadLetterTransportName, o.Labels[util.ShopwareKey("worker.queue")])
		}
	})

	t.Run("only ignored transports yield no workers", func(t *testing.T) {
		onlyIgnored := store
		onlyIgnored.Status.QueueState.Transports = []v1.QueueTransportStats{
			{Name: deployment.FailureTransportName},
			{Name: deployment.DeadLetterTransportName},
		}
		workers, err := deployment.WorkerDeployments(onlyIgnored)
		require.NoError(t, err)
		assert.Empty(t, workers)
	})
}

func TestWorkerDeploymentKeepalive(t *testing.T) {
	store := v1.Store{
		ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"},
		Spec:       v1.StoreSpec{SecretName: "store-secret", Container: v1.ContainerSpec{Replicas: 1}},
	}

	t.Run("disabled by default", func(t *testing.T) {
		result := deployment.WorkerDeployment(store, []string{"async"})
		args := result.Spec.Template.Spec.Containers[len(result.Spec.Template.Spec.Containers)-1].Args[0]
		assert.NotContains(t, args, "--keepalive")
	})

	t.Run("adds keepalive interval", func(t *testing.T) {
		keepaliveStore := store
		keepaliveStore.Spec.Worker.Keepalive = 10
		result := deployment.WorkerDeployment(keepaliveStore, []string{"async"})
		args := result.Spec.Template.Spec.Containers[len(result.Spec.Template.Spec.Containers)-1].Args[0]
		assert.Contains(t, args, "messenger:consume async --time-limit=300 -vv --keepalive=10")
	})
}

func TestWorkerDeploymentSQSVisibilityTimeout(t *testing.T) {
	store := v1.Store{
		ObjectMeta: metav1.ObjectMeta{Name: "test-store", Namespace: "test"},
		Spec: v1.StoreSpec{
			SecretName: "store-secret",
			Container:  v1.ContainerSpec{Replicas: 1},
			Worker: v1.WorkerSpec{
				Adapter: "sqs",
				SQS:     v1.SQSSpec{DSN: "sqs://elasticmq:9324/messages"},
			},
		},
	}

	visibilityTimeout := func(store v1.Store) (string, bool) {
		result := deployment.WorkerDeployment(store, []string{"async"})
		for _, env := range result.Spec.Template.Spec.Containers[len(result.Spec.Template.Spec.Containers)-1].Env {
			if env.Name == "MESSENGER_SQS_VISIBILITY_TIMEOUT" {
				return env.Value, true
			}
		}
		return "", false
	}

	t.Run("not set without keepalive", func(t *testing.T) {
		_, found := visibilityTimeout(store)
		assert.False(t, found)
	})

	t.Run("keepalive plus margin", func(t *testing.T) {
		keepaliveStore := store
		keepaliveStore.Spec.Worker.Keepalive = 20
		value, found := visibilityTimeout(keepaliveStore)
		assert.True(t, found)
		assert.Equal(t, "30", value)
	})

	t.Run("not set for redis", func(t *testing.T) {
		redisStore := store
		redisStore.Spec.Worker.Adapter = "redis"
		redisStore.Spec.Worker.Keepalive = 20
		_, found := visibilityTimeout(redisStore)
		assert.False(t, found)
	})

	t.Run("extra envs override it", func(t *testing.T) {
		overrideStore := store
		overrideStore.Spec.Worker.Keepalive = 20
		overrideStore.Spec.Container.ExtraEnvs = []corev1.EnvVar{{Name: "MESSENGER_SQS_VISIBILITY_TIMEOUT", Value: "600"}}
		value, _ := visibilityTimeout(overrideStore)
		assert.Equal(t, "600", value)
	})
}
