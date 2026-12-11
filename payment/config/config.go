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

	InternalSecretName string `yaml:"internal_secret_name" env-required:"true"`

	CheckPaymentTickerInterval time.Duration             `yaml:"check_payment_ticker_interval" env-required:"true"`
	CheckPaymentInterval       time.Duration             `yaml:"check_payment_interval" env-required:"true"`
	Providers                  map[string]ProviderConfig `yaml:"providers" env-required:"true"`

	HandleOutboxInterval time.Duration `yaml:"handle_outbox_interval" env-required:"true"`
	OutboxLimit          int           `yaml:"outbox_limit" env-required:"true"`

	GRPC    GRPCConfig    `yaml:"grpc" env-required:"true" `
	Clients ClientsConfig `yaml:"clients" env-required:"true"`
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

type ProviderConfig struct {
	Name string `yaml:"name" env-required:"true"`

	CheckPaymentsLimit int `yaml:"check_payments_limit"`
}

type GRPCConfig struct {
	Host    string        `yaml:"host" env-default:"127.0.0.1"`
	Port    int           `yaml:"port" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-default:"10h"`
}

type ClientsConfig struct {
	Referral     Client `yaml:"referral" env-required:"true"`
	Auth         Client `yaml:"auth" env-required:"true"`
	Subscription Client `yaml:"subscription" env-required:"true"`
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
