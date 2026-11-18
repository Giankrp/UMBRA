package generator

import (
	"errors"
	"math"
	"testing"
)

func configValida() Config {
	return Config{Semilla: 1, NumHabitaciones: 3}
}

func TestNormalizarAplicaDefaults(t *testing.T) {
	c, err := Normalizar(configValida())
	if err != nil {
		t.Fatalf("config válida rechazada: %v", err)
	}
	if c.TipoInstalacion != tipoIndustrial {
		t.Errorf("tipoInstalacion: %q, esperado %q", c.TipoInstalacion, tipoIndustrial)
	}
	if c.TamanioHabitaciones != tamanioMedio {
		t.Errorf("tamanioHabitaciones: %q, esperado %q", c.TamanioHabitaciones, tamanioMedio)
	}
}

func TestNormalizarRechazaYSeñalaCampo(t *testing.T) {
	casos := []struct {
		nombre string
		mutar  func(*Config)
		campo  string
	}{
		{"sin habitaciones", func(c *Config) { c.NumHabitaciones = 0 }, "numHabitaciones"},
		{"demasiadas habitaciones", func(c *Config) { c.NumHabitaciones = 17 }, "numHabitaciones"},
		{"tipo desconocido", func(c *Config) { c.TipoInstalacion = "nuclear" }, "tipoInstalacion"},
		{"tamaño desconocido", func(c *Config) { c.TamanioHabitaciones = "enorme" }, "tamanioHabitaciones"},
		{"edad negativa", func(c *Config) { c.Edad = -1 }, "edad"},
		{"edad fuera de rango", func(c *Config) { c.Edad = 101 }, "edad"},
		{"deterioro mayor que 1", func(c *Config) { c.Deterioro = 1.01 }, "deterioro"},
		{"humedad negativa", func(c *Config) { c.Humedad = -0.5 }, "humedad"},
		{"inundacion NaN", func(c *Config) { c.InundacionInicial = math.NaN() }, "inundacionInicial"},
	}
	for _, caso := range casos {
		cfg := configValida()
		caso.mutar(&cfg)
		_, err := Normalizar(cfg)
		ev, ok := errors.AsType[*ErrorValidacion](err)
		if !ok {
			t.Errorf("%s: esperado ErrorValidacion, got %v", caso.nombre, err)
			continue
		}
		if ev.Campo != caso.campo {
			t.Errorf("%s: señaló campo %q, se esperaba %q", caso.nombre, ev.Campo, caso.campo)
		}
	}
}

// Los extremos legales del contrato deben pasar (0 y 16 habitaciones, edad
// 0 y 100, unidades 0 y 1) — un rango cerrado mal escrito excluiría configs
// válidas sin avisar.
func TestNormalizarAceptaExtremosLegales(t *testing.T) {
	if _, err := Normalizar(Config{
		Semilla: 0, NumHabitaciones: 16, TamanioHabitaciones: tamanioGrande,
		Edad: maxEdad, Deterioro: 1, Humedad: 1, InundacionInicial: 1,
	}); err != nil {
		t.Errorf("extremos altos rechazados: %v", err)
	}
	if _, err := Normalizar(Config{
		Semilla: 0, NumHabitaciones: 1, TamanioHabitaciones: tamanioPequeno,
		Edad: 0, Deterioro: 0, Humedad: 0, InundacionInicial: 0,
	}); err != nil {
		t.Errorf("extremos bajos rechazados: %v", err)
	}
}

// Un Config ya normalizado es idempotente al re-normalizar (el límite puede
// recibir el plano devuelto por GET y revalidarlo sin sorpresas).
func TestNormalizarIdempotente(t *testing.T) {
	una, err := Normalizar(Config{
		Semilla: 42, TipoInstalacion: tipoIndustrial, NumHabitaciones: 5,
		TamanioHabitaciones: tamanioPequeno, Edad: 60, Deterioro: 0.65,
		Humedad: 0.8, InundacionInicial: 0.1,
	})
	if err != nil {
		t.Fatalf("primera normalización: %v", err)
	}
	dos, err := Normalizar(una)
	if err != nil {
		t.Fatalf("re-normalización: %v", err)
	}
	if dos != una {
		t.Errorf("no idempotente: %+v vs %+v", una, dos)
	}
}
