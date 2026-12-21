package v1_test

import (
	"testing"

	v1 "github.com/shopware/shopware-operator/api/v1"
	"github.com/shopware/shopware-operator/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func boolPtr(v bool) *bool {
	return &v
}

// Helper function to create a base container spec with common fields
func createTestContainerSpec(name string, replicas int32, policy corev1.PullPolicy) v1.ContainerSpec {
	return v1.ContainerSpec{
		Image:                   name,
		ImagePullPolicy:         policy,
		Replicas:                replicas,
		ProgressDeadlineSeconds: 30,
		RestartPolicy:           corev1.RestartPolicyAlways,
		ExtraEnvs: []corev1.EnvVar{
			{Name: "ENV1", Value: "value1"},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "vol1", MountPath: "/path1"},
		},
		ImagePullSecrets: []corev1.LocalObjectReference{
			{Name: "secret1"},
		},
		Volumes: []corev1.Volume{
			{Name: "vol1"},
		},
		Resources: corev1.ResourceRequirements{
			Limits: corev1.ResourceList{
				corev1.ResourceCPU: resource.MustParse("1"),
			},
			Requests: corev1.ResourceList{
				corev1.ResourceMemory: resource.MustParse("1Gi"),
			},
		},
		ExtraContainers: []corev1.Container{
			{Name: "sidecar1"},
		},
		NodeSelector: map[string]string{
			"node": "type1",
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{
			{TopologyKey: "zone"},
		},
		Tolerations: []corev1.Toleration{
			{Key: "key1"},
		},
		Labels: map[string]string{
			"test": name,
		},
		Annotations: map[string]string{
			"test": name,
		},
		TerminationGracePeriodSeconds: 10,
	}
}

func TestStoreContainer(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: createTestContainerSpec("FirstContainer", 2, corev1.PullAlways),
		},
	}

	mergeSpec := createMergeSpec("SecondContainer", 3, corev1.PullIfNotPresent)
	baseContainer.Spec.Container.Merge(mergeSpec)

	// Verify all merged properties
	assert.Equal(t, "SecondContainer", baseContainer.Spec.Container.Image)
	assert.Equal(t, corev1.PullIfNotPresent, baseContainer.Spec.Container.ImagePullPolicy)
	assert.Equal(t, int32(3), baseContainer.Spec.Container.Replicas)
	assert.Equal(t, int32(60), baseContainer.Spec.Container.ProgressDeadlineSeconds)
	assert.Equal(t, corev1.RestartPolicyNever, baseContainer.Spec.Container.RestartPolicy)
	assert.Equal(t, []corev1.EnvVar{{Name: "ENV2", Value: "value2"}}, baseContainer.Spec.Container.ExtraEnvs)
	assert.Equal(t, []corev1.VolumeMount{{Name: "vol1", MountPath: "/path1"}, {Name: "vol2", MountPath: "/path2"}}, baseContainer.Spec.Container.VolumeMounts)
	assert.Equal(t, []corev1.LocalObjectReference{{Name: "secret2"}}, baseContainer.Spec.Container.ImagePullSecrets)
	assert.Equal(t, []corev1.Volume{{Name: "vol1"}, {Name: "vol2"}}, baseContainer.Spec.Container.Volumes)
	assert.Equal(t, resource.MustParse("2"), baseContainer.Spec.Container.Resources.Limits[corev1.ResourceCPU])
	assert.Equal(t, resource.MustParse("2Gi"), baseContainer.Spec.Container.Resources.Requests[corev1.ResourceMemory])
	assert.Equal(t, []corev1.Container{{Name: "sidecar2"}}, baseContainer.Spec.Container.ExtraContainers)
	assert.Equal(t, map[string]string{"node": "type2"}, baseContainer.Spec.Container.NodeSelector)
	assert.Equal(t, []corev1.TopologySpreadConstraint{{TopologyKey: "region"}}, baseContainer.Spec.Container.TopologySpreadConstraints)
	assert.Equal(t, []corev1.Toleration{{Key: "key2"}}, baseContainer.Spec.Container.Tolerations)
	assert.Equal(t, "SecondContainer", baseContainer.Spec.Container.Labels["test"])
	assert.Equal(t, "SecondContainer", baseContainer.Spec.Container.Annotations["test"])
	assert.Equal(t, int64(20), baseContainer.Spec.Container.TerminationGracePeriodSeconds)
}

