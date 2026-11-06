// Package api expone el motor Go por HTTP: enrutado, esquemas y validación
// en el límite (docs/API.md). ADR-0002: el HTTP vive en api, con dirección
// de dependencias api → simulation → world. La generación añade el tramo
// api → generator (ADR-0006): el límite no decide nada del mundo, solo
// valida, normaliza y traduce errores al contrato.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/Giankrp/umbra/engine/internal/generator"
)

// cuerpoMax: 32 KiB — una config jamás da para tanto; techo anti-abuso del límite.
const cuerpoMax = 32 << 10

// respuestaSalud es el cuerpo de GET /api/health (docs/API.md).
type respuestaSalud struct {
	Status string `json:"status"`
}

// detalleError / respuestaError: el formato canónico de errores de docs/API.md.
type detalleError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Campo   string `json:"campo,omitempty"`
}

type respuestaError struct {
	Error detalleError `json:"error"`
}

// New construye el router HTTP del motor sobre SU PROPIO multiplexor:
// no se registra nada en DefaultServeMux ni se usa un mux implícito.
// Con Go 1.22+ el patrón incluye el método y el mux rechaza con 405 el resto.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", salud)
	mux.HandleFunc("POST /api/world/generate", generar)
	return mux
}

// salud responde siempre {"status":"ok"} en JSON (contrato: docs/API.md).
func salud(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, respuestaSalud{Status: "ok"})
}

// generar es el límite de POST /api/world/generate (docs/API.md): decodifica
// el cuerpo (los campos desconocidos NO se aceptan en silencio) → valida y
// normaliza con generator.Normalizar → 400 CONFIG_INVALIDA con el campo
// señalado, o 200 con el plano.
//
// PROVISIONAL (Fase 3 en curso): el plano sale de generator.PlanoV0Fijo —
// una habitación fija que ya respeta la convención de retícula. La config se
// valida y devuelve normalizada, pero su contenido (nº de habitaciones,
// deterioro…) aún no altera el plano hasta el micro-paso siguiente.
func generar(w http.ResponseWriter, r *http.Request) {
	var config generator.Config
	decoder := json.NewDecoder(io.LimitReader(r.Body, cuerpoMax))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA",
			fmt.Sprintf("cuerpo JSON inválido: %v", err), "")
		return
	}

	normalizada, err := generator.Normalizar(config)
	if err != nil {
		var ev *generator.ErrorValidacion
		campo, mensaje := "", err.Error()
		if errors.As(err, &ev) {
			campo, mensaje = ev.Campo, ev.Mensaje
		}
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA", mensaje, campo)
		return
	}

	plano, err := generator.GenerarPlano(normalizada)
	if err != nil {
		// La generación no debería fallar con config válida; si falla, lo
		// decimos (docs/API.md: nunca error silencioso).
		escribirError(w, http.StatusInternalServerError, "FALLO_GENERACION", err.Error(), "")
		return
	}
	escribirJSON(w, http.StatusOK, plano)
}

// escribirJSON fija content-type, manda el status y codifica; un fallo de
// escritura con cabecera ya enviada solo se registra (no hay a quién avisar).
func escribirJSON(w http.ResponseWriter, status int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		log.Printf("api: escribiendo respuesta: %v", err)
	}
}

func escribirError(w http.ResponseWriter, status int, code, mensaje, campo string) {
	escribirJSON(w, status, respuestaError{Error: detalleError{Code: code, Message: mensaje, Campo: campo}})
}
