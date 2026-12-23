package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
	"ai-usage-tracker/api/internal/service"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := executar(log); err != nil {
		log.Error("falha ao executar a API", "erro", err)
		os.Exit(1)
	}
}

func executar(log *slog.Logger) error {
	cfg, err := config.Carregar()
	if err != nil {
		return fmt.Errorf("carregar configuração: %w", err)
	}

	cfgAWS, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		return fmt.Errorf("carregar configuração da AWS: %w", err)
	}

	cliente := dynamodb.NewFromConfig(cfgAWS, func(o *dynamodb.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})

	repo := repository.Novo(cliente, cfg.Tabela)
	servico := service.Novo(repo, time.Now)

	servidor := &http.Server{
		Addr:              ":" + cfg.Porta,
		Handler:           handler.Novo(servico, log),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info("iniciando a API", "porta", cfg.Porta)
	if err := servidor.ListenAndServe(); err != nil {
		return fmt.Errorf("servidor HTTP: %w", err)
	}

	return nil
}
