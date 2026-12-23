package config

import (
	"errors"
	"os"
)

type Config struct {
	Porta    string
	Tabela   string
	Endpoint string
}

func Carregar() (Config, error) {
	cfg := Config{
		Porta:    os.Getenv("PORT"),
		Tabela:   os.Getenv("DYNAMODB_TABLE"),
		Endpoint: os.Getenv("DYNAMODB_ENDPOINT"),
	}

	if cfg.Porta == "" {
		cfg.Porta = "8080"
	}
	if cfg.Tabela == "" {
		return Config{}, errors.New("a variável de ambiente DYNAMODB_TABLE é obrigatória")
	}

	return cfg, nil
}
