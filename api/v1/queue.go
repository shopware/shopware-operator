package v1

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopware/shopware-operator/internal/secret/keys"
	corev1 "k8s.io/api/core/v1"
)

const (
	WorkerAdapterBuiltin = "builtin"
	WorkerAdapterRedis   = "redis"
	WorkerAdapterSQS     = "sqs"

	messengerTransportDSNEnv     = "MESSENGER_TRANSPORT_DSN"
	messengerConsumerNameEnv     = "MESSENGER_CONSUMER_NAME"
	messengerSQSAccessKeyIDEnv   = "MESSENGER_SQS_ACCESS_KEY_ID"
	messengerSQSSecretKeyEnv     = "MESSENGER_SQS_SECRET_ACCESS_KEY"
	messengerSQSVisibilityEnv    = "MESSENGER_SQS_VISIBILITY_TIMEOUT"
	defaultSQSEndpoint           = "default"
	defaultSQSQueueName          = "messages"
	defaultRedisMessengerDSNTmpl = "redis://%s:%d/messages/symfony/$(" + messengerConsumerNameEnv + ")?auto_setup=true&serializer=1&stream_max_entries=0&dbindex=%d"
)

// +kubebuilder:object:generate=false
type QueueTransport interface {
	EnvVars() []corev1.EnvVar
}

func (s *Store) WorkerTransport() QueueTransport {
	worker := s.Spec.Worker
	switch worker.Adapter {
	case WorkerAdapterRedis:
		return RedisQueue{RedisSpec: worker.RedisSpec}
	case WorkerAdapterSQS:
		return SQSQueue{SQSSpec: worker.SQS, StoreSecretName: s.GetSecretName()}
	default:
		return nil
	}
}

type RedisQueue struct {
	RedisSpec
}

func (r RedisQueue) DSN() string {
	if r.RedisDSN != "" {
		return r.RedisDSN
	}
	return fmt.Sprintf(defaultRedisMessengerDSNTmpl, r.RedisHost, r.RedisPort, r.RedisIndex)
}

func (r RedisQueue) EnvVars() []corev1.EnvVar {
	return []corev1.EnvVar{
		{
			Name: messengerConsumerNameEnv,
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					APIVersion: "v1",
					FieldPath:  "metadata.name",
				},
			},
		},
		{
			Name:  messengerTransportDSNEnv,
			Value: r.DSN(),
		},
	}
}

// +kubebuilder:validation:XValidation:rule="(has(self.dsn) && size(self.dsn) > 0) || has(self.dsnSecretRef) || (has(self.accessKeyRef) == has(self.secretAccessKeyRef))",message="accessKeyRef and secretAccessKeyRef must both be set when not using dsn or dsnSecretRef"
type SQSSpec struct {
	// +kubebuilder:description="Full symfony messenger SQS DSN. Takes precedence over all other fields."
	DSN string `json:"dsn,omitempty"`
	// +kubebuilder:description="Secret key holding the full symfony messenger SQS DSN. Takes precedence over all fields except dsn."
	DSNSecretRef *SecretRef `json:"dsnSecretRef,omitempty"`

	// +kubebuilder:description="SQS endpoint as host[:port]. Leave empty to use the AWS endpoint of the region. Set it for any SQS compatible service."
	Endpoint string `json:"endpoint,omitempty"`
	Region   string `json:"region,omitempty"`
	Account  string `json:"account,omitempty"`
	// +kubebuilder:default=messages
	QueueName string `json:"queueName,omitempty"`
	// +kubebuilder:example=sslmode=disable&auto_setup=false
	Options string `json:"options,omitempty"`

	// +kubebuilder:description="Secret key holding the access key id. The value must be URL encoded."
	AccessKeyRef *SecretRef `json:"accessKeyRef,omitempty"`
	// +kubebuilder:description="Secret key holding the secret access key. The value must be URL encoded."
	SecretAccessKeyRef *SecretRef `json:"secretAccessKeyRef,omitempty"`

	// +kubebuilder:description="Seconds a received message stays invisible to other workers. Must be longer than the slowest message handler, or longer than worker.keepalive when keepalive is enabled."
	// +kubebuilder:default=30
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=43200
	VisibilityTimeout int32 `json:"visibilityTimeout,omitempty"`
}

func refIsSet(ref *SecretRef) bool {
	return ref != nil && ref.IsSet()
}

func (s SQSSpec) UsesDSNSecret() bool {
	return s.DSN == "" && refIsSet(s.DSNSecretRef)
}

func (s SQSSpec) UsesCredentials() bool {
	return s.DSN == "" && !s.UsesDSNSecret() && refIsSet(s.AccessKeyRef) && refIsSet(s.SecretAccessKeyRef)
}

func (s SQSSpec) DSNValue() string {
	if s.DSN != "" {
		return s.DSN
	}

	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = defaultSQSEndpoint
	}

	queueName := s.QueueName
	if queueName == "" {
		queueName = defaultSQSQueueName
	}

	path := "/" + queueName
	if s.Account != "" {
		path = "/" + s.Account + path
	}

	userInfo := ""
	if s.UsesCredentials() {
		userInfo = fmt.Sprintf("$(%s):$(%s)@", messengerSQSAccessKeyIDEnv, messengerSQSSecretKeyEnv)
	}

	query := make([]string, 0, 2)
	if s.Region != "" {
		query = append(query, "region="+s.Region)
	}
	if options := strings.TrimPrefix(s.Options, "?"); options != "" {
		query = append(query, options)
	}

	dsn := "sqs://" + userInfo + endpoint + path
	if len(query) > 0 {
		dsn += "?" + strings.Join(query, "&")
	}
	return dsn
}

// +kubebuilder:object:generate=false
type SQSQueue struct {
	SQSSpec
	StoreSecretName string
}

func (q SQSQueue) EnvVars() []corev1.EnvVar {
	return append(q.transportEnvVars(), q.visibilityTimeoutEnvVars()...)
}

func (q SQSQueue) visibilityTimeoutEnvVars() []corev1.EnvVar {
	if q.VisibilityTimeout <= 0 {
		return []corev1.EnvVar{}
	}

	return []corev1.EnvVar{
		{
			Name:  messengerSQSVisibilityEnv,
			Value: strconv.Itoa(int(q.VisibilityTimeout)),
		},
	}
}

func (q SQSQueue) transportEnvVars() []corev1.EnvVar {
	if q.UsesDSNSecret() {
		return []corev1.EnvVar{
			{
				Name:      messengerTransportDSNEnv,
				ValueFrom: q.storeSecretSource(keys.SQSDSN),
			},
		}
	}

	envVars := make([]corev1.EnvVar, 0, 3)
	if q.UsesCredentials() {
		envVars = append(envVars,
			corev1.EnvVar{
				Name:      messengerSQSAccessKeyIDEnv,
				ValueFrom: q.storeSecretSource(keys.SQSAccessKeyID),
			},
			corev1.EnvVar{
				Name:      messengerSQSSecretKeyEnv,
				ValueFrom: q.storeSecretSource(keys.SQSSecretAccessKey),
			},
		)
	}

	return append(envVars, corev1.EnvVar{
		Name:  messengerTransportDSNEnv,
		Value: q.DSNValue(),
	})
}

func (q SQSQueue) storeSecretSource(key string) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{
		SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{
				Name: q.StoreSecretName,
			},
			Key: key,
		},
	}
}
