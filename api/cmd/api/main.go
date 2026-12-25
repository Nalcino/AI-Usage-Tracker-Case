// Comando api: lê a configuração, conecta as camadas e sobe o servidor HTTP.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/controller"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/repository"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

const shutdownTimeout = 10 * time.Second

// main prepara o log e inicia a API; em caso de erro, encerra com código 1.
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("API encerrada com erro", "error", err)
		os.Exit(1)
	}
}

// run conecta as camadas, sobe o servidor e espera o sinal de encerramento.
func run(logger *slog.Logger) error {
	// ctx é cancelado no Ctrl+C (SIGINT) ou no "docker stop" (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	port := env("PORT", "8080")
	table := env("DYNAMODB_TABLE", "usage-events")
	endpoint := os.Getenv("DYNAMODB_ENDPOINT") // vazio = AWS real

	// Região e credenciais vêm das variáveis padrão da AWS (AWS_REGION etc.).
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("carregar configuração da AWS: %w", err)
	}
	client := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	repo := repository.NewDynamoDB(client, table)
	svc := service.New(repo, time.Now)
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           controller.New(svc, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("API iniciada", "port", port, "table", table, "dynamodb_endpoint", endpoint)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("subir servidor: %w", err)
	case <-ctx.Done():
	}

	// Graceful shutdown: para de aceitar conexões e espera as que estão em andamento.
	logger.Info("encerrando API")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("encerrar servidor: %w", err)
	}
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// env lê uma variável de ambiente ou devolve o valor padrão.
func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
