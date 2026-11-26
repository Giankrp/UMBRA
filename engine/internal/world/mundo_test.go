package world

import (
	"testing"

	"github.com/Giankrp/umbra/engine/internal/generator"
)

func planoDePrueba(t *testing.T, semilla uint64) generator.Plano {
	t.Helper()
	cfg, err := generator.Normalizar(generator.Config{
		Semilla: semilla, NumHabitaciones: 4, TamanioHabitaciones: "medio",
		Deterioro: 0.4, Humedad: 0.2, InundacionInicial: 0.25,
	})
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	p, err := generator.GenerarPlano(cfg)
	if err != nil {
		t.Fatalf("GenerarPlano: %v", err)
	}
	return p
}

// Estado inicial correcto: solo las salas con fuga reciben el agua inicial;
// las demás nacen secas. Las máquinas nacen apagadas salvo la fuga, que nace
// encendida (rotura activa). Tiempo en 0.
func TestNuevoEstadoInicial(t *testing.T) {
	p := planoDePrueba(t, 777)
	conFuga := map[string]bool{}
	for _, e := range p.Entidades {
		if e.Tipo == "fuga" {
			conFuga[e.Habitacion] = true
		}
	}
	deterioroPorSala := map[string]float64{}
	for _, h := range p.Habitaciones {
		deterioroPorSala[h.ID] = h.DeterioroInicial
	}
	m, err := Nuevo(p)
	if err != nil {
		t.Fatalf("Nuevo: %v", err)
	}
	if m.TiempoSimulado != 0 {
		t.Errorf("tiempo: got %d, want 0", m.TiempoSimulado)
	}
	if len(m.Salas) != len(p.Habitaciones) {
		t.Fatalf("salas: %d vs %d", len(m.Salas), len(p.Habitaciones))
	}
	for id, s := range m.Salas {
		aguaEsperada := 0.0
		if conFuga[id] {
			aguaEsperada = 0.25
		}
		if s.NivelAgua != aguaEsperada {
			t.Errorf("sala %s: agua %v, want %v", id, s.NivelAgua, aguaEsperada)
		}
		if s.Humedad != 0.2 {
			t.Errorf("sala %s: humedad %v, want 0.2", id, s.Humedad)
		}
		if s.DeterioroInicial != deterioroPorSala[id] {
			t.Errorf("sala %s: deterioroInicial %v, want %v", id, s.DeterioroInicial, deterioroPorSala[id])
		}
	}
	if len(m.Maquinas) != len(p.Entidades) {
		t.Fatalf("máquinas: %d vs %d", len(m.Maquinas), len(p.Entidades))
	}
	for id, e := range m.Maquinas {
		estadoEsperado := EntidadApagada
		if e.Tipo == "fuga" {
			estadoEsperado = EntidadEncendida
		}
		if e.Estado != estadoEsperado {
			t.Errorf("máquina %s: estado %q, want %q", id, e.Estado, estadoEsperado)
		}
		if e.Desgaste != 0 {
			t.Errorf("máquina %s: desgaste inicial %v, want 0", id, e.Desgaste)
		}
		if _, ok := m.Sala(e.SalaID); !ok {
			t.Errorf("máquina %s en sala inexistente %q", id, e.SalaID)
		}
	}
}

// La inundación inicial no es global: solo la recibe la sala que tiene una
// fuga. Una sala sin fuga no puede nacer mojada ni con config > 0.
func TestNuevoInundacionSoloSalasConFuga(t *testing.T) {
	p := generator.Plano{
		VersionGenerador: generator.Version,
		Config:           generator.Config{Semilla: 1, NumHabitaciones: 2, Humedad: 0.1, InundacionInicial: 0.5},
		Habitaciones: []generator.Habitacion{
			{ID: "h1", Tipo: "sala-de-bombas", BBox: [4]float64{0, 0, 4, 4}},
			{ID: "h2", Tipo: "almacen", BBox: [4]float64{4, 0, 4, 4}},
		},
		Entidades: []generator.Entidad{
			{ID: "e1", Tipo: "fuga", Habitacion: "h1", Posicion: [3]float64{2, 0, 2}},
		},
	}
	m, err := Nuevo(p)
	if err != nil {
		t.Fatalf("Nuevo: %v", err)
	}
	if got := m.Salas["h1"].NivelAgua; got != 0.5 {
		t.Errorf("h1 (con fuga): agua %v, want 0.5", got)
	}
	if got := m.Salas["h2"].NivelAgua; got != 0 {
		t.Errorf("h2 (sin fuga): agua %v, want 0", got)
	}
}

