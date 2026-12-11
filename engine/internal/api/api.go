// Package api expone el motor Go por HTTP: enrutado, esquemas y validación
// en el límite (docs/API.md). ADR-0002: el HTTP vive en api, con dirección
// de dependencias api → simulation → world. La generación añade el tramo
// api → generator (ADR-0006): el límite no decide nada del mundo, solo
// valida, normaliza y traduce errores al contrato.
//
// Concurrencia del MVP (decisión tomada al implementar, como pedía API.md):
// UN mundo activo en memoria, accesible solo a través de este handler bajo un
// mutex. Las peticiones que lo leen o reemplazan se serializan aquí; dos
// `generate` concurrentes no pueden corromper el estado porque la sustitución
// es una asignación de puntero bajo el mutex. (`simulation` aplica sus reglas
// sobre el mismo cuello de botella intencional.)
package api

import (
	"net/http"
	"sync"

	"github.com/Giankrp/umbra/engine/internal/world"
)

// cuerpoMax 32 KiB — una config jamás da para tanto; techo anti-abuso del límite.
const cuerpoMax = 32 << 10

// motor es el estado del servidor HTTP: el mundo activo y su cerradura.
type motor struct {
	mu     sync.Mutex
	activo *world.Mundo // nil hasta el primer generate con éxito
}

// New construye el router HTTP del motor sobre SU PROPIO multiplexor:
// no se registra nada en DefaultServeMux ni se usa un mux implícito.
// Con Go 1.22+ el patrón incluye el método y el mux rechaza con 405 el resto.
func New() http.Handler {
	m := &motor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", m.salud)
	mux.HandleFunc("POST /api/world/generate", m.generar)
	mux.HandleFunc("GET /api/world", m.estado)
	mux.HandleFunc("POST /api/world/tick", m.tick)
	mux.HandleFunc("POST /api/world/reset", m.reiniciar)
	mux.HandleFunc("POST /api/entities/{id}/action", m.accionEntidad)
	return conRegistro(mux)
}
