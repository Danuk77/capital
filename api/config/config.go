package config

import "github.com/caarlos0/env/v11"

type Config struct {
	DBUser     string `env:"POSTGRES_USER,required,notEmpty"`
	DBPassword string `env:"POSTGRES_PASSWORD,required,notEmpty"`
	DBName     string `env:"POSTGRES_DB,required,notEmpty"`
	DBHost     string `env:"POSTGRES_HOST"`
	DBPort     int    `env:"POSTGRES_PORT"`
	APIPort    int    `env:"API_PORT,required,notEmpty"`
}

func Load() (*Config, error) {
	var config Config

	if err := env.Parse(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
