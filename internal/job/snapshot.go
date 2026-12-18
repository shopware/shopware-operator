package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	v1 "github.com/shopware/shopware-operator/api/v1"
	snapshottool "github.com/shopware/shopware-operator/internal/snapshot"
	"github.com/shopware/shopware-operator/internal/util"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	CONTAINER_NAME_SNAPSHOT = "operator-snapshot"
	// DEFAULT_TEMP_SIZE is the temp size when the CR mounts no ephemeral
	// volume and the precheck has nothing to measure. Keep it in line with
	// the snapshot CLI's --temp-size default.
	DEFAULT_TEMP_SIZE       = "100Gi"
	TTLSecondsAfterFinished = 15 * 60 // 15 minutes

	// SnapshotPrecheckSuffix is appended to the sub command for the precheck
	// Job's name and type label.
	SnapshotPrecheckSuffix = "precheck"
)

var (
	// MaxSnapshotTempSize caps the temp volume the precheck may request.
	MaxSnapshotTempSize = resource.MustParse("500Gi")
	// snapshotTempSizeStep is the granularity the precheck size is rounded up to.
	snapshotTempSizeStep = resource.MustParse("10Gi")
)

func GetSnapshotCreateJob(
	ctx context.Context,
	client client.Client,
	store v1.Store,
	snap v1.StoreSnapshotCreate,
) (*batchv1.Job, error) {
	mig := SnapshotCreateJob(store, snap)
	search := &batchv1.Job{
		ObjectMeta: mig.ObjectMeta,
	}
	err := client.Get(ctx, types.NamespacedName{
		Namespace: mig.Namespace,
		Name:      mig.Name,
	}, search)
	return search, err
}

func SnapshotCreateJob(store v1.Store, snapshot v1.StoreSnapshotCreate) *batchv1.Job {
	return snapshotJob(store, snapshot.ObjectMeta, snapshot.Spec, snapshot.Status.TempSize, util.SnapshotSubCommandCreate)
}

func GetSnapshotRestoreJob(
	ctx context.Context,
	client client.Client,
	store v1.Store,
	snap v1.StoreSnapshotRestore,
) (*batchv1.Job, error) {
	mig := SnapshotRestoreJob(store, snap)
	search := &batchv1.Job{
		ObjectMeta: mig.ObjectMeta,
	}
	err := client.Get(ctx, types.NamespacedName{
		Namespace: mig.Namespace,
		Name:      mig.Name,
	}, search)
	return search, err
}

func SnapshotRestoreJob(store v1.Store, snapshot v1.StoreSnapshotRestore) *batchv1.Job {
	return snapshotJob(store, snapshot.ObjectMeta, snapshot.Spec, snapshot.Status.TempSize, util.SnapshotSubCommandRestore)
}

// GetSnapshotPrecheckJob returns the precheck Job of a snapshot from the cluster.
func GetSnapshotPrecheckJob(
	ctx context.Context,
	client client.Client,
	store v1.Store,
	meta metav1.ObjectMeta,
	snapshot v1.StoreSnapshotSpec,
	subCommand string,
) (*batchv1.Job, error) {
	pre := SnapshotPrecheckJob(store, meta, snapshot, subCommand)
	search := &batchv1.Job{
		ObjectMeta: pre.ObjectMeta,
	}
	err := client.Get(ctx, types.NamespacedName{
		Namespace: pre.Namespace,
		Name:      pre.Name,
	}, search)
	return search, err
}