// Helper function to create a merge spec
func createMergeSpec(name string, replicas int32, policy corev1.PullPolicy) v1.ContainerMergeSpec {
	return v1.ContainerMergeSpec{
		Image:                   name,
		ImagePullPolicy:         policy,
		Replicas:                replicas,
		ProgressDeadlineSeconds: 60,
		RestartPolicy:           corev1.RestartPolicyNever,
		ExtraEnvs: []corev1.EnvVar{
			{Name: "ENV2", Value: "value2"},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "vol2", MountPath: "/path2"},
		},
		ImagePullSecrets: []corev1.LocalObjectReference{
			{Name: "secret2"},
		},
		Volumes: []corev1.Volume{
			{Name: "vol2"},
		},
		Resources: corev1.ResourceRequirements{
			Limits: corev1.ResourceList{
				corev1.ResourceCPU: resource.MustParse("2"),
			},
			Requests: corev1.ResourceList{
				corev1.ResourceMemory: resource.MustParse("2Gi"),
			},
		},
		ExtraContainers: []corev1.Container{
			{Name: "sidecar2"},
		},
		NodeSelector: map[string]string{
			"node": "type2",
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{
			{TopologyKey: "region"},
		},
		Tolerations: []corev1.Toleration{
			{Key: "key2"},
		},
		Labels: map[string]string{
			"test": name,
		},
		Annotations: map[string]string{
			"test": name,
		},
		TerminationGracePeriodSeconds: 20,
	}
}

func TestStoreContainerEmptyMerge(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				Image:                   "originalImage",
				ImagePullPolicy:         corev1.PullAlways,
				Replicas:                5,
				ProgressDeadlineSeconds: 30,
				RestartPolicy:           corev1.RestartPolicyAlways,
				ExtraEnvs: []corev1.EnvVar{
					{Name: "ORIGINAL", Value: "value"},
				},
				VolumeMounts: []corev1.VolumeMount{
					{Name: "original-volume", MountPath: "/original"},
				},
				Resources: corev1.ResourceRequirements{
					Limits: corev1.ResourceList{
						corev1.ResourceCPU: resource.MustParse("1"),
					},
				},
				Labels: map[string]string{
					"original": "value",
				},
				Annotations: map[string]string{
					"original": "value",
				},
				TerminationGracePeriodSeconds: 10,
			},
		},
	}

	// Create merge spec with empty/zero values
	emptyMergeSpec := v1.ContainerMergeSpec{}

	// Perform merge
	baseContainer.Spec.Container.Merge(emptyMergeSpec)

	// Verify that original values are retained
	assert.Equal(t, "originalImage", baseContainer.Spec.Container.Image)
	assert.Equal(t, corev1.PullAlways, baseContainer.Spec.Container.ImagePullPolicy)
	assert.Equal(t, int32(5), baseContainer.Spec.Container.Replicas)
	assert.Equal(t, int32(30), baseContainer.Spec.Container.ProgressDeadlineSeconds)
	assert.Equal(t, corev1.RestartPolicyAlways, baseContainer.Spec.Container.RestartPolicy)
	assert.Equal(t, []corev1.EnvVar{{Name: "ORIGINAL", Value: "value"}}, baseContainer.Spec.Container.ExtraEnvs)
	assert.Equal(t, []corev1.VolumeMount{{Name: "original-volume", MountPath: "/original"}}, baseContainer.Spec.Container.VolumeMounts)
	assert.Equal(t, resource.MustParse("1"), baseContainer.Spec.Container.Resources.Limits[corev1.ResourceCPU])
	assert.Equal(t, "value", baseContainer.Spec.Container.Labels["original"])
	assert.Equal(t, "value", baseContainer.Spec.Container.Annotations["original"])
	assert.Equal(t, int64(10), baseContainer.Spec.Container.TerminationGracePeriodSeconds)

	// Verify that nil slices/maps stayed nil or empty
	assert.Nil(t, emptyMergeSpec.ImagePullSecrets)
	assert.Nil(t, emptyMergeSpec.Volumes)
	assert.Nil(t, emptyMergeSpec.ExtraContainers)
	assert.Nil(t, emptyMergeSpec.TopologySpreadConstraints)
	assert.Nil(t, emptyMergeSpec.Tolerations)
}

