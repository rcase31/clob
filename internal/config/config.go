package config

import "github.com/caarlos0/env/v6"

type Config struct {
	Port string `env:"PORT" envDefault:"8080"`
}

func NewConfig() (Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return *cfg, err
	}
	return *cfg, nil
}