// El mundo NO muta el plano: dos mundos del mismo plano comparten la misma
// descripción estática y estados independientes.
func TestNuevoNoMutacPlano(t *testing.T) {
	p := planoDePrueba(t, 777)
	a, err := Nuevo(p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Nuevo(p)
	if err != nil {
		t.Fatal(err)
	}
	for id, s := range a.Salas {
		s.NivelAgua = 0.9
		delete(a.Salas, id)
		break
	}
	conFuga := map[string]bool{}
	for _, e := range p.Entidades {
		if e.Tipo == "fuga" {
			conFuga[e.Habitacion] = true
		}
	}
	for id, s := range b.Salas {
		aguaEsperada := 0.0
		if conFuga[id] {
			aguaEsperada = 0.25
		}
		if s.NivelAgua != aguaEsperada {
			t.Fatalf("el estado de un mundo contaminó a otro construido del mismo plano (sala %s: %v, want %v)", id, s.NivelAgua, aguaEsperada)
		}
	}
	if len(b.Salas) != len(p.Habitaciones) {
		t.Fatal("b perdió salas al mutar a")
	}
}

// Planos fabricados mal: IDs duplicados o máquina huérfana deben ser error,
// nunca un estado raro.
func TestNuevoRechazaPlanosRotos(t *testing.T) {
	dupSalas := generator.Plano{
		VersionGenerador: generator.Version,
		Habitaciones: []generator.Habitacion{
			{ID: "h1", BBox: [4]float64{0, 0, 4, 4}},
			{ID: "h1", BBox: [4]float64{4, 0, 4, 4}},
		},
	}
	if _, err := Nuevo(dupSalas); err == nil {
		t.Error("IDs de sala duplicados no rechazados")
	}

	dupMaq := generator.Plano{
		VersionGenerador: generator.Version,
		Habitaciones:     []generator.Habitacion{{ID: "h1", BBox: [4]float64{0, 0, 4, 4}}},
		Entidades: []generator.Entidad{
			{ID: "e1", Habitacion: "h1"},
			{ID: "e1", Habitacion: "h1"},
		},
	}
	if _, err := Nuevo(dupMaq); err == nil {
		t.Error("IDs de entidad duplicados no rechazados")
	}

	huerfana := generator.Plano{
		VersionGenerador: generator.Version,
		Habitaciones:     []generator.Habitacion{{ID: "h1", BBox: [4]float64{0, 0, 4, 4}}},
		Entidades:        []generator.Entidad{{ID: "e1", Habitacion: "h404"}},
	}
	if _, err := Nuevo(huerfana); err == nil {
		t.Error("entidad huérfana no rechazada")
	}
}

// Getters: ID desconocido → not found sin pánico.
func TestBusquedas(t *testing.T) {
	m, err := Nuevo(planoDePrueba(t, 42))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Sala("no-existe"); ok {
		t.Error("Sala encontró una ID inexistente")
	}
	if _, ok := m.Maquina("no-existe"); ok {
		t.Error("Maquina encontró una ID inexistente")
	}
	for id := range m.Salas {
		if s, ok := m.Sala(id); !ok || s.ID != id {
			t.Fatalf("Sala(%q) inconsistente", id)
		}
	}
}

// Los IDs ordenados son el contrato de determinismo que consumen simulación
// y API: mismo conjunto de maps, mismo orden en cada llamada.
func TestIDsOrdenados(t *testing.T) {
	m, err := Nuevo(planoDePrueba(t, 42))
	if err != nil {
		t.Fatal(err)
	}
	salas := m.IDsSalas()
	maquinas := m.IDsMaquinas()
	if len(salas) == 0 || len(maquinas) == 0 {
		t.Fatal("mundo sin salas o máquinas")
	}
	for i := 1; i < len(salas); i++ {
		if salas[i-1] >= salas[i] {
			t.Fatalf("salas desordenadas: %v", salas)
		}
	}
	for i := 1; i < len(maquinas); i++ {
		if maquinas[i-1] >= maquinas[i] {
			t.Fatalf("máquinas desordenadas: %v", maquinas)
		}
	}
}
