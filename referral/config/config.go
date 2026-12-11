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

	BaseURL string `yaml:"base_url" env-required:"true"`

	Percent                   int           `yaml:"percent" env-required:"true"`
	MaxRefereeDiscountPercent int           `yaml:"max_referee_discount_percent" env-required:"true"`
	CheckEarningInterval      time.Duration `yaml:"check_earning_interval" env-required:"true"`
	CheckEarningLimit         int           `yaml:"check_earning_limit" env-required:"true"`
	EarningAvailableAfter     time.Duration `yaml:"earning_available_after" env-required:"true"`

	MinWithdrawalAmountUSD   float64             `yaml:"min_withdrawal_amount_usd" env-required:"true"`
	MaxWithdrawalAmountUSD   float64             `yaml:"max_withdrawal_amount_usd" env-required:"true"`
	WithdrawalNetworksByCoin map[string][]string `yaml:"withdrawal_networks_by_coin" env-required:"true"`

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

type GRPCConfig struct {
	Host    string        `yaml:"host" env-default:"127.0.0.1"`
	Port    int           `yaml:"port" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-default:"10h"`
}

type ClientsConfig struct {
	Auth Client `yaml:"auth" env-required:"true"`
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
