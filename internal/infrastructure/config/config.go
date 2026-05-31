package config

import (
	"fmt"
	"net"
	"time"

	logconf "github.com/whicu-modules/logger/config"
)

type TelemetryConfig struct {
	ServiceName    string `yaml:"service_name" env:"SERVICE_NAME" env-required:"true"`
	ServiceVersion string `yaml:"service_version" env:"SERVICE_VERSION" env-required:"true"`
	Environment    string `yaml:"environment" env:"ENVIRONMENT" env-required:"true"`

	Exporter ExporterConfig `yaml:"exporter"`

	Sampler SamplerConfig `yaml:"sampler"`
	Metric  MetricConfig  `yaml:"metric"`
}

type ExporterConfig struct {
	Endpoint string `yaml:"endpoint" env:"OTEL_EXPORTER_ENDPOINT" env-required:"true"`

	Insecure bool `yaml:"insecure" env:"OTEL_EXPORTER_INSECURE" env-default:"false"`

	Compressor string `yaml:"compressor" env:"OTEL_EXPORTER_COMPRESSOR" env-default:""`

	Timeout time.Duration `yaml:"timeout" env:"OTEL_EXPORTER_TIMEOUT" env-default:"10s"`
}

type SamplerConfig struct {
	Type string `yaml:"type" env:"SAMPLER_TYPE" env-default:"always"`

	Ratio float64 `yaml:"ratio" env:"SAMPLER_RATIO" env-default:"1"`

	ParentBased bool `yaml:"parent_based" env:"SAMPLER_PARENT_BASED" env-default:"false"`
}

type MetricConfig struct {
	Interval time.Duration `yaml:"interval" env:"METRIC_INTERVAL" env-default:"60s"`
}

type AgentConfig struct {
	AI             AIConfig             `yaml:"ai"`
	Kafka          KafkaConfig          `yaml:"kafka"`
	Filter         FilterConfig         `yaml:"filtering"`
	Summarization  SummarizationConfig  `yaml:"summarization"`
	Prioritization PrioritizationConfig `yaml:"prioritization"`
	Grouping       GroupingConfig       `yaml:"grouping"`
	Logger         logconf.Config       `yaml:"logger"`
	DI             DI                   `yaml:"di"`
}

type AIConfig struct {
	Enable     bool   `yaml:"enable" env:"AI_ENABLE" env-default:"false"`
	Model      string `yaml:"model" env:"AI_MODEL" env-default:"llama3"`
	ServerURL  string `yaml:"server_url" env:"AI_SERVER_URL" env-default:"http://127.0.0.1:11434"`
	TimeoutSec int    `yaml:"timeout_sec" env:"AI_TIMEOUT_SEC" env-default:"120"`
}

type FilterConfig struct {
	StopURLs        []string `yaml:"stop_urls" env:"FILTER_STOP_URLS" env-default:""`
	StopWords       []string `yaml:"stop-words" env:"FILTER_WORDS" env-default:""`
	ExcludedAuthors []string `yaml:"excluded-authors" env:"FILTER_EXCLUDED_AUTHORS" env-default:""`
	MinLength       int      `yaml:"min-length" env:"FILTER_MIN_LENGTH" env-default:"0"`
}

type SummarizationConfig struct {
	Threshold int `yaml:"threshold" env:"SUMMARIZATION_THRESHOLD" env-default:"500"`
}

type PrioritizationConfig struct {
	HighKeywords []string `yaml:"high-keywords"`
	LowKeywords  []string `yaml:"low-keywords"`
}

type GroupingConfig struct {
	WindowMs int `yaml:"window-ms"`
}

