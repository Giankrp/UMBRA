// Command umbra es el punto de entrada del motor de UMBRA (Fase 1):
// arranca el servidor HTTP con el router de internal/api (docs/API.md).
package main

import (
	"errors"
	"flag"
	"log"
	"net/http"

	"github.com/Giankrp/umbra/engine/internal/api"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "dirección de escucha del motor")
	flag.Parse()

	srv := &http.Server{Addr: *addr, Handler: api.New()}
	log.Printf("umbra: motor escuchando en http://%s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("umbra: %v", err)
	}
}
