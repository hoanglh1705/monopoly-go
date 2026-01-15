package config

import (
	"bytes"
	"strings"

	_ "embed"

	"github.com/spf13/viper"
)

const (
	EnvDev    = "dev"
	EnvUat    = "uat"
	EnvLambda = "lambda"
	EnvLocal  = "local"
)

//go:embed config.yaml
var defaultConfig []byte

var NonProductionEnvironments = []string{EnvDev, EnvUat, EnvLambda, EnvLocal}

type (
	Config struct {
		Env             string            `mapstructure:"env"`
		App             string            `mapstructure:"app"`
		LogLevel        string            `mapstructure:"log_level"`
		Debug           bool              `mapstructure:"debug"`
		DBUrl           string            `mapstructure:"db_url"`
		DBLog           bool              `mapstructure:"db_log"`
		HttpPort        uint32            `mapstructure:"http_port"`
		AllowOrigins    []string          `mapstructure:"allow_origins"`
		SensitiveFields map[string]string `mapstructure:"sensitive_fields"`
		AutoMigration   bool              `mapstructure:"auto_migration"`
		Cache           cacheConfig       `mapstructure:"cache"`
	}

	cacheConfig struct {
		Host     string `mapstructure:"host"`
		Port     uint32 `mapstructure:"port"`
		Password string `mapstructure:"password"`
	}
)

func Load() (*Config, error) {
	var cfg = &Config{}

	viper.SetConfigType("yaml")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))

	viper.AutomaticEnv()

	err := viper.ReadConfig(bytes.NewBuffer(defaultConfig))
	if err != nil {
		return nil, err
	}

	err = viper.Unmarshal(&cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil

}