// SnapshotPrecheckJob builds the Job that measures how much temp storage the
// snapshot create or restore needs. It runs with the snapshot's image, service
// account and environment, but without the ephemeral temp volume, because that
// volume is sized from this Job's result.
func SnapshotPrecheckJob(store v1.Store, meta metav1.ObjectMeta, snapshot v1.StoreSnapshotSpec, subCommand string) *batchv1.Job {
	// Only the temp volume is left out: it is sized from this Job's result.
	// Other volumes, ephemeral ones included, stay so every container that
	// references them remains valid.
	volumes := snapshot.Container.Volumes
	mounts := snapshot.Container.VolumeMounts
	extraContainers := snapshot.Container.ExtraContainers
	initContainers := snapshot.Container.InitContainers
	if tempVolume, _, ok := findTempVolume(snapshot); ok {
		volumes = withoutVolume(volumes, tempVolume.Name)
		mounts = withoutVolumeMount(mounts, tempVolume.Name)
		extraContainers = withoutVolumeReferences(extraContainers, tempVolume.Name)
		initContainers = withoutVolumeReferences(initContainers, tempVolume.Name)
	}
	// The precheck measures the database, so it needs the same TLS files as
	// the snapshot Job. Copy first so the CR's slices are not appended to.
	volumes = append(append([]corev1.Volume{}, volumes...), store.GetDatabaseTLSVolumes()...)
	mounts = append(append([]corev1.VolumeMount{}, mounts...), store.GetDatabaseTLSVolumeMounts()...)

	containers := append(util.DefaultContainerSecurityContexts(extraContainers), corev1.Container{
		Name:            CONTAINER_NAME_SNAPSHOT,
		VolumeMounts:    mounts,
		ImagePullPolicy: snapshot.Container.ImagePullPolicy,
		Image:           snapshot.Container.Image,
		SecurityContext: util.RestrictedContainerSecurityContext(),
		Args: []string{
			"precheck",
			"--backup-file", snapshot.Path,
			"--operation", subCommand,
		},
		Env:                      snapshot.GetEnv(store),
		Resources:                snapshot.Container.Resources,
		TerminationMessagePolicy: corev1.TerminationMessageReadFile,
	})

	precheckType := fmt.Sprintf("%s-%s", subCommand, SnapshotPrecheckSuffix)
	labels := util.GetDefaultStoreSnapshotLabels(store, meta.Labels, meta.Name, precheckType)
	annotations := util.GetDefaultContainerSnapshotAnnotations(CONTAINER_NAME_SNAPSHOT, snapshot, meta.Namespace)
	sharedProcessNamespace := true

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Job",
			APIVersion: "batch/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        util.SnapshotJobName(meta, precheckType),
			Namespace:   meta.Namespace,
			Labels:      labels,
			Annotations: annotations,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            &snapshot.MaxRetries,
			TTLSecondsAfterFinished: func(i int32) *int32 { return &i }(TTLSecondsAfterFinished),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      labels,
					Annotations: annotations,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName:            snapshot.Container.ServiceAccountName,
					ShareProcessNamespace:         &sharedProcessNamespace,
					Volumes:                       volumes,
					TopologySpreadConstraints:     snapshot.Container.TopologySpreadConstraints,
					TerminationGracePeriodSeconds: &snapshot.Container.TerminationGracePeriodSeconds,
					NodeSelector:                  snapshot.Container.NodeSelector,
					ImagePullSecrets:              snapshot.Container.ImagePullSecrets,
					EnableServiceLinks:            snapshot.Container.EnableServiceLinks,
					RestartPolicy:                 "Never",
					Containers:                    containers,
					SecurityContext:               util.DefaultPodSecurityContext(snapshot.Container.SecurityContext),
					InitContainers:                util.DefaultContainerSecurityContexts(initContainers),
				},
			},
		},
	}
}

// withoutVolume returns a copy of volumes without the named volume.
func withoutVolume(volumes []corev1.Volume, name string) []corev1.Volume {
	out := make([]corev1.Volume, 0, len(volumes))
	for _, volume := range volumes {
		if volume.Name != name {
			out = append(out, volume)
		}
	}
	return out
}

// withoutVolumeMount returns a copy of mounts without those of the named volume.
func withoutVolumeMount(mounts []corev1.VolumeMount, name string) []corev1.VolumeMount {
	out := make([]corev1.VolumeMount, 0, len(mounts))
	for _, mount := range mounts {
		if mount.Name != name {
			out = append(out, mount)
		}
	}
	return out
}

// withoutVolumeReferences returns copies of containers whose mounts and
// devices no longer reference the named volume. The input is not changed.
func withoutVolumeReferences(containers []corev1.Container, name string) []corev1.Container {
	if containers == nil {
		return nil
	}
	out := make([]corev1.Container, len(containers))
	for i := range containers {
		out[i] = *containers[i].DeepCopy()
		out[i].VolumeMounts = withoutVolumeMount(out[i].VolumeMounts, name)
		devices := make([]corev1.VolumeDevice, 0, len(out[i].VolumeDevices))
		for _, device := range out[i].VolumeDevices {
			if device.Name != name {
				devices = append(devices, device)
			}
		}
		out[i].VolumeDevices = devices
	}
	return out
}

