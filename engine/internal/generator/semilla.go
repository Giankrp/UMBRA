// Package generator construye el plano de la instalación a partir de la
// configuración y una semilla — todo determinista: config + semilla + versión
// del generador → resultado idéntico ([ADR-0006](../../../docs/decisions/0006-generacion-en-motor.md)).
//
// Este primer fichero aporta el núcleo: la secuencia pseudoaleatoria sembrada.
// Cada función que decide algo (posiciones, nº de habitaciones, materiales,
// tintes) recibirá la secuencia como parámetro — jamás existe estado global
// (el rand.Seed global del rand clásico está prohibido en este paquete).
package generator

import "math/rand/v2"

// Version del generador: parte del contrato de reproducibilidad — los planos
// refieren a ella y cambiar el algoritmo (incluido el desdoblamiento de la
// semilla) la hará crecer.
const Version = "v3"

// Secuencia es la fuente determinista de todas las decisiones aleatorias del
// generador. Se crea una por generación a partir de la semilla de la
// configuración y se pasa explícitamente de función en función (docs/
// SIMULATION.md: nada de aleatorio global).
type Secuencia struct {
	salida *rand.Rand
}

// NuevaSecuencia crea la secuencia a partir de una semilla de 64 bits.
//
// La semilla se desdobla en las dos palabras que PCG pide (semilla, semilla ⊕
// φ de 64 bits): ese desdoblamiento ES part del contrato de versión — alterarlo
// alteraría las secuencias históricas.
//
// El límite HTTP valida la semilla de la config (entero ≥ 0); aquí ya llega
// limpia como uint64.
func NuevaSecuencia(semilla uint64) *Secuencia {
	return &Secuencia{
		salida: rand.New(rand.NewPCG(semilla, semilla^0x9E3779B97F4A7C15)),
	}
}

// Flotante devuelve un float64 uniforme en [0, 1): la pieza base de todas las
// muestras — p. ej., "¿toca hormigón erosionado?" comparándola contra la
// probabilidad de la tabla de deterioro.
func (s *Secuencia) Flotante() float64 {
	return s.salida.Float64()
}

// EnteroEntre devuelve un entero uniforme en [a, b], extremos incluidos
// (se reclama a ≤ b; los rangos de la config se validan en el límite HTTP,
// así que aquí es contrato interno del paquete).
//
// Uso previsto: tamaños y conteos legales, p. ej. cuántas unidades de retícula
// (múltiplos de 4 m) ocupa una habitación.
func (s *Secuencia) EnteroEntre(a, b int) int {
	return a + s.salida.IntN(b-a+1)
}