func TestServiceAccountMerge(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				ServiceAccountName: "original-sa",
			},
		},
	}

	// Test 1: Merging with a new service account
	mergeSpec := v1.ContainerMergeSpec{
		ServiceAccountName: "new-sa",
	}
	baseContainer.Spec.Container.Merge(mergeSpec)
	assert.Equal(t, "new-sa", baseContainer.Spec.Container.ServiceAccountName)

	// Test 2: Merging with empty service account (should not override)
	emptyMergeSpec := v1.ContainerMergeSpec{}
	baseContainer.Spec.Container.Merge(emptyMergeSpec)
	assert.Equal(t, "new-sa", baseContainer.Spec.Container.ServiceAccountName)
}

func TestEnableServiceLinksMerge(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				EnableServiceLinks: boolPtr(true),
			},
		},
	}

	mergeSpec := v1.ContainerMergeSpec{
		EnableServiceLinks: boolPtr(false),
	}
	baseContainer.Spec.Container.Merge(mergeSpec)
	require.NotNil(t, baseContainer.Spec.Container.EnableServiceLinks)
	assert.False(t, *baseContainer.Spec.Container.EnableServiceLinks)

	emptyMergeSpec := v1.ContainerMergeSpec{}
	baseContainer.Spec.Container.Merge(emptyMergeSpec)
	require.NotNil(t, baseContainer.Spec.Container.EnableServiceLinks)
	assert.False(t, *baseContainer.Spec.Container.EnableServiceLinks)
}

func TestSecurityContextMerge(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				SecurityContext: &corev1.PodSecurityContext{
					RunAsUser: util.Int64(1000),
				},
			},
		},
	}

	// Test 1: Complete override of security context
	mergeSpec := v1.ContainerMergeSpec{
		SecurityContext: &corev1.PodSecurityContext{
			RunAsGroup: util.Int64(2000),
		},
	}
	baseContainer.Spec.Container.Merge(mergeSpec)
	assert.Equal(t, int64(2000), *baseContainer.Spec.Container.SecurityContext.RunAsGroup)
	assert.Nil(t, baseContainer.Spec.Container.SecurityContext.RunAsUser)

	// Test 2: Merging with nil security context (should not override)
	emptyMergeSpec := v1.ContainerMergeSpec{}
	baseContainer.Spec.Container.Merge(emptyMergeSpec)
	assert.NotNil(t, baseContainer.Spec.Container.SecurityContext)
	assert.Equal(t, int64(2000), *baseContainer.Spec.Container.SecurityContext.RunAsGroup)
}

