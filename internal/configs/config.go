package configs

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/viper"
)

const (
	defaultConfigPath = "./configs/config.yaml"
	op                = "internal.configs.config"
)

type DB struct {
	Host           string `mapstructure:"HOST"`
	Port           int    `mapstructure:"PORT"`
	Username       string `mapstructure:"USER"`
	Password       string `mapstructure:"PASSWORD"`
	Database       string `mapstructure:"NAME"`
	MigrationsPath string `mapstructure:"MIGRATIONS_PATH"`
}

func (d DB) GetURI() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s?sslmode=disable",
		d.Username,
		d.Password,
		d.Host,
		d.Port,
		d.Database,
	)
}

func (d DB) GetMigrationsURL() string {
	return fmt.Sprintf("file://%s", d.MigrationsPath)
}

type Security struct {
	AccessTokenExpiryHour  int    `mapstructure:"ACCESS_TOKEN_EXPIRY_HOUR"`
	RefreshTokenExpiryHour int    `mapstructure:"REFRESH_TOKEN_EXPIRY_HOUR"`
	AccessTokenSecret      string `mapstructure:"ACCESS_TOKEN_SECRET"`
	RefreshTokenSecret     string `mapstructure:"REFRESH_TOKEN_SECRET"`
}

type Env struct {
	Database    DB          `mapstructure:"DATABASE"`
	Security    Security    `mapstructure:"SECURITY"`
	Application Application `mapstructure:"APPLICATION"`
}

type Application struct {
	AppEnv        string `mapstructure:"APP_ENV"        default:"development"`
	ServerAddress string `mapstructure:"SERVER_ADDRESS" default:":8000"`
	Name          string `mapstructure:"NAME"`
	Version       string `mapstructure:"VERSION"`
}

var Config *Env

func MustLoad() *Env {
	env := Env{}
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		configPath = defaultConfigPath
	}

	viper.SetConfigFile(configPath)
	viper.SetDefault("DATABASE.migrations_path", "migrations")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("%s: Environment can't be loaded: %v", op, err)
	}

	err = viper.Unmarshal(&env)
	if err != nil {
		log.Fatalf("%s: failed to unmarshal the config: %v", op, err)
	}

	return &env
}

func init() {
	Config = MustLoad()
}
