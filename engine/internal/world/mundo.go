// Package world porta el estado autoritativo del mundo (ADR-0001): salas con
// nivel de agua, entidades con estado y tiempo simulado. Es DATO PURO — sin
// HTTP, sin render y sin reglas: las transiciones viven en `simulation`
// (ADR-0002: `world` nunca importa `simulation`, y la dirección del grafo es
// api → simulation → world). El generador es solo la puerta de entrada: este
// paquete recibe el plano ya validado y construye el estado inicial.
package world

import (
	"fmt"
	"slices"

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/generator"
)

// EstadoEntidad vocabulario mínimo del MVP (encendida/apagada/rota). Las
// transiciones entre estados las decide la simulación, no este paquete.
type EstadoEntidad string

const (
	EntidadApagada   EstadoEntidad = "apagada"
	EntidadEncendida EstadoEntidad = "encendida"
	EntidadRota      EstadoEntidad = "rota"
)

// tipoFuga es la única excepción de arranque que conoce `world`: una fuga es
// una rotura activa por definición y nace encendida. Las transiciones siguen
// siendo responsabilidad de `simulation`.
const tipoFuga = "fuga"

// Sala habitación con su estado. La geometría estática (bbox, tipo) y el
// DeterioroInicial provienen del plano; NivelAgua y Humedad son estado del
// mundo, normalizados 0–1 (0 = seca/seco, 1 = anegada/saturada).
type Sala struct {
	ID               string
	Tipo             string
	BBox             [4]float64
	NivelAgua        float64
	Humedad          float64
	DeterioroInicial float64
	Danios           []string
}

// Maquina entidad colocada con su estado lógico. Referencia a la sala por ID
// (ADR-0002: entidades referencian por ID, no por punteros). Qué significan
// los tipos (`bomba`, `generador`, `fuga`…) lo decide `simulation`, no aquí.
type Maquina struct {
	ID       string
	Tipo     string
	SalaID   string
	Posicion [3]float64
	Yaw      float64
	Estado   EstadoEntidad
	Desgaste float64 // 0–1; lo incrementa simulation para bombas/generadores
}

// Mundo el único estado activo en memoria (MVP, docs/API.md). El tiempo solo
// avanza por la simulación (segundos simulados, nunca de reloj).
type Mundo struct {
	// Plano es la descripción estática inmutable sobre la que vive el estado
	// (colocaciones para el visor, config normalizada para las reglas).
	Plano generator.Plano

	TiempoSimulado int64 // segundos simulados, arranca en 0

	Salas    map[string]*Sala
	Maquinas map[string]*Maquina
	// Acontecimientos: historial acotado FIFO (docs/SIMULATION.md). Lo llena
	// la simulación; el mundo lo porta como parte del estado.
	Acontecimientos []events.Acontecimiento
}

// Nuevo construye el estado inicial a partir de un plano validado: las salas
// con una entidad `fuga` nacen con `inundacionInicial`; las demás, secas. La
// humedad inicial es común (`humedad` de la config). Las máquinas nacen
// apagadas, salvo las fugas: una rotura presente es una fuga activa y nace
// encendida. Rechaza IDs duplicados o máquinas huérfanas — si un plano llegara
// así, es un fallo del generador y debe romperse aquí, no propagarse.
func Nuevo(p generator.Plano) (*Mundo, error) {
	m := &Mundo{
		Plano:           p,
		Salas:           make(map[string]*Sala, len(p.Habitaciones)),
		Maquinas:        make(map[string]*Maquina, len(p.Entidades)),
		Acontecimientos: make([]events.Acontecimiento, 0),
	}
	salasConFuga := make(map[string]bool, len(p.Entidades))
	for _, e := range p.Entidades {
		if e.Tipo == tipoFuga {
			salasConFuga[e.Habitacion] = true
		}
	}
	for _, h := range p.Habitaciones {
		if _, existe := m.Salas[h.ID]; existe {
			return nil, fmt.Errorf("world: ID de habitación duplicado %q", h.ID)
		}
		nivelAgua := 0.0
		if salasConFuga[h.ID] {
			nivelAgua = p.Config.InundacionInicial
		}
		m.Salas[h.ID] = &Sala{
			ID:               h.ID,
			Tipo:             h.Tipo,
			BBox:             h.BBox,
			NivelAgua:        nivelAgua,
			Humedad:          p.Config.Humedad,
			DeterioroInicial: h.DeterioroInicial,
			Danios:           append(make([]string, 0, len(h.Danios)), h.Danios...),
		}
	}
	for _, e := range p.Entidades {
		if _, existe := m.Maquinas[e.ID]; existe {
			return nil, fmt.Errorf("world: ID de entidad duplicado %q", e.ID)
		}
		if _, ok := m.Salas[e.Habitacion]; !ok {
			return nil, fmt.Errorf("world: entidad %q referencia sala inexistente %q", e.ID, e.Habitacion)
		}
		estado := EntidadApagada
		if e.Tipo == tipoFuga {
			estado = EntidadEncendida
		}
		m.Maquinas[e.ID] = &Maquina{
			ID:       e.ID,
			Tipo:     e.Tipo,
			SalaID:   e.Habitacion,
			Posicion: e.Posicion,
			Yaw:      e.Yaw,
			Estado:   estado,
			Desgaste: 0,
		}
	}
	return m, nil
}

// Sala busca una sala por ID.
func (m *Mundo) Sala(id string) (*Sala, bool) {
	s, ok := m.Salas[id]
	return s, ok
}

// Maquina busca una máquina por ID.
func (m *Mundo) Maquina(id string) (*Maquina, bool) {
	e, ok := m.Maquinas[id]
	return e, ok
}

// IDsSalas devuelve los IDs de las salas ordenados lexicográficamente. Es el
// orden canónico que consumen simulación y API: los maps de Go no tienen
// orden estable y el estado/recuento deben ser deterministas.
func (m *Mundo) IDsSalas() []string {
	ids := make([]string, 0, len(m.Salas))
	for id := range m.Salas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// IDsMaquinas devuelve los IDs de las máquinas ordenados lexicográficamente.
func (m *Mundo) IDsMaquinas() []string {
	ids := make([]string, 0, len(m.Maquinas))
	for id := range m.Maquinas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
