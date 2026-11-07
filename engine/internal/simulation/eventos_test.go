package simulation

import (
	"reflect"
	"testing"

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// Los acontecimientos de agua se registran SOLO al cruzar el umbral: un
// segundo tick con la sala ya anegada no repite el aviso (spam prohibido),
// y una sala que nace seca no "se seca" nunca.
func TestEventosDeAguaSoloEnTransicion(t *testing.T) {
	m := mundoTest(t)
	// 200 s sin bombas encendidas: fuga 0.01·200 = 2 → clamp 1.0: ambas anegadas.
	if err := Avanzar(m, 200); err != nil {
		t.Fatal(err)
	}
	if len(m.Acontecimientos) != 2 {
		t.Fatalf("tras anegar dos salas: %d acontecimientos, want 2: %v", len(m.Acontecimientos), m.Acontecimientos)
	}
	for _, a := range m.Acontecimientos {
		if a.Codigo != events.SalaAnegada || a.Tiempo != 200 {
			t.Errorf("acontecimiento inesperado: %+v", a)
		}
	}

	// Otro tick: ya anegadas → cero acontecimientos nuevos.
	if err := Avanzar(m, 100); err != nil {
		t.Fatal(err)
	}
	if len(m.Acontecimientos) != 2 {
		t.Fatalf("tick sin transición repitió avisos: %v", m.Acontecimientos)
	}

	// Bomba de h1 encendida, generador encendido (sin corriente no bombea) y
	// 200 s: h1 drena a 0 → secada una vez; h2 sigue anegada.
	_ = Actuar(m, "e1", AccionEncender)
	_ = Actuar(m, "e2", AccionEncender)
	if err := Avanzar(m, 200); err != nil {
		t.Fatal(err)
	}
	if m.Acontecimientos[len(m.Acontecimientos)-1].Codigo != events.SalaSecada ||
		m.Acontecimientos[len(m.Acontecimientos)-1].Sala != "h1" {
		t.Fatalf("falta el aviso de secado de h1: %v", m.Acontecimientos)
	}
	if len(m.Acontecimientos) != 5 { // 2 anegadas + encender bomba + encender generador + secada
		t.Fatalf("historial: %d, want 5: %v", len(m.Acontecimientos), m.Acontecimientos)
	}
}

// Acciones con cambio real generan acontecimiento; las idempotentes no.
func TestEventosDeAccion(t *testing.T) {
	m := mundoTest(t)
	_ = Actuar(m, "e1", AccionEncender)
	_ = Actuar(m, "e1", AccionEncender) // idempotente → sin evento
	_ = Actuar(m, "e1", AccionApagar)
	_ = Actuar(m, "e1", AccionApagar) // idempotente → sin evento
	if len(m.Acontecimientos) != 2 {
		t.Fatalf("%d acontecimientos, want 2 (encender y apagar reales): %v", len(m.Acontecimientos), m.Acontecimientos)
	}
	if m.Acontecimientos[0].Codigo != events.MaquinaEncendida || m.Acontecimientos[1].Codigo != events.MaquinaApagada {
		t.Errorf("orden/códigos: %v", m.Acontecimientos)
	}
	if m.Acontecimientos[0].Maquina != "e1" || m.Acontecimientos[0].Sala != "h1" {
		t.Errorf("referencias: %v", m.Acontecimientos[0])
	}
}

// Una máquina rota no genera acontecimiento (la acción se rechaza antes).
func TestRotaSinEvento(t *testing.T) {
	m := mundoTest(t)
	m.Maquinas["e1"].Estado = world.EntidadRota
	if err := Actuar(m, "e1", AccionEncender); err == nil {
		t.Fatal("rota no rechazada")
	}
	if len(m.Acontecimientos) != 0 {
		t.Fatalf("acción fallida dejó acontecimiento: %v", m.Acontecimientos)
	}
}

// Determinismo del historial completo: misma secuencia → mismos eventos.
func TestHistorialDeterminista(t *testing.T) {
	secuencia := func() []events.Acontecimiento {
		m := mundoTest(t)
		_ = Actuar(m, "e1", AccionEncender)
		_ = Avanzar(m, 50)
		_ = Actuar(m, "e1", AccionApagar)
		_ = Avanzar(m, 100)
		_ = Avanzar(m, 100)
		return m.Acontecimientos
	}
	if a, b := secuencia(), secuencia(); !reflect.DeepEqual(a, b) {
		t.Fatalf("historiales divergen:\n%v\n%v", a, b)
	}
}
