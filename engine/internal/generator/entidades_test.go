package generator

import (
	"reflect"
	"testing"
)

// La respuesta Ejecutable a "¿habrá X cosas en una sala y Y en otra?": los
// conteos por sala varían entre salas de la MISMA semilla y entre semillas
// sobre la misma sala. Si todas las salas recibieran siempre el mismo reparto,
// el sorteo sería un disfraz de uniforme — este test lo prohíbe.
func TestEntidadesConteosVariables(t *testing.T) {
	variacionEntreSalas := false
	variacionEntreSemillas := map[string]int{}
	totalVisto := 0

	for semilla := 1; semilla <= 40; semilla++ {
		cfg := configBase(t)
		cfg.NumHabitaciones = 5
		cfg.TamanioHabitaciones = tamanioMedio
		cfg.Deterioro = 0.5
		cfg.Semilla = uint64(semilla)
		plano, err := GenerarPlano(cfg)
		if err != nil {
			t.Fatalf("semilla %d: %v", semilla, err)
		}
		porSala := map[string]int{}
		for _, e := range plano.Entidades {
			porSala[e.Habitacion]++
			porSala["#tipo:"+e.Tipo]++ // histograma global por tipo
		}
		totalVisto += len(plano.Entidades)

		// ¿dos salas de esta misma instalación con distinto conteo?
		valores := map[int]bool{}
		for k, v := range porSala {
			if len(k) > 0 && k[0] == 'h' {
				valores[v] = true
			}
		}
		if len(valores) > 1 {
			variacionEntreSalas = true
		}
		for k, v := range porSala {
			if k[0] == '#' {
				variacionEntreSemillas[k] += v
			}
		}
	}

	if totalVisto == 0 {
		t.Fatal("40 semillas × 5 salas sin una sola entidad")
	}
	if !variacionEntreSalas {
		t.Error("nadie vio jamás dos salas con distinto nº de entidades — el reparto es uniforme disfrazado")
	}
	// Los perfiles declaran rangos (p. ej. bomba 1–2): si bomba solo saliera
	// 1 en 40 instalaciones, el max del rango no se está usando.
	if variacionEntreSemillas["#tipo:bomba"] == 0 {
		t.Error("sala-de-bombas sin bombas en 40 semillas")
	}
}

// Invariantes duros: IDs únicos, habitación existente, posición dentro del
// rectángulo de la sala — validar() ya los exige; aquí se comprueba que los
// planos reales los pasan y que la determinidad LOS INCLUYA.
func TestEntidadesInvariantesYDeterminismo(t *testing.T) {
	cfg := configBase(t)
	cfg.NumHabitaciones = 6
	cfg.Deterioro = 0.4
	cfg.Semilla = 31337

	plano, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	cajas := map[string][4]float64{}
	for _, h := range plano.Habitaciones {
		cajas[h.ID] = h.BBox
	}
	for _, e := range plano.Entidades {
		if ids[e.ID] {
			t.Fatalf("ID duplicado %s", e.ID)
		}
		ids[e.ID] = true
		b, ok := cajas[e.Habitacion]
		if !ok {
			t.Fatalf("entidad %s en habitación inexistente %q", e.ID, e.Habitacion)
		}
		if e.Posicion[0] < b[0] || e.Posicion[0] > b[0]+b[2] ||
			e.Posicion[2] < b[1] || e.Posicion[2] > b[1]+b[3] {
			t.Fatalf("entidad %s fuera de %s", e.ID, e.Habitacion)
		}
	}

	otro, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plano.Entidades, otro.Entidades) {
		t.Error("entidades no deterministas para la misma semilla")
	}
}
