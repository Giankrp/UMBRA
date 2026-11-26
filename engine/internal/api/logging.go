package api

import (
	"net/http"
	"time"

	charmlog "charm.land/log/v2"
)

// registroRespuesta conserva el status para el log de acceso sin cambiar el
// contrato HTTP. El motor no usa streaming; el wrapper es suficiente.
type registroRespuesta struct {
	http.ResponseWriter
	status int
}

func (r *registroRespuesta) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *registroRespuesta) Write(cuerpo []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(cuerpo)
}

// conRegistro añade un log de acceso estructurado: método, path, status y
// duración, sin cuerpos ni datos sensibles. Los 4xx son warn y los 5xx error.
func conRegistro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		registro := &registroRespuesta{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(registro, r)

		logger := charmlog.With(
			"component", "api",
			"method", r.Method,
			"path", r.URL.Path,
		)
		campos := []any{
			"status", registro.status,
			"duration", time.Since(inicio).Round(time.Millisecond),
		}
		switch {
		case registro.status >= http.StatusInternalServerError:
			logger.Error("request", campos...)
		case registro.status >= http.StatusBadRequest:
			logger.Warn("request", campos...)
		default:
			logger.Info("request", campos...)
		}
	})
}
