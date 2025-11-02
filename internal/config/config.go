package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env string `yaml:"env" env-default:"local" env-required:"true"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer `yaml:"http_server"`
}

type HTTPServer struct {
	Address string `yaml:"address" env-default:"localhost:8080"`
	Timeout time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"` 
}

func MustLoad() *Config {
	congigPath := os.Getenv("CONFIG_PATH")
	if congigPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(congigPath); os.IsExist(err) {
		log.Fatalf("config file does not exist: %s", congigPath)
	}
	
	var cfg Config
	
	if err := cleanenv.ReadConfig(congigPath, &cfg); err != nil {
		log.Fatalf("cannot read config: %s", congigPath)
	}

	return &cfg
}