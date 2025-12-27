package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Address string `yaml:"address" env:"HTTP_ADDRESS" env-default:":8080"`
}

type Config struct {
	Env        string     `yaml:"env" env:"ENV" env-default:"dev"`
	DBPath     string     `yaml:"db_path" env-required:"true"`
	HTTPServer HTTPServer `yaml:"http_server"`
	JWTKey     string     `yaml:"jwt_key" env:"JWT_KEY" env-required:"true"`
}

func MustLoad() *Config {
	var cfg Config

	var cfgPath string
	flag.StringVar(&cfgPath, "config", "", "path to config file")
	flag.Parse()

	if cfgPath == "" {
		cfgPath = os.Getenv("CONFIG_PATH")
	}

	if cfgPath == "" {
		cfgPath = "config/dev.yaml"
	}

	err := cleanenv.ReadConfig(cfgPath, &cfg)
	if err != nil {
		log.Fatalf("Cannot Read config: %v", err)
	}

	return &cfg
}