// ConfiguredSnapshotTempSize is the temp size the snapshot Job gets without a
// precheck result: the storage request of the mounted ephemeral volume, or the
// default emptyDir size.
func ConfiguredSnapshotTempSize(snapshot v1.StoreSnapshotSpec) resource.Quantity {
	if volume, _, ok := findTempVolume(snapshot); ok {
		if qty, ok := ephemeralStorageRequest(volume); ok {
			return qty
		}
	}
	return resource.MustParse(DEFAULT_TEMP_SIZE)
}

// SnapshotTempSizeFromPrecheck turns the bytes the precheck measured into the
// temp volume size: rounded up to the next 10Gi and capped at 500Gi. When the
// precheck had nothing to measure (0 bytes: no S3 in the snapshot, or a local
// restore archive) it falls back to the configured size, which is the mounted
// ephemeral volume's request or DEFAULT_TEMP_SIZE. The 500Gi limit applies to
// that fallback too.
func SnapshotTempSizeFromPrecheck(requiredBytes int64, configured resource.Quantity) (resource.Quantity, error) {
	if requiredBytes < 0 {
		return resource.Quantity{}, fmt.Errorf("invalid precheck result: negative size %d", requiredBytes)
	}
	if requiredBytes == 0 {
		if configured.Cmp(MaxSnapshotTempSize) > 0 {
			return resource.Quantity{}, fmt.Errorf(
				"configured temp storage of %s exceeds the limit of %s",
				configured.String(), MaxSnapshotTempSize.String())
		}
		return configured, nil
	}

	step := snapshotTempSizeStep.Value()
	steps := requiredBytes / step
	if requiredBytes%step != 0 {
		steps++
	}
	size := resource.NewQuantity(steps*step, resource.BinarySI)
	if size.Cmp(MaxSnapshotTempSize) > 0 {
		return resource.Quantity{}, fmt.Errorf(
			"snapshot needs %s of temp storage (rounded up to %s), which exceeds the limit of %s",
			resource.NewQuantity(requiredBytes, resource.BinarySI).String(), size.String(), MaxSnapshotTempSize.String())
	}
	return *size, nil
}

// ErrInvalidPrecheckResult marks a precheck result that is present but
// unusable: the succeeded container's termination message cannot be parsed,
// or the Job's selector is malformed. Retrying will not change it, so the
// snapshot should fail.
//
// Any other error from SnapshotPrecheckResult is retryable and should be
// requeued. That includes API timeouts or throttling while listing pods, and
// a succeeded container that is not visible yet: the cached Job can report
// success before the Pod cache shows the container's termination status.
var ErrInvalidPrecheckResult = errors.New("invalid precheck result")

// SnapshotPrecheckResult reads the precheck result from the termination
// message of the Job's succeeded snapshot container. Errors wrapping
// ErrInvalidPrecheckResult mean the result is malformed; any other error,
// including no succeeded container being visible yet, is retryable.
func SnapshotPrecheckResult(ctx context.Context, c client.Client, j *batchv1.Job) (snapshottool.PrecheckResult, error) {
	var result snapshottool.PrecheckResult

	selector, err := metav1.LabelSelectorAsSelector(j.Spec.Selector)
	if err != nil {
		return result, fmt.Errorf("%w: convert selector: %w", ErrInvalidPrecheckResult, err)
	}
	var pods corev1.PodList
	if err := c.List(ctx, &pods, &client.ListOptions{
		LabelSelector: selector,
		Namespace:     j.Namespace,
	}); err != nil {
		return result, fmt.Errorf("get pods: %w", err)
	}

	for _, pod := range pods.Items {
		for _, status := range pod.Status.ContainerStatuses {
			if status.Name != CONTAINER_NAME_SNAPSHOT || status.State.Terminated == nil ||
				status.State.Terminated.ExitCode != 0 {
				continue
			}
			if err := json.Unmarshal([]byte(status.State.Terminated.Message), &result); err != nil {
				return result, fmt.Errorf("%w: parse precheck result %q: %w",
					ErrInvalidPrecheckResult, status.State.Terminated.Message, err)
			}
			return result, nil
		}
	}
	// Not ErrInvalidPrecheckResult: the Pod cache may lag behind the Job's
	// status. If the pods never appear, the Job's TTL removes it and the
	// reconciler starts a new precheck.
	return result, fmt.Errorf("no succeeded precheck container found yet for job %s", j.Name)
}

