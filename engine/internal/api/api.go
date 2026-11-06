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
// es una asignación de puntero bajo el mutex. (El paquete `simulation` añadirá sus
// reglas sobre el mismo cuello de botella intencional cuando exista.)
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"sync"

	"github.com/Giankrp/umbra/engine/internal/generator"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// cuerpoMax: 32 KiB — una config jamás da para tanto; techo anti-abuso del límite.
const cuerpoMax = 32 << 10

// motor es el estado del servidor HTTP: el mundo activo y su cerradura.
type motor struct {
	mu     sync.Mutex
	activo *world.Mundo // nil hasta el primer generate con éxito
}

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

// Vistas del mundo para GET /api/world (docs/API.md): el alambre se despepla
// de los tipos internos — si el modelo interno cambia, el contrato manda.
type salaVista struct {
	ID        string     `json:"id"`
	Tipo      string     `json:"tipo"`
	BBox      [4]float64 `json:"bbox"`
	NivelAgua float64    `json:"nivelAgua"`
}

type maquinaVista struct {
	Estado   string     `json:"estado"`
	ID       string     `json:"id"`
	Posicion [3]float64 `json:"posicion"`
	Sala     string     `json:"sala"`
	Tipo     string     `json:"tipo"`
	Yaw      float64    `json:"yaw"`
}

type respuestaMundo struct {
	Config           generator.Config `json:"config"`
	Maquinas         []maquinaVista   `json:"maquinas"`
	Salas            []salaVista      `json:"salas"`
	TiempoSimulado   int64            `json:"tiempoSimulado"`
	VersionGenerador string           `json:"versionGenerador"`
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
	return mux
}

// salud responde siempre {"status":"ok"} en JSON (contrato: docs/API.md).
func (*motor) salud(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, respuestaSalud{Status: "ok"})
}

// generar es el límite de POST /api/world/generate (docs/API.md): decodifica
// el cuerpo (los campos desconocidos NO se aceptan en silencio) → valida y
// normaliza con generator.Normalizar → 400 CONFIG_INVALIDA con el campo
// señalado, o 200 con el plano. El mundo activo se REEMPLAZA con el resultado
// (bajo el mutex del motor).
func (m *motor) generar(w http.ResponseWriter, r *http.Request) {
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
		escribirError(w, http.StatusInternalServerError, "FALLO_GENERACION", err.Error(), "")
		return
	}

	mundo, err := world.Nuevo(plano)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, "FALLO_GENERACION", err.Error(), "")
		return
	}

	m.mu.Lock()
	m.activo = mundo
	m.mu.Unlock()

	escribirJSON(w, http.StatusOK, plano)
}

// estado responde el mundo activo (GET /api/world, docs/API.md). Sin mundo
// aún (ningún generate con éxito) → 404 SIN_MUNDO. Las vistas se ordenan por
// ID: los maps de Go no tienen orden estable, y la respuesta NO debe cambiar
// de orden entre llamadas equivalentes.
func (m *motor) estado(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activo == nil {
		escribirError(w, http.StatusNotFound, "SIN_MUNDO",
			"No hay mundo activo: genera primero con POST /api/world/generate", "")
		return
	}

	resp := respuestaMundo{
		Config:           m.activo.Plano.Config,
		VersionGenerador: m.activo.Plano.VersionGenerador,
		TiempoSimulado:   m.activo.TiempoSimulado,
		Salas:            make([]salaVista, 0, len(m.activo.Salas)),
		Maquinas:         make([]maquinaVista, 0, len(m.activo.Maquinas)),
	}
	for _, s := range m.activo.Salas {
		resp.Salas = append(resp.Salas, salaVista{ID: s.ID, Tipo: s.Tipo, BBox: s.BBox, NivelAgua: s.NivelAgua})
	}
	for _, e := range m.activo.Maquinas {
		resp.Maquinas = append(resp.Maquinas, maquinaVista{
			ID: e.ID, Tipo: e.Tipo, Sala: e.SalaID,
			Posicion: e.Posicion, Yaw: e.Yaw, Estado: string(e.Estado),
		})
	}
	sort.Slice(resp.Salas, func(i, j int) bool { return resp.Salas[i].ID < resp.Salas[j].ID })
	sort.Slice(resp.Maquinas, func(i, j int) bool { return resp.Maquinas[i].ID < resp.Maquinas[j].ID })

	escribirJSON(w, http.StatusOK, resp)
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
