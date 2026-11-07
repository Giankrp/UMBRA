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

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/generator"
	"github.com/Giankrp/umbra/engine/internal/simulation"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// cuerpoMax 32 KiB — una config jamás da para tanto; techo anti-abuso del límite.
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
	Acontecimientos  []events.Acontecimiento `json:"acontecimientos"`
	Corriente        bool                    `json:"corriente"` // red global v0 (regla de simulation)
	Config           generator.Config        `json:"config"`
	Maquinas         []maquinaVista          `json:"maquinas"`
	Salas            []salaVista             `json:"salas"`
	TiempoSimulado   int64                   `json:"tiempoSimulado"`
	VersionGenerador string                  `json:"versionGenerador"`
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
	mux.HandleFunc("POST /api/entities/{id}/action", m.accionEntidad)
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
// aún (ningún generate con éxito) → 404 SIN_MUNDO.
func (m *motor) estado(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activo == nil {
		escribirError(w, http.StatusNotFound, "SIN_MUNDO",
			"No hay mundo activo: genera primero con POST /api/world/generate", "")
		return
	}
	escribirJSON(w, http.StatusOK, vista(m.activo))
}

// requestTick y requestAccion: cuerpos de los endpoints de simulación.
type requestTick struct {
	Segundos int64 `json:"segundos"`
}

type requestAccion struct {
	Accion string `json:"accion"`
}

// tick avanza la simulación (POST /api/world/tick {"segundos": N},
// docs/API.md): valida el rango en el límite, aplica simulation.Avanzar bajo
// el mutex (el único instante en que el mundo muta) y responde el estado
// nuevo — el visor nunca recalcula reglas, solo refleja.
func (m *motor) tick(w http.ResponseWriter, r *http.Request) {
	var req requestTick
	decoder := json.NewDecoder(io.LimitReader(r.Body, cuerpoMax))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		escribirError(w, http.StatusBadRequest, "TIEMPO_INVALIDO",
			fmt.Sprintf("cuerpo JSON inválido: %v", err), "segundos")
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activo == nil {
		escribirError(w, http.StatusNotFound, "SIN_MUNDO",
			"No hay mundo activo: genera primero con POST /api/world/generate", "")
		return
	}
	if err := simulation.Avanzar(m.activo, req.Segundos); err != nil {
		escribirError(w, http.StatusBadRequest, "TIEMPO_INVALIDO",
			fmt.Sprintf("segundos debe estar entre 1 y %d", simulation.DuracionMaxima), "segundos")
		return
	}
	escribirJSON(w, http.StatusOK, vista(m.activo))
}

// accionEntidad opera sobre una máquina (POST /api/entities/{id}/action
// {"accion": "encender"|"apagar"}, docs/API.md). El mapeo de errores de
// simulación a códigos HTTP es del límite, no del dominio.
func (m *motor) accionEntidad(w http.ResponseWriter, r *http.Request) {
	var req requestAccion
	decoder := json.NewDecoder(io.LimitReader(r.Body, cuerpoMax))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		escribirError(w, http.StatusBadRequest, "ACCION_INVALIDA",
			fmt.Sprintf("cuerpo JSON inválido: %v", err), "accion")
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activo == nil {
		escribirError(w, http.StatusNotFound, "SIN_MUNDO",
			"No hay mundo activo: genera primero con POST /api/world/generate", "")
		return
	}

	id := r.PathValue("id")
	err := simulation.Actuar(m.activo, id, req.Accion)
	switch {
	case err == nil:
		escribirJSON(w, http.StatusOK, vista(m.activo))
	case errors.Is(err, simulation.ErrEntidadNoEncontrada):
		escribirError(w, http.StatusNotFound, "ENTIDAD_NO_ENCONTRADA", err.Error(), "id")
	case errors.Is(err, simulation.ErrAccionInvalida):
		escribirError(w, http.StatusBadRequest, "ACCION_INVALIDA", err.Error(), "accion")
	case errors.Is(err, simulation.ErrAccionNoPermitida):
		escribirError(w, http.StatusConflict, "ACCION_NO_PERMITIDA", err.Error(), "id")
	default:
		escribirError(w, http.StatusInternalServerError, "FALLO_SIMULACION", err.Error(), "")
	}
}

// vista construye la respuesta de GET /api/world (y de los endpoints que la
// devuelven actualizada). Orden por ID: los maps de Go no tienen orden
// estable y la respuesta NO debe cambiar entre llamadas equivalentes.
// PRECONDITION: con el mutex del motor tomado.
func vista(m *world.Mundo) respuestaMundo {
	resp := respuestaMundo{
		Corriente:        simulation.CorrienteDisponible(m),
		Config:           m.Plano.Config,
		VersionGenerador: m.Plano.VersionGenerador,
		TiempoSimulado:   m.TiempoSimulado,
		Salas:            make([]salaVista, 0, len(m.Salas)),
		Maquinas:         make([]maquinaVista, 0, len(m.Maquinas)),
		Acontecimientos:  append(make([]events.Acontecimiento, 0, len(m.Acontecimientos)), m.Acontecimientos...),
	}
	for _, s := range m.Salas {
		resp.Salas = append(resp.Salas, salaVista{ID: s.ID, Tipo: s.Tipo, BBox: s.BBox, NivelAgua: s.NivelAgua})
	}
	for _, e := range m.Maquinas {
		resp.Maquinas = append(resp.Maquinas, maquinaVista{
			ID: e.ID, Tipo: e.Tipo, Sala: e.SalaID,
			Posicion: e.Posicion, Yaw: e.Yaw, Estado: string(e.Estado),
		})
	}
	sort.Slice(resp.Salas, func(i, j int) bool { return resp.Salas[i].ID < resp.Salas[j].ID })
	sort.Slice(resp.Maquinas, func(i, j int) bool { return resp.Maquinas[i].ID < resp.Maquinas[j].ID })
	return resp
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