func findTempVolume(snapshot v1.StoreSnapshotSpec) (corev1.Volume, string, bool) {
	for _, volume := range snapshot.Container.Volumes {
		if volume.Ephemeral == nil {
			continue
		}
		for _, mount := range snapshot.Container.VolumeMounts {
			if mount.Name == volume.Name && mount.MountPath != "" {
				return volume, mount.MountPath, true
			}
		}
	}
	return corev1.Volume{}, "", false
}

// withTempVolumeSize returns a copy of volumes where the named ephemeral
// volume requests size. The spec's volumes are not changed.
func withTempVolumeSize(volumes []corev1.Volume, name string, size resource.Quantity) []corev1.Volume {
	out := make([]corev1.Volume, len(volumes))
	for i := range volumes {
		out[i] = *volumes[i].DeepCopy()
		if out[i].Name != name || out[i].Ephemeral == nil {
			continue
		}
		if out[i].Ephemeral.VolumeClaimTemplate == nil {
			out[i].Ephemeral.VolumeClaimTemplate = &corev1.PersistentVolumeClaimTemplate{}
		}
		requests := out[i].Ephemeral.VolumeClaimTemplate.Spec.Resources.Requests
		if requests == nil {
			requests = corev1.ResourceList{}
			out[i].Ephemeral.VolumeClaimTemplate.Spec.Resources.Requests = requests
		}
		requests[corev1.ResourceStorage] = size
		if limit, ok := out[i].Ephemeral.VolumeClaimTemplate.Spec.Resources.Limits[corev1.ResourceStorage]; ok && limit.Cmp(size) < 0 {
			out[i].Ephemeral.VolumeClaimTemplate.Spec.Resources.Limits[corev1.ResourceStorage] = size
		}
	}
	return out
}

