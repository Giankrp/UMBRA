package simulation

import (
	"errors"
	"math"
	"testing"

	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/generator"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// Mundo de prueba determinista (reglas v0.1): dos salas con fuga cada una,
// una bomba y un generador en h1 — así el drenaje puede condicionarse a la
// corriente sin reescribir cada test.
func mundoTest(t *testing.T) *world.Mundo {
	t.Helper()
	p := generator.Plano{
		VersionGenerador: generator.Version,
		Config:           generator.Config{Semilla: 1, NumHabitaciones: 2, Humedad: 0.2},
		Habitaciones: []generator.Habitacion{
			{ID: "h1", Tipo: "sala-de-bombas", BBox: [4]float64{0, 0, 4, 4}},
			{ID: "h2", Tipo: "almacen", BBox: [4]float64{4, 0, 4, 4}},
		},
		Entidades: []generator.Entidad{
			{ID: "e1", Tipo: "bomba", Habitacion: "h1", Posicion: [3]float64{2, 0, 2}},
			{ID: "e2", Tipo: "generador", Habitacion: "h1", Posicion: [3]float64{2, 0, 2.5}},
			{ID: "e3", Tipo: "fuga", Habitacion: "h1", Posicion: [3]float64{1, 0, 1}},
			{ID: "e4", Tipo: "fuga", Habitacion: "h2", Posicion: [3]float64{5, 0, 1}},
		},
	}
	m, err := world.Nuevo(p)
	if err != nil {
		t.Fatalf("mundo de prueba: %v", err)
	}
	return m
}

// v0.1: SOLO las salas con fuga acumulan (el fixture tiene fuga en ambas →
// suben las dos; una tercera sala sin fuga probaría lo contrario abajo).
func TestAvanzarFugaSubeTiempoAcumula(t *testing.T) {
	m := mundoTest(t)
	if err := Avanzar(m, 10); err != nil {
		t.Fatal(err)
	}
	if m.TiempoSimulado != 10 {
		t.Errorf("tiempo: %d, want 10", m.TiempoSimulado)
	}
	// Bomba apagada y generador apagado → sin drenaje: fuga neta +0.01·10 en
	// cada sala CON FUGA (las dos del fixture).
	for id, s := range m.Salas {
		if diff := s.NivelAgua - 0.1; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("sala %s: agua %v, want 0.1", id, s.NivelAgua)
		}
	}
}

func TestAvanzarBombaEncendidaDrena(t *testing.T) {
	m := mundoTest(t)
	// Pre-anegar las dos salas a tope. Bomba sin corriente primero: el mero
	// hecho de encenderla NO drena si el generador está apagado (regla v0.1).
	for _, s := range m.Salas {
		s.NivelAgua = 1.0
	}
	if err := Actuar(m, "e1", AccionEncender); err != nil {
		t.Fatal(err)
	}
	if err := Avanzar(m, 10); err != nil {
		t.Fatal(err)
	}
	if got := m.Salas["h1"].NivelAgua; got != 1.0 {
		t.Fatalf("bomba encendida SIN corriente drenó (%v) — want 1.0", got)
	}
	// Corriente: el generador e2 encendido habilita el bombeo.
	if err := Actuar(m, "e2", AccionEncender); err != nil {
		t.Fatal(err)
	}
	if !CorrienteDisponible(m) {
		t.Fatal("generador encendido y sigue sin corriente")
	}
	if err := Avanzar(m, 10); err != nil {
		t.Fatal(err)
	}
	// h1: fuga 0.01 − bombeo 0.02 = −0.01/s → 1.0 − 0.1 = 0.9
	// h2: solo fuga → ya estaba a 1 y queda clampeada en 1.
	if got := m.Salas["h1"].NivelAgua; got < 0.9-1e-9 || got > 0.9+1e-9 {
		t.Errorf("h1 con bomba encendida y corriente: agua %v, want 0.9", got)
	}
	if got := m.Salas["h2"].NivelAgua; got != 1.0 {
		t.Errorf("h2 sin bomba: agua %v, want 1.0 (clamp)", got)
	}
}

func TestAvanzarClampCero(t *testing.T) {
	m := mundoTest(t)
	if err := Actuar(m, "e1", AccionEncender); err != nil {
		t.Fatal(err)
	}
	if err := Actuar(m, "e2", AccionEncender); err != nil { // con corriente
		t.Fatal(err)
	}
	m.Salas["h1"].NivelAgua = 0.05
	if err := Avanzar(m, 100); err != nil { // drenaje neto −1.0 → no pasa de 0
		t.Fatal(err)
	}
	if m.Salas["h1"].NivelAgua != 0 {
		t.Errorf("h1: %v, want 0 (clamp inferior)", m.Salas["h1"].NivelAgua)
	}
}