func TestAffinity(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				Affinity: corev1.Affinity{
					NodeAffinity: &corev1.NodeAffinity{
						RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
							NodeSelectorTerms: []corev1.NodeSelectorTerm{
								{
									MatchExpressions: []corev1.NodeSelectorRequirement{
										{
											Key: "original",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	// Test affinity override
	mergeSpec := v1.ContainerMergeSpec{
		Affinity: corev1.Affinity{
			NodeAffinity: &corev1.NodeAffinity{
				RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
					NodeSelectorTerms: []corev1.NodeSelectorTerm{
						{
							MatchExpressions: []corev1.NodeSelectorRequirement{
								{
									Key: "merged",
								},
							},
						},
					},
				},
			},
		},
	}

	baseContainer.Spec.Container.Merge(mergeSpec)
	assert.Equal(t, "merged", baseContainer.Spec.Container.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchExpressions[0].Key)
}

func TestEnvMerge(t *testing.T) {
	baseContainer := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				Image:                   "originalImage",
				ImagePullPolicy:         corev1.PullAlways,
				Replicas:                5,
				ProgressDeadlineSeconds: 30,
				RestartPolicy:           corev1.RestartPolicyAlways,
				ExtraEnvs: []corev1.EnvVar{
					{Name: "APP_URL", Value: "overwritten"},
					{Name: "NEW", Value: "exists"},
				},
				VolumeMounts: []corev1.VolumeMount{
					{Name: "original-volume", MountPath: "/original"},
				},
				Resources: corev1.ResourceRequirements{
					Limits: corev1.ResourceList{
						corev1.ResourceCPU: resource.MustParse("1"),
					},
				},
				Labels: map[string]string{
					"original": "value",
				},
				Annotations: map[string]string{
					"original": "value",
				},
				TerminationGracePeriodSeconds: 10,
			},
		},
	}
	env := baseContainer.GetEnv()
	for _, envVar := range env {
		if envVar.Name == "APP_URL" {
			require.Equal(t, "overwritten", envVar.Value)
		}
		if envVar.Name == "NEW" {
			require.Equal(t, "exists", envVar.Value)
		}
	}
}

func TestAppCacheRedisDsnOverwrite(t *testing.T) {
	t.Run("AppCache with DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				AppCache: v1.AppCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisDSN: "redis://custom-redis:6380/5?password=secret",
					},
				},
			},
		}

		env := store.GetEnv()
		var foundCacheType, foundRedisDSN bool
		for _, envVar := range env {
			if envVar.Name == "K8S_CACHE_TYPE" {
				foundCacheType = true
				assert.Equal(t, "redis", envVar.Value)
			}
			if envVar.Name == "K8S_REDIS_APP_DSN" {
				foundRedisDSN = true
				assert.Equal(t, "redis://custom-redis:6380/5?password=secret", envVar.Value)
			}
			// Ensure individual fields are NOT set when DSN is provided
			if envVar.Name == "K8S_CACHE_HOST" || envVar.Name == "K8S_CACHE_PORT" || envVar.Name == "K8S_CACHE_INDEX" || envVar.Name == "K8S_CACHE_URL" {
				t.Errorf("Individual cache field %s should not be set when DSN is provided", envVar.Name)
			}
		}
		assert.True(t, foundCacheType, "K8S_CACHE_TYPE should be set")
		assert.True(t, foundRedisDSN, "K8S_REDIS_APP_DSN should be set with DSN value")
	})

	t.Run("AppCache without DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				AppCache: v1.AppCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisHost:  "redis-host",
						RedisPort:  6379,
						RedisIndex: 2,
					},
				},
			},
		}

		env := store.GetEnv()
		var foundHost, foundPort, foundIndex, foundURL bool
		for _, envVar := range env {
			if envVar.Name == "K8S_CACHE_HOST" {
				foundHost = true
				assert.Equal(t, "redis-host", envVar.Value)
			}
			if envVar.Name == "K8S_CACHE_PORT" {
				foundPort = true
				assert.Equal(t, "6379", envVar.Value)
			}
			if envVar.Name == "K8S_CACHE_INDEX" {
				foundIndex = true
				assert.Equal(t, "2", envVar.Value)
			}
			if envVar.Name == "K8S_CACHE_URL" {
				foundURL = true
				assert.Equal(t, "redis://redis-host:6379/2", envVar.Value)
			}
		}
		assert.True(t, foundHost, "K8S_CACHE_HOST should be set")
		assert.True(t, foundPort, "K8S_CACHE_PORT should be set")
		assert.True(t, foundIndex, "K8S_CACHE_INDEX should be set")
		assert.True(t, foundURL, "K8S_CACHE_URL should be built from individual fields")
	})
}

func TestSessionCacheRedisDsnOverwrite(t *testing.T) {
	t.Run("SessionCache with DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				SessionCache: v1.SessionCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisDSN: "tcp://session-redis:6380/3?auth=secret",
					},
				},
			},
		}

		env := store.GetEnv()
		var foundHandler, foundRedisDSN bool
		for _, envVar := range env {
			if envVar.Name == "PHP_SESSION_HANDLER" {
				foundHandler = true
				assert.Equal(t, "redis", envVar.Value)
			}
			if envVar.Name == "REDIS_SESSION_DSN" {
				foundRedisDSN = true
				assert.Equal(t, "tcp://session-redis:6380/3?auth=secret", envVar.Value)
			}
		}
		assert.True(t, foundHandler, "PHP_SESSION_HANDLER should be set")
		assert.True(t, foundRedisDSN, "REDIS_SESSION_DSN should be set with DSN value")
	})

	t.Run("SessionCache without DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				SessionCache: v1.SessionCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisHost:  "session-host",
						RedisPort:  6379,
						RedisIndex: 1,
					},
				},
			},
		}

		env := store.GetEnv()
		var foundHandler, foundSavePath bool
		for _, envVar := range env {
			if envVar.Name == "PHP_SESSION_HANDLER" {
				foundHandler = true
				assert.Equal(t, "redis", envVar.Value)
			}
			if envVar.Name == "PHP_SESSION_SAVE_PATH" {
				foundSavePath = true
				assert.Equal(t, "tcp://session-host:6379/1", envVar.Value)
			}
		}
		assert.True(t, foundHandler, "PHP_SESSION_HANDLER should be set")
		assert.True(t, foundSavePath, "PHP_SESSION_SAVE_PATH should be built from individual fields")
	})
}