type KafkaConfig struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-required:"true"`

	MaxRetries int `yaml:"max_retries" env:"KAFKA_MAX_RETRIES" env-default:"5"`

	Topic    string `yaml:"topic" env:"KAFKA_TOPIC" env-default:"link-updates"`
	SubTopic string `yaml:"sub_topic" env:"KAFKA_SUB_TOPIC" env-default:"link-updates-processed"`
	DLQTopic string `yaml:"dlq_topic" env:"KAFKA_DLQ_TOPIC" env-default:"link-updates.dlq"`

	SchemaRegistryURL string `yaml:"schema_registry_url" env:"KAFKA_SCHEMA_REGISTRY_URL" env-required:"true"`

	ConsumerGroup string `yaml:"consumer_group" env:"KAFKA_CONSUMER_GROUP" env-default:"link-tracker-group"`

	Relay RelayConfig `yaml:"relay"`

	Deduplication DeduplicationConfig `yaml:"deduplication"`
}

type RelayConfig struct {
	Interval  time.Duration `yaml:"interval" env:"RELAY_INTERVAL" env-default:"10s"`
	BatchSize int           `yaml:"batch_size" env:"RELAY_BATCH_SIZE" env-default:"100"`
	Timeout   time.Duration `yaml:"timeout" env:"RELAY_TIMEOUT" env-default:"5s"`

	MaxRetries      int           `yaml:"max_retries" env:"RELAY_MAX_RETRIES" env-default:"5"`
	Multiplier      float64       `yaml:"multiplier" env:"RELAY_MULTIPLIER" env-default:"2"`
	MaxInterval     time.Duration `yaml:"max_interval" env:"RELAY_MAX_INTERVAL" env-default:"30s"`
	InitialInterval time.Duration `yaml:"initial_interval" env:"RELAY_INITIAL_INTERVAL" env-default:"500ms"`
}

type DeduplicationConfig struct {
	Enabled bool `yaml:"enabled" env:"DEDUP_ENABLED" env-default:"true"`

	Timeout time.Duration `yaml:"timeout" env:"DEDUP_TIMEOUT" env-default:"5s"`

	CacheTTL time.Duration `yaml:"cache_ttl" env:"DEDUP_CACHE_TTL" env-default:"24h"`

	NumCounters int64 `yaml:"num_counters" env:"DEDUP_NUM_COUNTERS" env-default:"10000000"`

	MaxCost int64 `yaml:"max_cost" env:"DEDUP_MAX_COST" env-default:"1073741824"`

	BufferItems int64 `yaml:"buffer_items" env:"DEDUP_BUFFER_ITEMS" env-default:"64"`
}

type TelegramServerConfig struct {
	Server         ServerConfig  `yaml:"server"`
	Token          string        `env:"TELEGRAM_TOKEN" env-required:"true"`
	WorkerPool     WorkerPool    `yaml:"worker_pool"`
	Timeout        int           `yaml:"timeout" env:"TELEGRAM_TIMEOUT" env-default:"25"`
	ContextTimeout time.Duration `yaml:"context_timeout" env:"TELEGRAM_CONTEXT_TIMEOUT" env-default:"5s"`
	Client         ClientConfig  `yaml:"client"`
}

type WorkerPool struct {
	Workers   int `yaml:"workers" env:"WORKER_POOL_WORKERS" env-default:"64"`
	WorkerBuf int `yaml:"worker_buf" env:"WORKER_POOL_WORKER_BUF" env-default:"256"`
}

type StorageConfig struct {
	AccessType      string        `yaml:"access_type" env:"DB_ACCESS_TYPE" env-default:"SQL"`
	MigrationsDir   string        `yaml:"migrations_dir" env:"DB_MIGRATIONS_DIR" env-required:"true"`
	Host            string        `yaml:"host" env:"DB_HOST" env-required:"true"`
	Port            string        `yaml:"port" env:"DB_PORT" env-required:"true"`
	User            string        `yaml:"user" env:"DB_USER" env-required:"true"`
	Pass            string        `yaml:"pass" env:"DB_PASS" env-required:"true"`
	Name            string        `yaml:"name" env:"DB_NAME" env-required:"true"`
	Insecure        bool          `yaml:"insecure" env:"DB_INSECURE" env-default:"true"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"STORAGE_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"STORAGE_WRITE_TIMEOUT" env-default:"30s"`
	MaxOpenConns    int           `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS" env-default:"16"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS" env-default:"16"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"DB_CONN_MAX_LIFETIME" env-default:"30s"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"DB_CONN_MAX_IDLE_TIME" env-default:"30s"`
}

func (c StorageConfig) HostPort() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c StorageConfig) DSN() string {
	sslmode := "require"
	if c.Insecure {
		sslmode = "disable"
	}
	return "postgres://" + c.User + ":" + c.Pass + "@" + c.Host + ":" + c.Port + "/" + c.Name + "?sslmode=" + sslmode
}

// DI stores dependency injection lifecycle configuration.
type DI struct {
	StartTimeout time.Duration `yaml:"start_timeout" env:"START_TIMEOUT" env-default:"20s"`
	StopTimeout  time.Duration `yaml:"stop_timeout" env:"STOP_TIMEOUT" env-default:"30s"`
}

type ServerConfig struct {
	Host         string                `yaml:"host" env:"SERVER_HOST" env-default:"0.0.0.0"`
	Port         string                `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	ReadTimeout  time.Duration         `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout time.Duration         `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT" env-default:"30s"`
	IdleTimeout  time.Duration         `yaml:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" env-default:"30s"`
	Resistant    ServerResistantConfig `yaml:"resistant"`
}

func (c ServerConfig) HostPort() string {
	return net.JoinHostPort(c.Host, c.Port)
}

type ServerResistantConfig struct {
	RateLimit RateLimitConfig `yaml:"rate_limit"`
}

type RateLimitConfig struct {
	RPS         float64       `yaml:"rps"              env:"RATE_LIMIT_RPS"              env-default:"10"`
	Burst       int           `yaml:"burst"            env:"RATE_LIMIT_BURST"            env-default:"20"`
	TTL         time.Duration `yaml:"ttl"              env:"RATE_LIMIT_TTL"              env-default:"10m"`
	NumCounters int64         `yaml:"num_counters" env:"RATE_LIMIT_NUM_COUNTERS" env-default:"10000"`
	MaxCost     int64         `yaml:"max_cost"     env:"RATE_LIMIT_MAX_COST"     env-default:"1000"`
	BufferItems int64         `yaml:"buffer_items" env:"RATE_LIMIT_BUFFER_ITEMS" env-default:"64"`
}

