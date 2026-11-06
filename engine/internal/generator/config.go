package generator

import "fmt"

// Config es la configuración de generación del plano. El contrato v0 vive en
// docs/API.md (POST /api/world/generate); las claves JSON están en español por
// convención del proyecto (el visor ya usa "posicion", "tinte", "yaw").
type Config struct {
	Semilla             uint64  `json:"semilla"`
	TipoInstalacion     string  `json:"tipoInstalacion"`
	NumHabitaciones     int     `json:"numHabitaciones"`
	TamanioHabitaciones string  `json:"tamanioHabitaciones"`
	Edad                int     `json:"edad"`
	Deterioro           float64 `json:"deterioro"`
	Humedad             float64 `json:"humedad"`
	InundacionInicial   float64 `json:"inundacionInicial"`
}

// Valores del contrato v0 (docs/API.md).
const (
	tipoIndustrial = "industrial" // único tipo del MVP

	tamanioPequeno = "pequeno"
	tamanioMedio   = "medio"
	tamanioGrande  = "grande"

	minHabitaciones, maxHabitaciones = 1, 16
	maxEdad                          = 100
)

// ErrorValidacion identifica el campo concreto rechazado por Normalizar. El
// límite HTTP la traduce a {"error":{"code":"CONFIG_INVALIDA","campo":…,
// "message":…}} (docs/API.md) — aquí no hay nada de JSON todavía.
type ErrorValidacion struct {
	Campo   string
	Mensaje string
}

func (e *ErrorValidacion) Error() string {
	return fmt.Sprintf("%s: %s", e.Campo, e.Mensaje)
}

func errorCampo(campo, formato string, args ...any) error {
	return &ErrorValidacion{Campo: campo, Mensaje: fmt.Sprintf(formato, args...)}
}

// Normalizar aplica los defaults de los campos opcionales y rechaza todo valor
// fuera del contrato. Es la única puerta al generador: o config válida y
// normalizada, o error con el campo señalado — nunca defaults silenciosos para
// datos explícitos inválidos (AGENTS.md: validar en los límites).
//
// La semilla es uint64: los enteros negativos del JSON los rechaza el decoder
// en el límite HTTP antes de llegar aquí.
func Normalizar(c Config) (Config, error) {
	if c.TipoInstalacion == "" {
		c.TipoInstalacion = tipoIndustrial
	} else if c.TipoInstalacion != tipoIndustrial {
		return c, errorCampo("tipoInstalacion", "el MVP solo soporta %q, recibido %q", tipoIndustrial, c.TipoInstalacion)
	}

	if c.NumHabitaciones < minHabitaciones || c.NumHabitaciones > maxHabitaciones {
		return c, errorCampo("numHabitaciones", "debe estar entre %d y %d (obligatorio), recibido %d",
			minHabitaciones, maxHabitaciones, c.NumHabitaciones)
	}

	switch c.TamanioHabitaciones {
	case "":
		c.TamanioHabitaciones = tamanioMedio
	case tamanioPequeno, tamanioMedio, tamanioGrande:
	default:
		return c, errorCampo("tamanioHabitaciones", "debe ser %q, %q o %q, recibido %q",
			tamanioPequeno, tamanioMedio, tamanioGrande, c.TamanioHabitaciones)
	}

	if c.Edad < 0 || c.Edad > maxEdad {
		return c, errorCampo("edad", "debe estar entre 0 y %d, recibido %d", maxEdad, c.Edad)
	}

	for _, u := range []struct {
		campo string
		valor float64
	}{
		{"deterioro", c.Deterioro},
		{"humedad", c.Humedad},
		{"inundacionInicial", c.InundacionInicial},
	} {
		if err := validarUnidad(u.campo, u.valor); err != nil {
			return c, err
		}
	}

	return c, nil
}

// validarUnidad exige 0 ≤ v ≤ 1. La forma negada !(v >= 0 && v <= 1) atrapa
// también NaN/±Inf: las comparaciones con NaN son siempre falsas.
func validarUnidad(campo string, v float64) error {
	if !(v >= 0 && v <= 1) {
		return errorCampo(campo, "debe estar entre 0 y 1, recibido %v", v)
	}
	return nil
}
