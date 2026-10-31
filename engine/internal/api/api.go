// Package api expone el motor Go por HTTP: enrutado, esquemas y validación
// en el límite (docs/API.md). ADR-0002: el HTTP vive en api, con dirección
// de dependencias api → simulation → world (esos paquetes aún no existen).
package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// respuestaSalud es el cuerpo de GET /api/health (docs/API.md).
type respuestaSalud struct {
	Status string `json:"status"`
}

// New construye el router HTTP del motor sobre SU PROPIO multiplexor:
// no se registra nada en DefaultServeMux ni se usa un mux implícito.
// Con Go 1.22+ el patrón incluye el método y el mux rechaza 405 el resto.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", salud)
	return mux
}

// salud responde siempre {"status":"ok"} en JSON (contrato: docs/API.md).
func salud(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(respuestaSalud{Status: "ok"}); err != nil {
		// Con WriteHeader implícito ya se envió 200; no queda más que registrar
		// (un cuerpo fijo no debería fallar, pero los errores se manejan).
		log.Printf("api: escribiendo la respuesta de salud: %v", err)
	}
}
