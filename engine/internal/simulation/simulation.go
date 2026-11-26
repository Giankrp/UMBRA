// Package simulation porta las REGLAS del mundo: cómo evoluciona el estado
// (docs/SIMULATION.md). Dirección de dependencias ADR-0002: api → simulation →
// world — este paquete muta el estado de `world` pero `world` no lo conoce.
//
// Reglas v0.3 (Fase 6):
//   - Fuga: SOLO las salas con una fuga activa (tipo `fuga`) acumulan agua a
//     FugaPorSegundo POR FUGA. Las salas secas sin fuga se quedan secas.
//   - Bombeo: cada bomba `encendida` drena su propia sala a
//     BombeoPorSegundo, PERO solo si hay corriente (≥1 generador encendido
//     en el complejo — red global v0, sin cableado espacial).
//   - Nivel siempre clampeado a [0, 1] (docs/SIMULATION.md: normalizado).
//   - Humedad: cada sala converge desde `Config.Humedad` hacia
//     `Config.Humedad + HumedadPorAgua·nivelAgua`, con constante de tiempo
//     HumedadTauSegundos. El agua moja; el bombeo seca. Sin PRNG ni eventos.
//   - Averías: bombas/generadores encendidos acumulan desgaste según la
//     humedad y el deterioro inicial de su sala; al llegar a 1 pasan a
//     `rota` y registran `maquina-averiada`. Sin PRNG ni azar.
package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// Constantes de la regla v0. Son datos del dominio: si la afinamos, cambia
// aquí y el test de determinismo sigue valiendo (mismo estado + mismo dt →
// mismo resultado).
const (
	FugaPorSegundo     = 0.01  // nivel/s por CADA fuga activa (no global)
	BombeoPorSegundo   = 0.02  // cada bomba encendida CON CORRIENTE drena su sala/s
	HumedadPorAgua     = 0.5   // objetivo extra de humedad con la sala anegada
	HumedadTauSegundos = 120.0 // constante de tiempo hacia el objetivo
	DuracionMaxima     = 300   // segundos por tick (techo anti-tick-gigante)

	// Averías v0.3: 30 min simulados a condiciones nominales (humedad 0,
	// deterioro 0). La humedad/deterioro y el trabajo de bombeo aceleran el
	// desgaste; nunca hay PRNG.
	DesgasteBasePorSegundo = 1.0 / 1800.0
	DesgastePorHumedad     = 1.5
	DesgastePorDeterioro   = 1.5
	DesgasteBomba          = 1.2
)

// Tipos con papel en las reglas v0.1. Son vocabulario del DOMINIO (la sala
// de bombas no existe sin `bomba`): `world` guarda el tipo como string opaco
// y quien le da semántica es este paquete.
const (
	TipoBomba     = "bomba"
	TipoFuga      = "fuga"
	TipoGenerador = "generador"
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

// CorrienteDisponible dice si el complejo tiene energía: la red v0 es GLOBAL
// — con AL MENOS un generador encendido basta (sin cableado espacial; doc
// SIMULATION.md "Eléctrico"). La expone también la vista de API para que el
// frontend refleje sin interpretar reglas (ADR-0001).
func CorrienteDisponible(m *world.Mundo) bool {
	for _, id := range m.IDsMaquinas() {
		e := m.Maquinas[id]
		if e.Tipo == TipoGenerador && e.Estado == world.EntidadEncendida {
			return true
		}
	}
	return false
}

// Accionable: solo bombas y generadores admiten encender/apagar. Una `fuga`
// no es operable (no hay "encender una rotura de tubería" en el vocabulario
// del dominio); el resto de máquinas tampoco en v0.
func Accionable(e *world.Maquina) bool {
	return e.Tipo == TipoBomba || e.Tipo == TipoGenerador
}

// Avanzar aplica las reglas `segundos` de simulación al mundo y acumula el
// tiempo. Determinista por construcción: las salas se procesan ordenadas por
// ID y los aportes/drenajes se suman sobre máquinas ordenadas — cero dependencia del
// orden de iteración de maps (docs/PROCEDURAL-GENERATION.md).
func Avanzar(m *world.Mundo, segundos int64) error {
	if segundos <= 0 || segundos > DuracionMaxima {
		return fmt.Errorf("%w: %d (permitido 1–%d)", ErrTiempoInvalido, segundos, DuracionMaxima)
	}

	// Aporte por sala: solo donde hay una fuga activa. Drenaje por sala: solo
	// bombas encendidas Y si la red global tiene corriente (≥1 generador
	// encendido; la corriente no apaga las bombas — el estado que el usuario
	// pidió sigue siendo verdad, simplemente no bombearán).
	fugas := map[string]int{}
	drenaje := map[string]int{}
	corriente := CorrienteDisponible(m)
	for _, id := range m.IDsMaquinas() {
		e := m.Maquinas[id]
		switch {
		case e.Tipo == TipoFuga && e.Estado == world.EntidadEncendida:
			fugas[e.SalaID]++
		case e.Tipo == TipoBomba && corriente && e.Estado == world.EntidadEncendida:
			drenaje[e.SalaID]++
		}
	}

	for _, id := range m.IDsSalas() {
		s := m.Salas[id]
		antes := s.NivelAgua
		variacion := (float64(fugas[id])*FugaPorSegundo - float64(drenaje[id])*BombeoPorSegundo) * float64(segundos)
		s.NivelAgua = math.Min(1.0, math.Max(0.0, s.NivelAgua+variacion))

		// Humedad: convergencia determinista hacia el objetivo que fija el
		// agua. Un paso de HumedadTauSegundos recorre el 100% del hueco; los
		// pasos cortos avanzan proporcionalmente. Sin PRNG ni orden de maps.
		objetivoHumedad := math.Min(1.0, math.Max(0.0,
			m.Plano.Config.Humedad+HumedadPorAgua*s.NivelAgua))
		pasoHumedad := math.Min(1.0, float64(segundos)/HumedadTauSegundos)
		s.Humedad = math.Min(1.0, math.Max(0.0,
			s.Humedad+(objetivoHumedad-s.Humedad)*pasoHumedad))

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

	// Averías por desgaste: deterministas y en orden de ID. La corriente se
	// evalúa al inicio del tick; una bomba sin corriente no trabaja ni se
	// desgasta. Una máquina rota no vuelve a operar (no hay reparación v0).
	for _, id := range m.IDsMaquinas() {
		e := m.Maquinas[id]
		if e.Estado != world.EntidadEncendida || !Accionable(e) {
			continue
		}
		if e.Tipo == TipoBomba && !corriente {
			continue
		}
		s := m.Salas[e.SalaID]
		if s == nil {
			continue
		}
		factor := 1 + DesgastePorHumedad*s.Humedad + DesgastePorDeterioro*s.DeterioroInicial
		if e.Tipo == TipoBomba {
			factor *= DesgasteBomba
		}
		e.Desgaste = math.Min(1, e.Desgaste+DesgasteBasePorSegundo*factor*float64(segundos))
		if e.Desgaste >= 1 {
			e.Estado = world.EntidadRota
			events.Registrar(&m.Acontecimientos, events.Acontecimiento{
				Tiempo:  m.TiempoSimulado + segundos,
				Codigo:  events.MaquinaAveriada,
				Sala:    e.SalaID,
				Maquina: id,
				Mensaje: "la máquina se avería por desgaste",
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
	if !Accionable(e) {
		return fmt.Errorf("%w: %s (%s) no admite operaciones", ErrAccionNoPermitida, id, e.Tipo)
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
