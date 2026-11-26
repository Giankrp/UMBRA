// Command umbra es el punto de entrada del motor de UMBRA: arranca el servidor
// HTTP con el router de internal/api (docs/API.md) y lo apaga de forma
// ordenada al recibir SIGINT/SIGTERM.
package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	charmlog "charm.land/log/v2"

	"github.com/Giankrp/umbra/engine/internal/api"
)

func nuevoLogger() *charmlog.Logger {
	nivel := charmlog.InfoLevel
	if valor := strings.ToLower(strings.TrimSpace(os.Getenv("UMBRA_LOG_LEVEL"))); valor != "" {
		if parseado, err := charmlog.ParseLevel(valor); err == nil {
			nivel = parseado
		}
	}
	return charmlog.NewWithOptions(os.Stderr, charmlog.Options{
		Level:           nivel,
		Prefix:          "umbra",
		ReportTimestamp: true,
		TimeFormat:      time.RFC3339,
	})
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "dirección de escucha del motor")
	flag.Parse()

	logger := nuevoLogger()
	charmlog.SetDefault(logger)

	// Timeouts explícitos: sin ellos, una conexión lenta o colgada puede
	// retener recursos del motor indefinidamente (best practice de net/http).
	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.New(),
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errores := make(chan error, 1)
	go func() {
		logger.Info("motor escuchando", "url", "http://"+srv.Addr)
		errores <- srv.ListenAndServe()
	}()

	select {
	case err := <-errores:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("motor detenido", "error", err)
		}
	case <-ctx.Done():
		logger.Info("señal recibida, apagando")
		apagado, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := srv.Shutdown(apagado); err != nil {
			logger.Warn("apagado forzado", "error", err)
		}
	}
}
