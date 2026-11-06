// Package simulation porta las REGLAS del mundo: cómo evoluciona el estado
// (docs/SIMULATION.md). Dirección de dependencias ADR-0002: api → simulation →
// world — este paquete muta el estado de `world` pero `world` no lo conoce.
//
// Reglas v0 (Fase 4 en curso):
//   - Fuga: cada sala acumula agua a ritmo constante FugaPorSegundo.
//   - Bombeo: cada bomba `encendida` drena su propia sala a BombeoPorSegundo
//     (máquinas de otro tipo, aunque estén encendidas, NO drenan).
//   - Nivel siempre clampeado a [0, 1] (docs/SIMULATION.md: normalizado).
//
// Nada de electricidad, roturas aleatorias ni propagación entre salas todavía:
// eso pedirá su regla y su test cuando llegue, no se especula ahora.
package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// Constantes de la regla v0. Son datos del dominio: si la afinamos, cambia
// aquí y el test de determinismo sigue valiendo (mismo estado + mismo dt →
// mismo resultado).
const (
	FugaPorSegundo   = 0.01 // cada sala gana agua por segundo simulado
	BombeoPorSegundo = 0.02 // cada bomba encendida drena su sala por segundo
	DuracionMaxima   = 300  // segundos por tick (techo anti-tick-gigante)
)

// Errores de regla: el límite los traduce a códigos HTTP (docs/API.md).
var (
	ErrTiempoInvalido      = errors.New("simulation: segundos fuera de rango")
	ErrEntidadNoEncontrada = errors.New("simulation: entidad inexistente")
	ErrAccionInvalida      = errors.New("simulation: acción desconocida")
	ErrAccionNoPermitida   = errors.New("simulation: acción no permitida en el estado actual")
)

// Acciones admitidas (vocabulario del contrato).
const (
	AccionEncender = "encender"
	AccionApagar   = "apagar"
)

// Avanzar aplica las reglas `segundos` de simulación al mundo y acumula el
// tiempo. Determinista por construcción: las salas se procesan ordenadas por
// ID y los drenajes se suman sobre máquinas ordenadas — cero dependencia del
// orden de iteración de maps (docs/PROCEDURAL-GENERATION.md).
func Avanzar(m *world.Mundo, segundos int64) error {
	if segundos <= 0 || segundos > DuracionMaxima {
		return fmt.Errorf("%w: %d (permitido 1–%d)", ErrTiempoInvalido, segundos, DuracionMaxima)
	}

	// Drenaje por sala: bombas encendidas, contado sobre IDs ordenados.
	drenaje := map[string]int{}
	for _, id := range idsDeMaquinas(m) {
		e := m.Maquinas[id]
		if e.Tipo == "bomba" && e.Estado == world.EntidadEncendida {
			drenaje[e.SalaID]++
		}
	}

	for _, id := range idsDeSalas(m) {
		s := m.Salas[id]
		antes := s.NivelAgua
		variacion := (FugaPorSegundo - float64(drenaje[id])*BombeoPorSegundo) * float64(segundos)
		s.NivelAgua = math.Min(1.0, math.Max(0.0, s.NivelAgua+variacion))
		// Acontecimientos SOLO en la transición (una vez al cruzar el umbral),
		// con el tiempo simulado resultante del tick.
		if s.NivelAgua == 1.0 && antes < 1.0 {
			events.Registrar(&m.Acontecimientos, events.Acontecimiento{
				Tiempo: m.TiempoSimulado + segundos, Codigo: events.SalaAnegada, Sala: id,
				Mensaje: "la sala alcanza el nivel máximo de agua",
			})
		}
		if s.NivelAgua == 0.0 && antes > 0 {
			events.Registrar(&m.Acontecimientos, events.Acontecimiento{
				Tiempo: m.TiempoSimulado + segundos, Codigo: events.SalaSecada, Sala: id,
				Mensaje: "la sala queda completamente seca",
			})
		}
	}

	m.TiempoSimulado += segundos
	return nil
}

// Actuar aplica una acción del usuario a una máquina (transición de estado
// legal). Idempotente: encender lo ya encendido / apagar lo ya apagado no
// cambia nada y no es error. Una máquina ROTA no admite operación hasta que
// exista una regla de reparación.
func Actuar(m *world.Mundo, id, accion string) error {
	e, ok := m.Maquinas[id]
	if !ok {
		return fmt.Errorf("%w: %q", ErrEntidadNoEncontrada, id)
	}
	switch accion {
	case AccionEncender:
		switch e.Estado {
		case world.EntidadRota:
			return fmt.Errorf("%w: %s está rota", ErrAccionNoPermitida, id)
		case world.EntidadEncendida:
			return nil // idempotente: sin cambio, sin acontecimiento
		default:
			e.Estado = world.EntidadEncendida
			events.Registrar(&m.Acontecimientos, events.Acontecimiento{
				Tiempo: m.TiempoSimulado, Codigo: events.MaquinaEncendida, Sala: e.SalaID, Maquina: id,
			})
			return nil
		}
	case AccionApagar:
		switch e.Estado {
		case world.EntidadRota:
			return fmt.Errorf("%w: %s está rota", ErrAccionNoPermitida, id)
		case world.EntidadApagada:
			return nil
		default:
			e.Estado = world.EntidadApagada
			events.Registrar(&m.Acontecimientos, events.Acontecimiento{
				Tiempo: m.TiempoSimulado, Codigo: events.MaquinaApagada, Sala: e.SalaID, Maquina: id,
			})
			return nil
		}
	default:
		return fmt.Errorf("%w: %q", ErrAccionInvalida, accion)
	}
}

// helpers de orden determinista
func idsDeMaquinas(m *world.Mundo) []string {
	ids := make([]string, 0, len(m.Maquinas))
	for id := range m.Maquinas {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func idsDeSalas(m *world.Mundo) []string {
	ids := make([]string, 0, len(m.Salas))
	for id := range m.Salas {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
