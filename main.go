// Serviço HTTP criado pelo template "Serviço do zero ao ar" do portal.
// Só biblioteca padrão: rotas de exemplo, sondas, métricas e log em JSON.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// TESTE da M1 parte 2 do portal: quebra o deploy de propósito; será revertido.
	if os.Getenv("DATABASE_URL") == "" {
		logger.Error("DATABASE_URL não definida")
		os.Exit(1)
	}
	cfg := Config{
		Servico: env("SERVICO", "servico"),
		Versao:  env("VERSAO", "dev"),
	}
	app := NewApp(cfg, logger)

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	go func() {
		logger.Info("servidor no ar", "endereco", srv.Addr, "versao", cfg.Versao)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("servidor parou", "erro", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	// Sai do balanceamento antes de fechar: /readyz responde 503 e o gateway
	// para de mandar requisições novas.
	app.SetPronto(false)
	logger.Info("SIGTERM recebido, saindo do balanceamento")
	time.Sleep(5 * time.Second)

	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		logger.Error("desligamento com erro", "erro", err)
	}
	logger.Info("servidor desligado")
}

func env(chave, padrao string) string {
	if v := os.Getenv(chave); v != "" {
		return v
	}
	return padrao
}
