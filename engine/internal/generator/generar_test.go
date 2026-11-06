package generator

import (
	"math"
	"reflect"
	"testing"
)

func configBase(t *testing.T) Config {
	t.Helper()
	c, err := Normalizar(Config{Semilla: 7, NumHabitaciones: 1})
	if err != nil {
		t.Fatalf("config base inválida: %v", err)
	}
	return c
}

// La fórmula de derivación es la promesa de que "no hay paredes volando":
// por cada habitación w×d celdas → exactamente cW·cD suelos, 2(cW+cD) muros
// y 4 postes. Se comprueba contra TODAS las semilllas y tamaños posibles.
func TestDerivacionRespetaFormula(t *testing.T) {
	for _, tamanio := range []string{tamanioPequeno, tamanioMedio, tamanioGrande} {
		for semilla := range 200 {
			cfg := configBase(t)
			cfg.TamanioHabitaciones = tamanio
			cfg.Semilla = uint64(semilla)
			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("GenerarPlano(%s, semilla %d): %v", tamanio, semilla, err)
			}

			hab := plano.Habitaciones[0]
			cW := int(hab.BBox[2] / reticula)
			cD := int(hab.BBox[3] / reticula)

			// dimensiones múltiplos de 4 m, siempre dentro del rango del tamaño
			minC, maxC := rangoCeldas(tamanio)
			if cW < minC || cW > maxC || cD < minC || cD > maxC {
				t.Fatalf("%s semilla %d: celdas (%d,%d) fuera de rango [%d,%d]",
					tamanio, semilla, cW, cD, minC, maxC)
			}

			esperado := cW*cD + 2*(cW+cD) + 4
			if len(plano.Colocaciones) != esperado {
				t.Fatalf("%s semilla %d: %d colocaciones, la fórmula exige %d (%dx%d celdas)",
					tamanio, semilla, len(plano.Colocaciones), esperado, cW, cD)
			}

			// cada colocación referencia una habitación existente
			for _, col := range plano.Colocaciones {
				if col.Habitacion != hab.ID {
					t.Fatalf("colocación %v huérfana (habitación %q)", col.Modulo, col.Habitacion)
				}
			}
		}
	}
}

// Geometría exacta de la convención para una 4×4 (pequeno, 1 celda):
// muros a 0,1 m por fuera del borde, postes en los vértices, suelo al centro.
func TestDerivacionGeometriaCeldaUnica(t *testing.T) {
	cfg := configBase(t)
	cfg.TamanioHabitaciones = tamanioPequeno
	cfg.Deterioro = 0 // tintes neutros: [1,1,1] exactos
	plano, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}

	deseadas := []struct {
		modulo string
		x, z   float64
		yaw    float64
	}{
		{"floor", 2, 2, 0},
		{"wall-straight", -0.1, 2, yawLateral},
		{"wall-straight", 4.1, 2, yawLateral},
		{"wall-straight", 2, -0.1, 0},
		{"wall-straight", 2, 4.1, 0},
		{"corner-outer", -0.1, -0.1, 0},
		{"corner-outer", 4.1, -0.1, 0},
		{"corner-outer", -0.1, 4.1, 0},
		{"corner-outer", 4.1, 4.1, 0},
	}
	if len(plano.Colocaciones) != len(deseadas) {
		t.Fatalf("%d colocaciones, se esperaban %d", len(plano.Colocaciones), len(deseadas))
	}
	for i, q := range deseadas {
		c := plano.Colocaciones[i]
		if c.Modulo != q.modulo ||
			math.Abs(c.Posicion[0]-q.x) > 1e-9 ||
			math.Abs(c.Posicion[2]-q.z) > 1e-9 ||
			math.Abs(c.Yaw-q.yaw) > 1e-9 {
			t.Errorf("colocación %d: got %v en (%.2f,%.2f) yaw %.3f, want %v en (%.2f,%.2f) yaw %.3f",
				i, c.Modulo, c.Posicion[0], c.Posicion[2], c.Yaw, q.modulo, q.x, q.z, q.yaw)
		}
		if !reflect.DeepEqual(c.Tinte, []float64{1, 1, 1}) {
			t.Errorf("colocación %d con deterioro 0 debe tinte [1,1,1], got %v", i, c.Tinte)
		}
	}
}

// Determinismo de plano completo: misma config → misma respuesta byte a
// byte (struct a struct). Y con deterioro alto, los tintes de piezas
// distintas deben poder diferir (si no, la variedad visual no existe).
func TestPlanoDeterministaYVariedad(t *testing.T) {
	cfg := configBase(t)
	cfg.TamanioHabitaciones = tamanioGrande
	cfg.Deterioro = 0.65

	p1, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p1, p2) {
		t.Fatal("dos GenerarPlano con config idéntica divergieron")
	}

	// con 0,65 de deterioro al menos dos piezas deben llevar tintes distintos
	unicos := map[[3]float64]bool{}
	for _, c := range p1.Colocaciones {
		unicos[[3]float64{c.Tinte[0], c.Tinte[1], c.Tinte[2]}] = true
	}
	if len(unicos) < 2 {
		t.Error("con deterioro 0,65 todos los tintes son idénticos — no hay variedad")
	}
}

// El tinte debe respetar su banda pactada: 1 ± deterioro·0,15.
func TestTinteDentroDeBanda(t *testing.T) {
	cfg := configBase(t)
	cfg.Deterioro = 1 // amplitud máxima: [0.85, 1.15]
	for semilla := range 50 {
		cfg.Semilla = uint64(semilla)
		plano, err := GenerarPlano(cfg)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range plano.Colocaciones {
			for _, v := range c.Tinte {
				if v < 0.85 || v > 1.15 {
					t.Fatalf("semilla %d: tinte %v fuera de banda [0.85, 1.15]", semilla, c.Tinte)
				}
			}
		}
	}
}