func TestNewSessionCacheRedisDsnOverwrite(t *testing.T) {
	t.Run("New SessionCache with DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				SessionCache: v1.SessionCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisDSN: "redis://session-redis:6380/3?password=secret",
					},
				},
			},
		}

		env := store.GetEnv()
		var foundRedisDSN bool
		for _, envVar := range env {
			if envVar.Name == "K8S_REDIS_SESSION_DSN" {
				foundRedisDSN = true
				assert.Equal(t, "redis://session-redis:6380/3?password=secret", envVar.Value)
			}
		}
		assert.True(t, foundRedisDSN, "K8S_REDIS_SESSION_DSN should be set with DSN value")
	})

	t.Run("New SessionCache without DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				SessionCache: v1.SessionCacheSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisHost:  "session-host",
						RedisPort:  6379,
						RedisIndex: 1,
					},
				},
			},
		}

		env := store.GetEnv()
		var foundRedisDSN bool
		for _, envVar := range env {
			if envVar.Name == "K8S_REDIS_SESSION_DSN" {
				foundRedisDSN = true
				assert.Equal(t, "redis://session-host:6379/1", envVar.Value)
			}
		}
		assert.True(t, foundRedisDSN, "K8S_REDIS_SESSION_DSN should be built from individual fields")
	})
}

func TestWorkerRedisDsnOverwrite(t *testing.T) {
	t.Run("Worker with DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				Worker: v1.WorkerSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisDSN: "redis://worker-redis:6380/messages?password=secret&group=custom",
					},
				},
			},
		}

		env := store.GetEnv()
		var foundDSN, foundConsumerName bool
		for _, envVar := range env {
			if envVar.Name == "MESSENGER_TRANSPORT_DSN" {
				foundDSN = true
				assert.Equal(t, "redis://worker-redis:6380/messages?password=secret&group=custom", envVar.Value)
			}
			if envVar.Name == "MESSENGER_CONSUMER_NAME" {
				foundConsumerName = true
			}
		}
		assert.True(t, foundDSN, "MESSENGER_TRANSPORT_DSN should be set with DSN value")
		assert.True(t, foundConsumerName, "MESSENGER_CONSUMER_NAME should be set")
	})

	t.Run("Worker without DSN", func(t *testing.T) {
		store := &v1.Store{
			Spec: v1.StoreSpec{
				Worker: v1.WorkerSpec{
					Adapter: "redis",
					RedisSpec: v1.RedisSpec{
						RedisHost:  "worker-host",
						RedisPort:  6379,
						RedisIndex: 3,
					},
				},
			},
		}

		env := store.GetEnv()
		var foundDSN, foundConsumerName bool
		for _, envVar := range env {
			if envVar.Name == "MESSENGER_TRANSPORT_DSN" {
				foundDSN = true
				assert.Equal(t, "redis://worker-host:6379/messages/symfony?auto_setup=true&serializer=1&stream_max_entries=0&dbindex=3", envVar.Value)
			}
			if envVar.Name == "MESSENGER_CONSUMER_NAME" {
				foundConsumerName = true
			}
		}
		assert.True(t, foundDSN, "MESSENGER_TRANSPORT_DSN should be built from individual fields")
		assert.True(t, foundConsumerName, "MESSENGER_CONSUMER_NAME should be set")
	})
}

func overriddenNames(overrides []v1.EnvOverride) []string {
	names := make([]string, 0, len(overrides))
	for _, o := range overrides {
		names = append(names, o.Extra.Name)
	}
	return names
}

