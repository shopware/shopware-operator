package v1

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/shopware/shopware-operator/internal/secret/keys"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
)

type S3BucketAuth struct {
	AccessKeyRef       SecretRef `json:"accessKeyRef,omitempty"`
	SecretAccessKeyRef SecretRef `json:"secretAccessKeyRef,omitempty"`
}

type (
	SnapshotState string
)

type StoreSnapshotSpec struct {
	StoreNameRef string `json:"storeNameRef"`

	// +kubebuilder:validation:Pattern="^(s3://[a-z0-9.-]+(/[a-zA-Z0-9._-]+)*)|(\\.?(/[^/ ]+)+)$"
	// +kubebuilder:validation:Required
	// +kubebuilder:example="s3://my-bucket-name/optional/path"
	// +kubebuilder:example="/optional/local/path"
	// +kubebuilder:description="The destination path where the snapshot will be stored. This can be either a local filesystem path (e.g., /backups/snapshot.zip) or an S3 URI (e.g., s3://my-bucket-name/optional/backup.zip)."
	Path string `json:"path"`

	// +kubebuilder:description="Used for access to the s3 buckets of the shop and also used when storing to a snapshot to s3"
	S3BucketAuth S3BucketAuth `json:"s3BucketAuth,omitempty"`

	// +kubebuilder:default=3
	MaxRetries int32 `json:"maxRetries,omitempty"`

	// The Image gets replaces with the tag of the crd
	// +kubebuilder:default={image: "ghcr.io/shopware/shopware-operator-snapshot:main", terminationGracePeriodSeconds: 30}
	Container ContainerSpec `json:"container,omitempty"`
}

type StoreSnapshotStatus struct {
	State                     SnapshotState `json:"state,omitempty"`
	CompletedAt               metav1.Time   `json:"completed,omitempty"`
	Message                   string        `json:"message,omitempty"`
	Duration                  metav1.Time   `json:"duration,omitempty"`
	TerminationMessageFromJob string        `json:"terminationMessageFromJob,omitempty"`
	// TempSize is the temp volume size the storage precheck computed for the
	// snapshot Job (rounded up to the next 10Gi). Empty until the precheck ran.
	TempSize            string `json:"tempSize,omitempty"`
	StoreConditionsList `json:",inline"`
}

const (
	SnapshotStateEmpty     SnapshotState = ""
	SnapshotStatePending   SnapshotState = "pending"
	SnapshotStateRunning   SnapshotState = "running"
	SnapshotStateFailed    SnapshotState = "failed"
	SnapshotStateSucceeded SnapshotState = "succeeded"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:validation:XValidation:rule="size(self.metadata.name) <= 63",message="metadata.name must be at most 63 characters"
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:resource:shortName=store-snap-create
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=".status.state"
// +kubebuilder:printcolumn:name="Message",type=string,JSONPath=".status.message"
// +kubebuilder:printcolumn:name="Completed",type="date",JSONPath=".status.completed"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

type StoreSnapshotCreate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   StoreSnapshotSpec   `json:"spec,omitempty"`
	Status StoreSnapshotStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

type StoreSnapshotCreateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []StoreSnapshotCreate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&StoreSnapshotCreate{}, &StoreSnapshotCreateList{})
}

// GetObjectMeta implements SnapshotResource interface
func (s *StoreSnapshotCreate) GetObjectMeta() metav1.Object {
	return s
}

func (s *StoreSnapshotCreate) GetRuntimeObject() runtime.Object {
	return s
}

// GetSpec implements SnapshotResource interface
func (s *StoreSnapshotCreate) GetSpec() StoreSnapshotSpec {
	return s.Spec
}

// GetStatus implements SnapshotResource interface
func (s *StoreSnapshotCreate) GetStatus() *StoreSnapshotStatus {
	return &s.Status
}

func (s *StoreSnapshotStatus) IsState(states ...SnapshotState) bool {
	return slices.Contains(states, s.State)
}

func (s StoreSnapshotSpec) GetEnv(store Store) []corev1.EnvVar {
	var statusValue string
	js, err := json.Marshal(store.Status)
	if err != nil {
		statusValue = fmt.Sprintf("{'error': '%s'}", err.Error())
	} else {
		statusValue = string(js)
	}

	env := []corev1.EnvVar{
		{
			Name:  "META_STORE_STATE",
			Value: statusValue,
		},
		{
			Name: "DB_HOST",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: store.Spec.SecretName,
					},
					Key: keys.DatabaseHost,
				},
			},
		},
		{
			Name: "DB_PASSWORD",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: store.Spec.SecretName,
					},
					Key: keys.DatabasePassword,
				},
			},
		},
		{
			Name: "DB_USER",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: store.Spec.SecretName,
					},
					Key: keys.DatabaseUser,
				},
			},
		},
		{
			Name:  "DB_DATABASE",
			Value: store.Spec.Database.Name,
		},
		{
			Name:  "AWS_ENDPOINT",
			Value: strings.ReplaceAll(store.Spec.S3Storage.EndpointURL, "https://", ""),
		},
		{
			Name:  "AWS_PRIVATE_BUCKET",
			Value: store.Spec.S3Storage.PrivateBucketName,
		},
		{
			Name:  "AWS_PUBLIC_BUCKET",
			Value: store.Spec.S3Storage.PublicBucketName,
		},
	}
	if store.Spec.S3Storage.Region != "" {
		env = append(env,
			corev1.EnvVar{Name: "AWS_REGION", Value: store.Spec.S3Storage.Region},
			corev1.EnvVar{Name: "AWS_DEFAULT_REGION", Value: store.Spec.S3Storage.Region},
		)
	}

	if s.S3BucketAuth.AccessKeyRef.Name != "" {
		env = append(env, corev1.EnvVar{
			Name: "AWS_ACCESS_KEY_ID",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: s.S3BucketAuth.AccessKeyRef.Name,
					},
					Key: s.S3BucketAuth.AccessKeyRef.Key,
				},
			},
		})
	}

	if store.Spec.Database.TLS.SecretName != "" {
		env = append(env, corev1.EnvVar{Name: "DB_SSL_CA", Value: DatabaseTLSCAFile})
		if store.Spec.Database.TLS.ClientCertificate {
			env = append(env,
				corev1.EnvVar{Name: "DB_SSL_CERT", Value: DatabaseTLSCertFile},
				corev1.EnvVar{Name: "DB_SSL_KEY", Value: DatabaseTLSKeyFile},
			)
		}
		if store.Spec.Database.TLS.DontVerifyServerCertificate {
			env = append(env, corev1.EnvVar{Name: "DB_SSL_DONT_VERIFY_SERVER_CERT", Value: "true"})
		}
	}

	if s.S3BucketAuth.AccessKeyRef.Name != "" {
		env = append(env, corev1.EnvVar{
			Name: "AWS_SECRET_ACCESS_KEY",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: s.S3BucketAuth.SecretAccessKeyRef.Name,
					},
					Key: s.S3BucketAuth.SecretAccessKeyRef.Key,
				},
			},
		})
	}

	return env
}
