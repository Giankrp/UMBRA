package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Giankrp/umbra/engine/internal/generator"
	"github.com/Giankrp/umbra/engine/internal/simulation"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// respuestaSalud es el cuerpo de GET /api/health (docs/API.md).
type respuestaSalud struct {
	Status string `json:"status"`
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
	cuerpo, err := io.ReadAll(io.LimitReader(r.Body, cuerpoMax))
	if err != nil {
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA",
			fmt.Sprintf("no se pudo leer el cuerpo: %v", err), "")
		return
	}

	// La semilla es obligatoria en el contrato (docs/API.md), pero su valor
	// cero es legal: no basta con decodificar el struct, hay que comprobar
	// que la clave exista en el JSON.
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &campos); err != nil {
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA",
			fmt.Sprintf("cuerpo JSON inválido: %v", err), "")
		return
	}
	if _, presente := campos["semilla"]; !presente {
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA",
			"semilla es obligatoria", "semilla")
		return
	}

	var config generator.Config
	decoder := json.NewDecoder(bytes.NewReader(cuerpo))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		escribirError(w, http.StatusBadRequest, "CONFIG_INVALIDA",
			fmt.Sprintf("cuerpo JSON inválido: %v", err), campoDeError(err))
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

// campoDeError extrae el campo de un error de tipo de encoding/json cuando
// está disponible; los errores de sintaxis o de campo desconocido no lo traen.
func campoDeError(err error) string {
	var tipo *json.UnmarshalTypeError
	if errors.As(err, &tipo) {
		return tipo.Field
	}
	return ""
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