func TestOverriddenOperatorEnvs(t *testing.T) {
	tests := []struct {
		name      string
		extraEnvs []corev1.EnvVar
		want      []string
	}{
		{
			name: "no extra envs",
			want: []string{},
		},
		{
			name:      "extra env not managed by operator",
			extraEnvs: []corev1.EnvVar{{Name: "MY_CUSTOM_ENV", Value: "custom"}},
			want:      []string{},
		},
		{
			name:      "extra env overrides operator env",
			extraEnvs: []corev1.EnvVar{{Name: "APP_URL", Value: "https://custom.example.com"}},
			want:      []string{"APP_URL"},
		},
		{
			name: "only overriding envs are returned in order",
			extraEnvs: []corev1.EnvVar{
				{Name: "MY_CUSTOM_ENV", Value: "custom"},
				{Name: "DATABASE_URL", Value: "mysql://custom"},
				{Name: "APP_URL", Value: "https://custom.example.com"},
			},
			want: []string{"DATABASE_URL", "APP_URL"},
		},
		{
			name: "duplicate extra envs are reported once",
			extraEnvs: []corev1.EnvVar{
				{Name: "APP_URL", Value: "https://one.example.com"},
				{Name: "APP_URL", Value: "https://two.example.com"},
			},
			want: []string{"APP_URL"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &v1.Store{
				Spec: v1.StoreSpec{
					Container: v1.ContainerSpec{
						ExtraEnvs: tt.extraEnvs,
					},
				},
			}

			assert.Equal(t, tt.want, overriddenNames(store.OverriddenOperatorEnvs()))
		})
	}
}

func TestOverriddenOperatorEnvsContainsBothValues(t *testing.T) {
	store := &v1.Store{
		Spec: v1.StoreSpec{
			Network: v1.NetworkSpec{Host: "shop.example.com"},
			Container: v1.ContainerSpec{
				ExtraEnvs: []corev1.EnvVar{
					{Name: "APP_URL", Value: "https://one.example.com"},
					{Name: "DATABASE_URL", Value: "mysql://custom"},
					{Name: "APP_URL", Value: "https://two.example.com"},
				},
			},
		},
	}

	overrides := store.OverriddenOperatorEnvs()

	require.Len(t, overrides, 2)
	assert.Equal(t, corev1.EnvVar{Name: "APP_URL", Value: "https://shop.example.com"}, overrides[0].Operator)
	assert.Equal(t, corev1.EnvVar{Name: "APP_URL", Value: "https://two.example.com"}, overrides[0].Extra,
		"last duplicate wins, like in GetEnv")
	require.NotNil(t, overrides[1].Operator.ValueFrom)
	require.NotNil(t, overrides[1].Operator.ValueFrom.SecretKeyRef)
	assert.Equal(t, "mysql://custom", overrides[1].Extra.Value)
}

func TestOverriddenOperatorEnvsDoesNotChangeGetEnv(t *testing.T) {
	store := &v1.Store{
		Spec: v1.StoreSpec{
			Container: v1.ContainerSpec{
				ExtraEnvs: []corev1.EnvVar{
					{Name: "APP_URL", Value: "https://custom.example.com"},
					{Name: "MY_CUSTOM_ENV", Value: "custom"},
				},
			},
		},
	}

	assert.Equal(t, []string{"APP_URL"}, overriddenNames(store.OverriddenOperatorEnvs()))

	env := store.GetEnv()
	appURLs := 0
	for _, e := range env {
		if e.Name == "APP_URL" {
			appURLs++
			assert.Equal(t, "https://custom.example.com", e.Value)
		}
	}
	assert.Equal(t, 1, appURLs, "APP_URL must be replaced, not duplicated")
	assert.Contains(t, env, corev1.EnvVar{Name: "MY_CUSTOM_ENV", Value: "custom"})
}

