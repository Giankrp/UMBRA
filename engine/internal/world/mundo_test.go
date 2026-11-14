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

// Estado inicial correcto: todas las salas con el agua de la config, todas las
// máquinas apagadas y con su sala existente, tiempo en 0.
func TestNuevoEstadoInicial(t *testing.T) {
	p := planoDePrueba(t, 777)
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
		if s.NivelAgua != 0.25 {
			t.Errorf("sala %s: agua %v, want 0.25", id, s.NivelAgua)
		}
		if s.Humedad != 0.2 {
			t.Errorf("sala %s: humedad %v, want 0.2", id, s.Humedad)
		}
	}
	if len(m.Maquinas) != len(p.Entidades) {
		t.Fatalf("máquinas: %d vs %d", len(m.Maquinas), len(p.Entidades))
	}
	for id, e := range m.Maquinas {
		if e.Estado != EntidadApagada {
			t.Errorf("máquina %s: estado %q, want apagada", id, e.Estado)
		}
		if _, ok := m.Sala(e.SalaID); !ok {
			t.Errorf("máquina %s en sala inexistente %q", id, e.SalaID)
		}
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
	for _, s := range b.Salas {
		if s.NivelAgua != 0.25 {
			t.Fatal("el estado de un mundo contaminó a otro construido del mismo plano")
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
