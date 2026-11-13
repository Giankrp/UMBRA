// Command umbra es el punto de entrada del motor de UMBRA: arranca el servidor
// HTTP con el router de internal/api (docs/API.md) y lo apaga de forma
// ordenada al recibir SIGINT/SIGTERM.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Giankrp/umbra/engine/internal/api"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "dirección de escucha del motor")
	flag.Parse()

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
		log.Printf("umbra: motor escuchando en http://%s", srv.Addr)
		errores <- srv.ListenAndServe()
	}()

	select {
	case err := <-errores:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("umbra: %v", err)
		}
	case <-ctx.Done():
		log.Print("umbra: señal recibida, apagando…")
		apagado, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := srv.Shutdown(apagado); err != nil {
			log.Printf("umbra: apagado forzado: %v", err)
		}
	}
}