func snapshotJob(store v1.Store, meta metav1.ObjectMeta, snapshot v1.StoreSnapshotSpec, tempSize string, subCommand string) *batchv1.Job {
	sharedProcessNamespace := true
	res := resource.MustParse(DEFAULT_TEMP_SIZE)
	tempDirMountPath := "/temp"
	tempVolume, mountPath, hasTempVolume := findTempVolume(snapshot)
	addDefaultTempDir := !hasTempVolume
	if hasTempVolume {
		tempDirMountPath = mountPath
	}

	// The precheck result overrides the configured temp size. The value was
	// validated when it was written to the status, so a parse error only means
	// someone edited the status: fall back to the configured size then.
	specVolumes := snapshot.Container.Volumes
	var tempQty *resource.Quantity
	if tempSize != "" {
		if qty, err := resource.ParseQuantity(tempSize); err == nil && qty.Sign() > 0 {
			tempQty = &qty
		}
	}
	if tempQty != nil {
		if addDefaultTempDir {
			res = *tempQty
		} else {
			specVolumes = withTempVolumeSize(specVolumes, tempVolume.Name, *tempQty)
			for _, volume := range specVolumes {
				if volume.Name == tempVolume.Name {
					tempVolume = volume
					break
				}
			}
		}
	}

	vm := snapshot.Container.VolumeMounts
	vm = append(vm, store.GetDatabaseTLSVolumeMounts()...)
	if addDefaultTempDir {
		vm = append(vm, corev1.VolumeMount{
			Name:      "tempdir",
			ReadOnly:  false,
			MountPath: tempDirMountPath,
		})
	}
	args := []string{
		subCommand,
		"--backup-file", snapshot.Path,
		"--tempdir", tempDirMountPath,
	}
	if addDefaultTempDir {
		args = append(args, "--temp-size", res.String())
	} else if qty, ok := ephemeralStorageRequest(tempVolume); ok {
		args = append(args, "--temp-size", qty.String())
	}
	// Add labels from meta
	// We sort the labels to ensure consistent ordering, so we don't trigger unnecessary job restarts due to label order changes
	if snapshotLabels := util.SnapshotLabelPairs(meta.Labels); len(snapshotLabels) > 0 {
		labelKeys := make([]string, 0, len(snapshotLabels))
		for key := range snapshotLabels {
			labelKeys = append(labelKeys, key)
		}
		sort.Strings(labelKeys)

		for _, key := range labelKeys {
			args = append(args, "--label", fmt.Sprintf("%s=%s", key, snapshotLabels[key]))
		}
	}

	containers := append(util.DefaultContainerSecurityContexts(snapshot.Container.ExtraContainers), corev1.Container{
		Name:            CONTAINER_NAME_SNAPSHOT,
		VolumeMounts:    vm,
		ImagePullPolicy: snapshot.Container.ImagePullPolicy,
		Image:           snapshot.Container.Image,
		SecurityContext: util.RestrictedContainerSecurityContext(),
		Args:            args,
		Env:             snapshot.GetEnv(store),
		Resources:       snapshot.Container.Resources,
	})

	volumes := append([]corev1.Volume{}, specVolumes...)
	volumes = append(volumes, store.GetDatabaseTLSVolumes()...)
	if addDefaultTempDir {
		volumes = append(volumes, corev1.Volume{
			Name: "tempdir",
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{
					SizeLimit: &res,
				},
			},
		})
	}

	labels := util.GetDefaultStoreSnapshotLabels(store, meta.Labels, meta.Name, subCommand)
	annotations := util.GetDefaultContainerSnapshotAnnotations(CONTAINER_NAME_SNAPSHOT, snapshot, meta.Namespace)

	job := &batchv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Job",
			APIVersion: "batch/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        util.SnapshotJobName(meta, subCommand),
			Namespace:   meta.Namespace,
			Labels:      labels,
			Annotations: annotations,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            &snapshot.MaxRetries,
			TTLSecondsAfterFinished: func(i int32) *int32 { return &i }(TTLSecondsAfterFinished),
			PodFailurePolicy:        snapshotNoSpaceFailurePolicy(),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      labels,
					Annotations: annotations,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName:            snapshot.Container.ServiceAccountName,
					ShareProcessNamespace:         &sharedProcessNamespace,
					Volumes:                       volumes,
					TopologySpreadConstraints:     snapshot.Container.TopologySpreadConstraints,
					TerminationGracePeriodSeconds: &snapshot.Container.TerminationGracePeriodSeconds,
					NodeSelector:                  snapshot.Container.NodeSelector,
					ImagePullSecrets:              snapshot.Container.ImagePullSecrets,
					EnableServiceLinks:            snapshot.Container.EnableServiceLinks,
					RestartPolicy:                 "Never",
					Containers:                    containers,
					SecurityContext:               util.DefaultPodSecurityContext(snapshot.Container.SecurityContext),
					InitContainers:                util.DefaultContainerSecurityContexts(snapshot.Container.InitContainers),
				},
			},
		},
	}

	return job
}

func ephemeralStorageRequest(volume corev1.Volume) (resource.Quantity, bool) {
	if volume.Ephemeral == nil || volume.Ephemeral.VolumeClaimTemplate == nil {
		return resource.Quantity{}, false
	}
	qty, ok := volume.Ephemeral.VolumeClaimTemplate.Spec.Resources.Requests[corev1.ResourceStorage]
	if ok && !qty.IsZero() {
		return qty, true
	}
	return resource.Quantity{}, false
}

func snapshotNoSpaceFailurePolicy() *batchv1.PodFailurePolicy {
	containerName := CONTAINER_NAME_SNAPSHOT
	return &batchv1.PodFailurePolicy{
		Rules: []batchv1.PodFailurePolicyRule{
			{
				Action: batchv1.PodFailurePolicyActionFailJob,
				OnExitCodes: &batchv1.PodFailurePolicyOnExitCodesRequirement{
					ContainerName: &containerName,
					Operator:      batchv1.PodFailurePolicyOnExitCodesOpIn,
					Values:        []int32{snapshottool.ExitCodeNoSpace},
				},
			},
		},
	}
}

func SnapshotJobName(snap metav1.ObjectMeta, subCommand string) string {
	return fmt.Sprintf("snapshot-%s-%s", subCommand, snap.Name)
}

func IsSnapshotJobCompleted(
	ctx context.Context,
	c client.Client,
	j *batchv1.Job,
) (bool, error) {
	state, err := IsJobContainerDone(ctx, c, j, CONTAINER_NAME_SNAPSHOT)
	if err != nil {
		return false, err
	}

	return state.IsDone(), nil
}