// Sala sin fuga = sala seca para siempre (sin bombeo que la vacíe ni goteo
// que la llene): la premisa de "agua solo donde hay fuga".
func TestSinFugaNoSubeAgua(t *testing.T) {
	p := generator.Plano{
		VersionGenerador: generator.Version,
		Config:           generator.Config{Semilla: 1, NumHabitaciones: 1},
		Habitaciones: []generator.Habitacion{
			{ID: "h1", Tipo: "sala-electrica", BBox: [4]float64{0, 0, 4, 4}},
		},
		Entidades: []generator.Entidad{
			{ID: "e1", Tipo: "cuadro-electrico", Habitacion: "h1", Posicion: [3]float64{2, 0, 2}},
		},
	}
	m, err := world.Nuevo(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := Avanzar(m, 300); err != nil {
		t.Fatal(err)
	}
	if m.Salas["h1"].NivelAgua != 0 {
		t.Errorf("sala sin fuga acumuló agua: %v", m.Salas["h1"].NivelAgua)
	}
	if CorrienteDisponible(m) {
		t.Error("un cuadro eléctrico no puede dar corriente")
	}
}

// sinFugas aísla la humedad del aporte de agua para probar la convergencia.
func sinFugas(m *world.Mundo) *world.Mundo {
	for id, e := range m.Maquinas {
		if e.Tipo == TipoFuga {
			delete(m.Maquinas, id)
		}
	}
	return m
}

// Humedad v0.2: con la sala anegada, el objetivo es base + 0.5 y un paso de
// 120 s recorre todo el hueco (tau = 120 s).
func TestHumedadConvergeAlAgua(t *testing.T) {
	m := sinFugas(mundoTest(t))
	s := m.Salas["h1"]
	s.NivelAgua = 1.0
	s.Humedad = 0.2
	if err := Avanzar(m, 120); err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Humedad-0.7) > 1e-9 {
		t.Errorf("h1 anegada: humedad %v, want 0.7", s.Humedad)
	}
	if math.Abs(m.Salas["h2"].Humedad-0.2) > 1e-9 {
		t.Errorf("h2 seca: humedad %v, want 0.2 (base)", m.Salas["h2"].Humedad)
	}
}

// Sin agua, la humedad vuelve a la base de la config.
func TestHumedadSeSecaSinAgua(t *testing.T) {
	m := sinFugas(mundoTest(t))
	s := m.Salas["h1"]
	s.NivelAgua = 0
	s.Humedad = 0.9
	if err := Avanzar(m, 120); err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Humedad-0.2) > 1e-9 {
		t.Errorf("h1 seca: humedad %v, want 0.2", s.Humedad)
	}
}

// Un paso parcial recorre la fracción correspondiente del hueco (60 s = 50%).
func TestHumedadPasoParcial(t *testing.T) {
	m := sinFugas(mundoTest(t))
	s := m.Salas["h1"]
	s.NivelAgua = 1.0
	s.Humedad = 0.2
	if err := Avanzar(m, 60); err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Humedad-0.45) > 1e-9 {
		t.Errorf("h1 60 s: humedad %v, want 0.45", s.Humedad)
	}
}

// El clamp superior/inferior aguanta bases extremas.
func TestHumedadClamp(t *testing.T) {
	m := sinFugas(mundoTest(t))
	s := m.Salas["h1"]
	m.Plano.Config.Humedad = 1.0
	s.NivelAgua = 1.0
	s.Humedad = 0.99
	if err := Avanzar(m, 300); err != nil {
		t.Fatal(err)
	}
	if s.Humedad > 1.0 || s.Humedad < 0.0 {
		t.Errorf("humedad fuera de rango: %v", s.Humedad)
	}

	m.Plano.Config.Humedad = 0.0
	s.NivelAgua = 0.0
	s.Humedad = 0.01
	if err := Avanzar(m, 300); err != nil {
		t.Fatal(err)
	}
	if s.Humedad > 1.0 || s.Humedad < 0.0 {
		t.Errorf("humedad fuera de rango: %v", s.Humedad)
	}
}

