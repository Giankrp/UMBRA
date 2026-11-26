package api

import (
	"encoding/json"
	"net/http"

	charmlog "charm.land/log/v2"
)

// Los tipos detalleError y respuestaError forman el esquema canónico de
// errores de docs/API.md.
type detalleError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Campo   string `json:"campo,omitempty"`
}

type respuestaError struct {
	Error detalleError `json:"error"`
}

// escribirJSON fija content-type, manda el status y codifica; un fallo de
// escritura con cabecera ya enviada solo se registra (no hay a quién avisar).
func escribirJSON(w http.ResponseWriter, status int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		charmlog.With("component", "api").Error("escribiendo respuesta", "error", err)
	}
}

func escribirError(w http.ResponseWriter, status int, code, mensaje, campo string) {
	escribirJSON(w, status, respuestaError{Error: detalleError{Code: code, Message: mensaje, Campo: campo}})
}
