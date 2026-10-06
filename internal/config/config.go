package config

import (
	"time"
)

// CertificateSecretRef identifies a Kubernetes TLS Secret to expose through
// the /api/v1/certificates endpoint.
type CertificateSecretRef struct {
	SecretName string `json:"secretName" yaml:"secretName"`
	Namespace  string `json:"namespace,omitempty" yaml:"namespace,omitempty"`
}

type Config struct {
	PollInterval         time.Duration
	Endpoint             string
	Namespace            string
	MaxBackoff           time.Duration
	LeaderEnabled        bool
	LeaseLockName        string
	LeaseLockNamespace   string
	LeaseDuration        time.Duration
	RenewDeadline        time.Duration
	RetryPeriod          time.Duration
	ReadOnly             bool
	StandaloneHTTPOnly   bool
	LogTraefikConfig     bool
	LogConfigPreview     bool
	OnLoseBehavior       string
	MaxConfigLogBytes    int
	IngressClass         string
	IngressClassProvided bool
	ManagedAnnoKey       string
	ManagedAnnoValue     string
	ManagedLabelKey      string
	ManagedLabelValue    string
	SSAForce             bool

	TraefikInstanceLabelKey   string
	TraefikInstanceLabelValue string

	IngressClassLabelVerifyInterval time.Duration
	IngressClassLabelStrict         bool

	ConfigFile string

	FetchTimeout         time.Duration
	FetchLogInterval     time.Duration
	AuthHeader           string
	CAFile               string
	ClientCertFile       string
	ClientKeyFile        string
	TLSSkipVerify        bool
	MaxResponseBodyBytes int64

	HTTPMaxIdleConns        int
	HTTPMaxIdleConnsPerHost int
	HTTPIdleConnTimeout     time.Duration

	ClientQPS   float64
	ClientBurst int

	ReconcileParallel bool
	ReconcileMax      int

	GCWorkers        int
	GCGracePeriod    time.Duration
	GCGraceQueueSize int

	TraefikLBURL    string
	TraefikLBIP     string
	TraefikLBScheme string
	TraefikLBPort   string

	// GatewayService* name the Kubernetes Service in the controller's own
	// namespace that serves the Pangolin app frontend/gateway (e.g. browser
	// SSH /gateway/ssh which the app itself terminates). Used to synthesize a
	// Traefik v3-valid weighted backend when Pangolin emits an empty
	// loadBalancer.servers list for a service (browser gateway resources).
	// Leave unset ("") to keep the empty spec as-is instead of synthesizing.
	GatewayServiceName string
	GatewayServicePort int

	// NewtGatewayService* name the Kubernetes Service that fronts the newt
	// connector's browser-gateway listener (a same-pod relay sidecar bridging
	// the connector port to a routable one). Pangolin emits browser-gateway
	// resources on newt sites with loadBalancer.servers holding RAW-IP URLs
	// (http://<newt-tunnel-ip>:39999); those are rewritten to a Traefik
	// v3-valid weighted backend referencing this Service. Leave the name unset
	// ("") to keep raw-IP loadBalancers as-is instead of rewriting them.
	NewtGatewayServiceName      string
	NewtGatewayServiceNamespace string
	NewtGatewayServicePort      int

	MetricsAddr              string
	DisableLivez             bool
	EnablePprof              bool
	MetricsTLSCertFile       string
	MetricsTLSKeyFile        string
	MetricsPlaintextOK       bool
	MetricsReadHeaderTimeout time.Duration
	AllowInsecureHTTP        bool

	CertificateSecrets []CertificateSecretRef
}

func LoadFromEnv() *Config {
	cfg := newDefaults()
	markIngressClassProvided(cfg)
	populateInstanceLabelFromEnv(cfg)
	mergeConfigFile(cfg)
	cfg.normalize()
	return cfg
}