type ClientConfig struct {
	TargetURL string                `yaml:"target_url" env:"CLIENT_TARGET_URL" env-required:"true"`
	Timeout   time.Duration         `yaml:"timeout" env:"CLIENT_TIMEOUT" env-default:"10s"`
	Resistant ClientResistantConfig `yaml:"resistant"`
}

type ClientResistantConfig struct {
	Retry          RetryConfig          `yaml:"retry"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}

type RetryStrategy string

const (
	StrategyConstant    RetryStrategy = "constant"
	StrategyExponential RetryStrategy = "exponential"
)

func (f *RetryStrategy) SetValue(s string) error {
	switch s {
	case string(StrategyConstant), string(StrategyExponential):
		*f = RetryStrategy(s)
		return nil
	default:
		return fmt.Errorf("invalid retry strategy: %s", s)
	}
}

type RetryConfig struct {
	Strategy        RetryStrategy `yaml:"strategy" env-default:"constant"` // constant, exponential
	Attempts        uint          `yaml:"attempts"         env:"CLIENT_RETRY_ATTEMPTS"         env-default:"3"`
	Delay           time.Duration `yaml:"delay"            env:"CLIENT_RETRY_DELAY"            env-default:"500ms"`
	RetryableStatus []int         `yaml:"retryable_status" env:"CLIENT_RETRY_RETRYABLE_STATUS" env-default:"500,502,503,504"`
}

type CircuitBreakerConfig struct {
	MaxRequests          uint32        `yaml:"max_requests"           env:"CLIENT_CB_MAX_REQUESTS"           env-default:"3"`
	Interval             time.Duration `yaml:"interval"               env:"CLIENT_CB_INTERVAL"               env-default:"60s"`
	BucketPeriod         time.Duration `yaml:"bucket_period"          env:"CLIENT_CB_BUCKET_PERIOD"          env-default:"10s"`
	Timeout              time.Duration `yaml:"timeout"                env:"CLIENT_CB_TIMEOUT"                env-default:"30s"`
	FailureRateThreshold float64       `yaml:"failure_rate_threshold" env:"CLIENT_CB_FAILURE_RATE_THRESHOLD" env-default:"0.5"`
	MinRequests          uint32        `yaml:"min_requests"           env:"CLIENT_CB_MIN_REQUESTS"           env-default:"5"`
}

type ScrapperServiceConfig struct {
	Server        ServerConfig        `yaml:"server"`
	Client        ClientConfig        `yaml:"client"`
	Scheduler     SchedulerConfig     `yaml:"scheduler"`
	GitHub        GitHubConfig        `yaml:"github"`
	StackOverflow StackOverflowConfig `yaml:"stackoverflow"`
}

type SchedulerConfig struct {
	Interval      time.Duration `yaml:"interval" env:"SCHEDULER_INTERVAL" env-default:"60s"`
	ClientTimeout time.Duration `yaml:"client_timeout" env:"SCHEDULER_CLIENT_TIMEOUT" env-default:"60s"`
	PageSize      int           `yaml:"page_size" env:"SCHEDULER_PAGE_SIZE" env-default:"500"`
	WorkerPool    WorkerPool    `yaml:"worker_pool"`
}

type GitHubConfig struct {
	Token string `env:"GITHUB_TOKEN" env-default:""`
}

type StackOverflowConfig struct {
	Token string `env:"STACKOVERFLOW_TOKEN" env-default:""`
}

type ValkeyCacheConfig struct {
	Enabled bool `yaml:"enabled" env:"VALKEY_ENABLED" env-default:"true"`
	CSC     bool `yaml:"csc" env:"VALKEY_CSC" env-default:"true"`

	Addresses []string `yaml:"addresses" env:"VALKEY_ADDRESSES" env-default:""`

	TTL time.Duration `yaml:"ttl" env:"VALKEY_TTL" env-default:"30s"`

	KeyPrefix string `yaml:"key_prefix" env:"VALKEY_KEY_PREFIX" env-default:"scrapper:links"`
}

type BotConfig struct {
	Kafka          KafkaConfig          `yaml:"kafka"`
	TelegramServer TelegramServerConfig `yaml:"telegram_server"`
	Telemetry      TelemetryConfig      `yaml:"telemetry"`
	Logger         logconf.Config       `yaml:"logger"`
	DI             DI                   `yaml:"di"`
}

type ScrapperConfig struct {
	Kafka           KafkaConfig           `yaml:"kafka"`
	ScrapperService ScrapperServiceConfig `yaml:"scrapper_service"`
	Cache           ValkeyCacheConfig     `yaml:"cache"`
	Telemetry       TelemetryConfig       `yaml:"telemetry"`
	Logger          logconf.Config        `yaml:"logger"`
	DI              DI                    `yaml:"di"`
	Storage         StorageConfig         `yaml:"storage"`
}
