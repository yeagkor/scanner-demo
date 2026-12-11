package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	LogLevel string `yaml:"log_level" env-default:"info"`

	DbConfig DatabaseConfig `yaml:"db_config" env-required:"true"`

	InternalSecretName    string                     `yaml:"internal_secret_name" env-required:"true"`
	AccessKeyName         string                     `yaml:"access_key_name" env-required:"true"`
	RefreshKeyName        string                     `yaml:"refresh_key_name" env-required:"true"`
	TotpEncryptionKeyName string                     `yaml:"totp_encryption_key_name" env-required:"true"`
	AccessTokenTTL        time.Duration              `yaml:"access_token_ttl" env-required:"true"`
	RefreshTokenTTL       time.Duration              `yaml:"refresh_token_ttl" env-required:"true"`
	MaxActiveSessions     int                        `yaml:"max_active_sessions" env-required:"true"`
	Limits                LimitsConfig               `yaml:"limits" env-required:"true"`
	Password              PasswordConfig             `yaml:"password" env-required:"true"`
	PendingRegistration   PendingRegistrationConfig  `yaml:"pending_registration" env-required:"true"`
	PendingReset          PendingResetConfig         `yaml:"pending_reset" env-required:"true"`
	PendingTotpEnabling   PendingTotpEnablingConfig  `yaml:"pending_totp_enabling" env-required:"true"`
	PendingTotpDisabling  PendingTotpDisablingConfig `yaml:"pending_totp_disabling" env-required:"true"`
	PendingTelegramLink   PendingTelegramLink        `yaml:"pending_telegram_link" env-required:"true"`
	RegistrationCode      RegistrationCodeConfig     `yaml:"registration_code" env-required:"true"`
	FailsLimiter          FailsLimiterConfig         `yaml:"fails_limiter" env-required:"true"`
	SMTP                  SMTPConfig                 `yaml:"smtp" env-required:"true"`
	GRPC                  GRPCConfig                 `yaml:"grpc" env-required:"true"`
	Clients               ClientsConfig              `yaml:"clients" env-required:"true"`
}

type DatabaseConfig struct {
	User              string        `yaml:"user" env-required:"true"`
	Password          string        `yaml:"password" env-required:"true"`
	Host              string        `yaml:"host" env-required:"true"`
	Port              string        `yaml:"port" env-required:"true"`
	Database          string        `yaml:"database" env-required:"true"`
	DbMaxOpenConns    int           `yaml:"db_max_open_conns" env-required:"true"`
	DbMaxIdleConns    int           `yaml:"db_max_idle_conns" env-required:"true"`
	DbConnMaxLifeTime time.Duration `yaml:"db_conn_max_life_time" env-required:"true"`
	DbConnMaxIdleTime time.Duration `yaml:"db_conn_max_idle_time" env-required:"true"`
}

type LimitsConfig struct {
	MaxSessionsLimitName string `yaml:"max_sessions_limit_name" env-required:"true"`
}

type PasswordConfig struct {
	HashCost int `yaml:"hash_cost" env-default:"10"`
}

type PendingRegistrationConfig struct {
	Ttl           time.Duration `yaml:"ttl" env-default:"1h"`
	ResendTimeout time.Duration `yaml:"resend_timeout" env-required:"true"`
	MaxAttempts   int           `yaml:"max_attempts" env-default:"5"`
	MaxResends    int           `yaml:"max_resends" env-default:"5"`
}

type PendingResetConfig struct {
	Ttl     time.Duration `yaml:"ttl" env-default:"15m"`
	BaseURL string        `yaml:"base_url" env-required:"true"`
}

type PendingTotpEnablingConfig struct {
	Issuer        string        `yaml:"issuer" env-required:"true"`
	Ttl           time.Duration `yaml:"ttl" env-default:"15m"`
	ResendTimeout time.Duration `yaml:"resend_timeout" env-required:"true"`
	CodeTTL       time.Duration `yaml:"code_ttl" env-required:"true"`
	CodeLength    int           `yaml:"code_length" env-required:"true"`
	MaxAttempts   int           `yaml:"max_attempts" env-default:"5"`
	MaxResends    int           `yaml:"max_resends" env-default:"5"`
}

type PendingTotpDisablingConfig struct {
	Ttl           time.Duration `yaml:"ttl" env-default:"15m"`
	ResendTimeout time.Duration `yaml:"resend_timeout" env-required:"true"`
	CodeTTL       time.Duration `yaml:"code_ttl" env-required:"true"`
	CodeLength    int           `yaml:"code_length" env-required:"true"`
	MaxAttempts   int           `yaml:"max_attempts" env-default:"5"`
	MaxResends    int           `yaml:"max_resends" env-default:"5"`
}

type PendingTelegramLink struct {
	Ttl time.Duration `yaml:"ttl" env-default:"15m"`
}

type RegistrationCodeConfig struct {
	Ttl    time.Duration `yaml:"ttl" env-required:"true"`
	Length int           `yaml:"length" env-default:"6"`
}

type FailsLimiterConfig struct {
	MaxFailsInWindow int           `yaml:"max_fails_in_window" env-required:"true"`
	WindowDuration   time.Duration `yaml:"window_duration" env-required:"true"`
	BanTime          time.Duration `yaml:"ban_time" env-required:"true"`
	CleanupInterval  time.Duration `yaml:"cleanup_interval" env-required:"true"`
}

type SMTPConfig struct {
	UseTestWorker bool   `yaml:"use_test_worker"`
	SMTPHost      string `yaml:"smtp_host" env-required:"true"`
	SMTPPort      string `yaml:"smtp_port" env-required:"true"`
	Username      string `yaml:"username" env-required:"true"`
	Password      string `yaml:"password" env-required:"true"`
	FromEmail     string `yaml:"from_email" env-required:"true"`
	FromName      string `yaml:"from_name" env-required:"true"`
}

type GRPCConfig struct {
	Host    string        `yaml:"host" env-default:"127.0.0.1"`
	Port    int           `yaml:"port" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-default:"10h"`
}

type ClientsConfig struct {
	Subscription Client `yaml:"subscription" env-required:"true"`
	Referral     Client `yaml:"referral" env-required:"true"`
}

type Client struct {
	Address string        `yaml:"address" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-required:"true"`
}

func MustLoad() *Config {
	path := fetchConfigPath()
	return MustLoadByPath(path)
}

func MustLoadByPath(path string) *Config {
	if path == "" {
		panic("config path is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config path does not exist: " + path)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic("failed to read config: " + err.Error())
	}

	return &cfg
}

func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config", "", "config file path")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}
	return res
}