func TestTidewaysServiceEnv(t *testing.T) {
	newStore := func(service string) *v1.Store {
		return &v1.Store{
			Spec: v1.StoreSpec{
				Tideways: v1.TidewaysSpec{
					Enabled: true,
					Host:    "tideways",
					Port:    9135,
					Service: service,
				},
			},
		}
	}

	t.Run("omitted when service is empty", func(t *testing.T) {
		env := newStore("").GetEnv()
		assert.Contains(t, env, corev1.EnvVar{Name: "TIDEWAYS_CONNECTION", Value: "tcp://tideways:9135"})
		for _, envVar := range env {
			assert.NotEqual(t, "TIDEWAYS_SERVICE", envVar.Name)
		}
	})

	t.Run("set when service is configured", func(t *testing.T) {
		env := newStore("checkout").GetEnv()
		assert.Contains(t, env, corev1.EnvVar{Name: "TIDEWAYS_SERVICE", Value: "checkout"})
	})
}

func TestReferencedSecretsReadFromStoreSecret(t *testing.T) {
	store := v1.Store{
		Spec: v1.StoreSpec{
			SecretName: "store-secret",
			Tideways: v1.TidewaysSpec{
				Enabled:   true,
				APIKeyRef: v1.SecretRef{Name: "tideways", Key: "api-key"},
			},
			S3Storage: v1.S3Storage{
				AccessKeyRef:       v1.SecretRef{Name: "s3", Key: "access"},
				SecretAccessKeyRef: v1.SecretRef{Name: "s3", Key: "secret"},
			},
		},
	}

	expected := map[string]string{
		"TIDEWAYS_APIKEY":       "tideways-api-key",
		"AWS_ACCESS_KEY_ID":     "s3-access-key-id",
		"AWS_SECRET_ACCESS_KEY": "s3-secret-access-key",
	}

	found := map[string]string{}
	for _, env := range store.GetEnv() {
		if _, ok := expected[env.Name]; !ok {
			continue
		}
		require.NotNil(t, env.ValueFrom)
		require.NotNil(t, env.ValueFrom.SecretKeyRef)
		assert.Equal(t, "store-secret", env.ValueFrom.SecretKeyRef.Name)
		found[env.Name] = env.ValueFrom.SecretKeyRef.Key
	}
	assert.Equal(t, expected, found)
}

func lookupEnv(envs []corev1.EnvVar, name string) (corev1.EnvVar, bool) {
	for _, env := range envs {
		if env.Name == name {
			return env, true
		}
	}
	return corev1.EnvVar{}, false
}

func TestFastlyReverseProxyEnabledEnv(t *testing.T) {
	serviceRef := v1.SecretRef{Name: "fastly", Key: "service-id"}
	tokenRef := v1.SecretRef{Name: "fastly", Key: "token"}

	fastlyStore := func(fastly v1.FastlySpec) *v1.Store {
		return &v1.Store{Spec: v1.StoreSpec{
			SecretName:        "store-secret",
			ShopConfiguration: v1.Configuration{Fastly: fastly},
		}}
	}

	t.Run("enabled when service and token are set", func(t *testing.T) {
		env := fastlyStore(v1.FastlySpec{ServiceRef: serviceRef, TokenRef: tokenRef}).GetEnv()

		enabled, found := lookupEnv(env, "FASTLY_REVERSE_PROXY_ENABLED")
		require.True(t, found, "FASTLY_REVERSE_PROXY_ENABLED should be set")
		assert.Equal(t, "true", enabled.Value)
		_, found = lookupEnv(env, "FASTLY_SERVICE_ID")
		assert.True(t, found, "FASTLY_SERVICE_ID should be set")
		_, found = lookupEnv(env, "FASTLY_API_TOKEN")
		assert.True(t, found, "FASTLY_API_TOKEN should be set")
	})

	for name, fastly := range map[string]v1.FastlySpec{
		"neither is set":         {},
		"only service is set":    {ServiceRef: serviceRef},
		"only token is set":      {TokenRef: tokenRef},
		"service ref has no key": {ServiceRef: v1.SecretRef{Name: "fastly"}, TokenRef: tokenRef},
		"token ref has no name":  {ServiceRef: serviceRef, TokenRef: v1.SecretRef{Key: "token"}},
	} {
		t.Run("disabled when "+name, func(t *testing.T) {
			env := fastlyStore(fastly).GetEnv()

			for _, envName := range []string{"FASTLY_REVERSE_PROXY_ENABLED", "FASTLY_SERVICE_ID", "FASTLY_API_TOKEN"} {
				_, found := lookupEnv(env, envName)
				assert.False(t, found, "%s should not be set", envName)
			}
		})
	}
}