// Dos fugas en la misma sala riegan el doble (aportes por máquina, no
// booleano por sala).
func TestFugasMultiplesAcumulanDoble(t *testing.T) {
	p := generator.Plano{
		VersionGenerador: generator.Version,
		Config:           generator.Config{Semilla: 1, NumHabitaciones: 1},
		Habitaciones: []generator.Habitacion{
			{ID: "h1", Tipo: "almacen", BBox: [4]float64{0, 0, 4, 4}},
		},
		Entidades: []generator.Entidad{
			{ID: "e1", Tipo: "fuga", Habitacion: "h1", Posicion: [3]float64{1, 0, 1}},
			{ID: "e2", Tipo: "fuga", Habitacion: "h1", Posicion: [3]float64{2, 0, 2}},
		},
	}
	m, err := world.Nuevo(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := Avanzar(m, 10); err != nil {
		t.Fatal(err)
	}
	if got := m.Salas["h1"].NivelAgua; got < 0.2-1e-9 || got > 0.2+1e-9 {
		t.Errorf("dos fugas 10 s: agua %v, want 0.2", got)
	}
}

// Apagar el último generador corta la red: la bomba encendida sigue
// encendida (el estado pedido por el usuario es verdad) pero deja de bombear.
func TestCorteDeCorrienteDetieneDrenaje(t *testing.T) {
	m := mundoTest(t)
	_ = Actuar(m, "e1", AccionEncender)
	_ = Actuar(m, "e2", AccionEncender)
	m.Salas["h1"].NivelAgua = 0.5
	if err := Avanzar(m, 10); err != nil { // con corriente: drena
		t.Fatal(err)
	}
	if m.Salas["h1"].NivelAgua >= 0.5 {
		t.Fatalf("con corriente y bomba encendida no drenó: %v", m.Salas["h1"].NivelAgua)
	}
	_ = Actuar(m, "e2", AccionApagar)
	if CorrienteDisponible(m) {
		t.Fatal("generador apagado y sigue habiendo corriente")
	}
	antes := m.Salas["h1"].NivelAgua
	if err := Avanzar(m, 10); err != nil { // sin corriente: solo la fuga
		t.Fatal(err)
	}
	if got := m.Salas["h1"].NivelAgua; got <= antes {
		t.Errorf("sin corriente la sala debería crecer de nuevo: %v → %v", antes, got)
	}
	if m.Maquinas["e1"].Estado != world.EntidadEncendida {
		t.Error("el corte de corriente NO debe cambiar el estado pedido por el usuario")
	}
}

// Una fuga no es operable: no admite encender/apagar (ACCION_NO_PERMITIDA).
// Una fuga apagada no riega: el estado lógico es el que manda, no la mera
// presencia de la entidad. La fuga normal nace encendida (world.Nuevo).
func TestFugaApagadaNoRiega(t *testing.T) {
	m := mundoTest(t)
	for _, s := range m.Salas {
		s.NivelAgua = 0
	}
	for _, e := range m.Maquinas {
		if e.Tipo == TipoFuga {
			e.Estado = world.EntidadApagada
		}
	}
	if err := Avanzar(m, 10); err != nil {
		t.Fatal(err)
	}
	for id, s := range m.Salas {
		if s.NivelAgua != 0 {
			t.Errorf("sala %s con fuga apagada acumuló agua: %v", id, s.NivelAgua)
		}
	}
}

// Avería determinista por desgaste: humedad y deterioro altos aceleran el
// fallo; la máquina rota deja de operar y el evento se registra una sola vez.
func TestAveriaPorDesgaste(t *testing.T) {
	m := mundoTest(t)
	s := m.Salas["h1"]
	s.Humedad = 1
	s.DeterioroInicial = 1
	if err := Actuar(m, "e2", AccionEncender); err != nil { // generador
		t.Fatal(err)
	}
	for range 2 {
		if err := Avanzar(m, 300); err != nil {
			t.Fatal(err)
		}
	}
	e := m.Maquinas["e2"]
	if e.Estado != world.EntidadRota {
		t.Fatalf("generador: estado %q, want rota (desgaste %v)", e.Estado, e.Desgaste)
	}
	if e.Desgaste != 1 {
		t.Errorf("desgaste: got %v, want 1", e.Desgaste)
	}
	averias := 0
	for _, a := range m.Acontecimientos {
		if a.Codigo == events.MaquinaAveriada && a.Maquina == "e2" {
			averias++
		}
	}
	if averias != 1 {
		t.Errorf("eventos de avería para e2: got %d, want 1", averias)
	}
	antes := len(m.Acontecimientos)
	if err := Avanzar(m, 300); err != nil {
		t.Fatal(err)
	}
	if len(m.Acontecimientos) != antes {
		t.Errorf("la máquina rota volvió a generar eventos: %d → %d", antes, len(m.Acontecimientos))
	}
}

// Sin corriente la bomba no trabaja ni acumula desgaste, aunque esté encendida.
func TestBombaSinCorrienteNoSeDesgasta(t *testing.T) {
	m := mundoTest(t)
	s := m.Salas["h1"]
	s.Humedad = 1
	s.DeterioroInicial = 1
	if err := Actuar(m, "e1", AccionEncender); err != nil {
		t.Fatal(err)
	}
	if err := Avanzar(m, 300); err != nil {
		t.Fatal(err)
	}
	e := m.Maquinas["e1"]
	if e.Desgaste != 0 {
		t.Errorf("bomba sin corriente: desgaste %v, want 0", e.Desgaste)
	}
	if e.Estado != world.EntidadEncendida {
		t.Errorf("bomba sin corriente: estado %q, want encendida", e.Estado)
	}
}

func TestFugaNoAccionable(t *testing.T) {
	m := mundoTest(t)
	if err := Actuar(m, "e3", AccionEncender); !errors.Is(err, ErrAccionNoPermitida) {
		t.Errorf("encender una fuga: %v, want ErrAccionNoPermitida", err)
	}
	if err := Actuar(m, "e3", AccionApagar); !errors.Is(err, ErrAccionNoPermitida) {
		t.Errorf("apagar una fuga: %v", err)
	}
	if m.Maquinas["e3"].Estado != world.EntidadEncendida {
		t.Error("la acción rechazada mutó la fuga")
	}
	if len(m.Acontecimientos) != 0 {
		t.Errorf("rechazo sin acontecimiento, got %v", m.Acontecimientos)
	}
}

func TestAvanzarRechazaTiempoInvalidoSinMutar(t *testing.T) {
	for _, segundos := range []int64{0, -5, DuracionMaxima + 1} {
		m := mundoTest(t)
		antes := m.Salas["h1"].NivelAgua
		err := Avanzar(m, segundos)
		if !errors.Is(err, ErrTiempoInvalido) {
			t.Fatalf("segundos=%d: got %v, want ErrTiempoInvalido", segundos, err)
		}
		if m.Salas["h1"].NivelAgua != antes || m.TiempoSimulado != 0 {
			t.Errorf("segundos=%d: mutó el estado pese al rechazo", segundos)
		}
	}
}

func TestActuarTransiciones(t *testing.T) {
	m := mundoTest(t)
	e := m.Maquinas["e1"]

	if err := Actuar(m, "e1", AccionEncender); err != nil {
		t.Fatal(err)
	}
	if e.Estado != world.EntidadEncendida {
		t.Fatalf("tras encender: %q", e.Estado)
	}
	if err := Actuar(m, "e1", AccionEncender); err != nil { // idempotente
		t.Fatal(err)
	}
	if err := Actuar(m, "e1", AccionApagar); err != nil {
		t.Fatal(err)
	}
	if e.Estado != world.EntidadApagada {
		t.Fatalf("tras apagar: %q", e.Estado)
	}

	e.Estado = world.EntidadRota
	if err := Actuar(m, "e1", AccionEncender); !errors.Is(err, ErrAccionNoPermitida) {
		t.Errorf("rota no debe encender: %v", err)
	}
	if err := Actuar(m, "e1", AccionApagar); !errors.Is(err, ErrAccionNoPermitida) {
		t.Errorf("rota no debe apagarse: %v", err)
	}

	if err := Actuar(m, "no-existe", AccionEncender); !errors.Is(err, ErrEntidadNoEncontrada) {
		t.Errorf("entidad inexistente: %v", err)
	}
	if err := Actuar(m, "e1", "autodestruir"); !errors.Is(err, ErrAccionInvalida) {
		t.Errorf("acción desconocida: %v", err)
	}
}

// Determinismo: dos mundos iguales con la misma secuencia de operaciones
// terminan en el mismo estado EXACTO (mismos floats, no "parecidos").
func TestSecuenciaDeterminista(t *testing.T) {
	construir := func() *world.Mundo {
		m := mundoTest(t)
		_ = Actuar(m, "e1", AccionEncender)
		return m
	}
	a, b := construir(), construir()
	for i := range 20 {
		if err := Avanzar(a, 7); err != nil {
			t.Fatal(err)
		}
		if err := Avanzar(b, 7); err != nil {
			t.Fatal(err)
		}
		if i == 9 {
			_ = Actuar(a, "e1", AccionApagar)
			_ = Actuar(b, "e1", AccionApagar)
		}
	}
	if a.TiempoSimulado != b.TiempoSimulado {
		t.Fatal("tiempos divergen")
	}
	for id, s := range a.Salas {
		if s.NivelAgua != b.Salas[id].NivelAgua {
			t.Fatalf("sala %s: agua %v vs %v — no determinista", id, s.NivelAgua, b.Salas[id].NivelAgua)
		}
		if s.Humedad != b.Salas[id].Humedad {
			t.Fatalf("sala %s: humedad %v vs %v — no determinista", id, s.Humedad, b.Salas[id].Humedad)
		}
	}
}
