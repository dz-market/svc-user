package config

import (
	"log/slog"
	"time"

	pconfig "github.com/dz-market/platform/config"
)

type Config struct {
	ServiceName string `validate:"required" yaml:"service_name"`

	GRPC     GRPC     `yaml:"grpc"`
	Postgres Postgres `yaml:"postgres"`
	Kafka    Kafka    `yaml:"kafka"`
	Health   Health   `yaml:"health"`
	Log      Log      `yaml:"log"`
}

type GRPC struct {
	Addr            string           `validate:"required"                          yaml:"addr"`
	Reflection      bool             `yaml:"reflection"`
	MaxRecvMsgSize  pconfig.ByteSize `validate:"required,minsize=1KB,maxsize=64MB" yaml:"max_recv_msg_size"`
	ShutdownTimeout time.Duration    `validate:"required"                          yaml:"shutdown_timeout"`

	Keepalive Keepalive `yaml:"keepalive"`
}

type Keepalive struct {
	MaxConnectionAge      time.Duration `validate:"required" yaml:"max_connection_age"`
	MaxConnectionAgeGrace time.Duration `validate:"required" yaml:"max_connection_age_grace"`
}

type Postgres struct {
	DSN               string        `validate:"required"               yaml:"dsn"`
	MaxConns          int32         `validate:"gt=0"                   yaml:"max_conns"`
	MinConns          int32         `validate:"gt=0,ltefield=MaxConns" yaml:"min_conns"`
	MaxConnLifetime   time.Duration `validate:"gt=0"                   yaml:"max_conn_lifetime"`
	MaxConnIdleTime   time.Duration `validate:"gt=0"                   yaml:"max_conn_idle_time"`
	HealthCheckPeriod time.Duration `validate:"gt=0"                   yaml:"health_check_period"`
	ConnectTimeout    time.Duration `validate:"gt=0"                   yaml:"connect_timeout"`
	PingTimeout       time.Duration `validate:"gt=0"                   yaml:"ping_timeout"`
}

type Kafka struct {
	Brokers  []string `validate:"required,min=1,dive,required" yaml:"brokers"`
	Consumer Consumer `yaml:"consumer"`
}

type Consumer struct {
	MinRetryDelay time.Duration `validate:"gt=0"                        yaml:"min_retry_delay"`
	MaxRetryDelay time.Duration `validate:"gt=0,gtefield=MinRetryDelay" yaml:"max_retry_delay"`
	CommitTimeout time.Duration `validate:"gt=0"                        yaml:"commit_timeout"`
	BatchTimeout  time.Duration `validate:"gt=0"                        yaml:"batch_timeout"`
}

type Health struct {
	Period            time.Duration `validate:"gt=0"  yaml:"period"`
	Timeout           time.Duration `validate:"gt=0"  yaml:"timeout"`
	FailureThreshold  int           `validate:"gte=0" yaml:"failure_threshold"`
	RecoveryThreshold int           `validate:"gte=0" yaml:"recovery_threshold"`
}

type Log struct {
	Level  slog.Level `yaml:"level"`
	Format string     `validate:"required,oneof=json text" yaml:"format"`
}
