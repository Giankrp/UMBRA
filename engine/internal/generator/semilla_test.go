package generator

import "testing"

// El alma del determinismo del proyecto: misma semilla → misma secuencia.
// Si esto falla, dos regeneraciones del mismo escenario divergen (docs/
// PROCEDURAL-GENERATION.md) y la simulación deja de ser reproducible.
func TestMismaSemillaMismaSecuencia(t *testing.T) {
	a, b := NuevaSecuencia(12345), NuevaSecuencia(12345)
	for i := range 1000 {
		fa, fb := a.Flotante(), b.Flotante()
		if fa != fb {
			t.Fatalf("dibujo %d de Flotante diverge: %v vs %v", i, fa, fb)
		}
		ea, eb := a.EnteroEntre(0, 9), b.EnteroEntre(0, 9)
		if ea != eb {
			t.Fatalf("dibujo %d de EnteroEntre diverge: %v vs %v", i, ea, eb)
		}
	}
}

// Semillas distintas deben alimentar secuencias distintas (si no, dos
// instalaciones "distintas" serían idénticas y el generador no generaría
// variedad — la colisión del primer dibujo tiene probabilidad ~2⁻⁵²).
func TestSemillasDistintasSecuenciasDistintas(t *testing.T) {
	a, b := NuevaSecuencia(1), NuevaSecuencia(2)
	if a.Flotante() == b.Flotante() {
		t.Fatal("semillas 1 y 2 produjeron el mismo primer Flotante: el PRNG no separa semillas")
	}
}

// EnteroEntre respeta el rango cerrado [a, b] y, en muestra grande, alcanza
// ambos extremos (si nunca tocara b, los rangos de tamaños terminarían cojos).
func TestEnteroEntreRangoYCobertura(t *testing.T) {
	s := NuevaSecuencia(777)
	minVisto, maxVisto := 99, -99
	for range 10_000 {
		v := s.EnteroEntre(3, 7)
		if v < 3 || v > 7 {
			t.Fatalf("EnteroEntre(3, 7) devolvió %v fuera del rango cerrado", v)
		}
		minVisto, maxVisto = min(minVisto, v), max(maxVisto, v)
	}
	if minVisto != 3 || maxVisto != 7 {
		t.Fatalf("en 10.000 dibujos el rango alcanzado fue [%d, %d], no [3, 7]", minVisto, maxVisto)
	}
}
