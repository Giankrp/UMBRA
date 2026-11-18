package generator

import (
	"fmt"
	"math"
)

// validar es la red de seguridad que promete PROCEDURAL-GENERATION.md: si el
// plano violara un invariante, lo DECIMOS (error → 500 en el límite), jamás
// sale una escena rota en silencio.
func esDanioValido(danio string) bool {
	for _, valido := range catalogoDanios {
		if danio == valido {
			return true
		}
	}
	return false
}

func validar(p Plano, huecos []hueco) error {
	for _, h := range p.Habitaciones {
		if h.DeterioroInicial < 0 || h.DeterioroInicial > 1 {
			return fmt.Errorf("habitación %s: deterioroInicial fuera de [0,1]: %v", h.ID, h.DeterioroInicial)
		}
		for _, danio := range h.Danios {
			if !esDanioValido(danio) {
				return fmt.Errorf("habitación %s: daño desconocido %q", h.ID, danio)
			}
		}
	}
	for i := range p.Habitaciones {
		for j := i + 1; j < len(p.Habitaciones); j++ {
			a := rectFromBBox(p.Habitaciones[i].BBox)
			b := rectFromBBox(p.Habitaciones[j].BBox)
			if a.solapa(b) {
				return fmt.Errorf("solape entre %s y %s", p.Habitaciones[i].ID, p.Habitaciones[j].ID)
			}
		}
	}
	ids := make(map[string]bool, len(p.Habitaciones))
	boxPorSala := make(map[string][4]float64, len(p.Habitaciones))
	for _, h := range p.Habitaciones {
		ids[h.ID] = true
		boxPorSala[h.ID] = h.BBox
	}
	posiciones := make(map[string]bool, len(p.Colocaciones))
	puertas := 0
	for _, c := range p.Colocaciones {
		if !ids[c.Habitacion] {
			return fmt.Errorf("colocación huérfana %s (habitación %q)", c.Modulo, c.Habitacion)
		}
		key := fmt.Sprintf("%.2f|%.2f|%.2f|%.4f", c.Posicion[0], c.Posicion[1], c.Posicion[2], c.Yaw)
		if posiciones[key] {
			return fmt.Errorf("doble módulo en la posición %s", key)
		}
		posiciones[key] = true
		if c.Modulo == "wall-door" {
			puertas++
		}
	}
	// Tabique compartido = UN muro y UNA puerta por conexión (opción 1).
	if puertas != len(huecos) {
		return fmt.Errorf("%d módulos de puerta, se esperaban %d (una por conexión)", puertas, len(huecos))
	}
	// El grafo debe ser árbol de anexión: exactamente n−1 conexiones. Menos
	// significaría una sala disjunta (inalcanzable) — inadmisible, aunque la
	// colocación parcial fuera legal.
	if len(huecos) != len(p.Habitaciones)-1 {
		return fmt.Errorf("%d conexiones para %d salas, se esperaban %d (árbol de anexión)",
			len(huecos), len(p.Habitaciones), len(p.Habitaciones)-1)
	}
	// Entidades: ID único, habitación existente, posición DENTRO de su sala y
	// NUNCA en la celda frente a una conexión (invariante de paso libre).
	seenID := make(map[string]bool, len(p.Entidades))
	for _, e := range p.Entidades {
		if seenID[e.ID] {
			return fmt.Errorf("ID de entidad duplicado: %s", e.ID)
		}
		seenID[e.ID] = true
		box, ok := boxPorSala[e.Habitacion]
		if !ok {
			return fmt.Errorf("entidad %s huérfana (habitación %q)", e.ID, e.Habitacion)
		}
		x0, z0, w, d := box[0], box[1], box[2], box[3]
		if e.Posicion[0] < x0 || e.Posicion[0] > x0+w || e.Posicion[2] < z0 || e.Posicion[2] > z0+d {
			return fmt.Errorf("entidad %s fuera de %s: (%.1f, %.1f) ∉ bbox %v",
				e.ID, e.Habitacion, e.Posicion[0], e.Posicion[2], box)
		}
		r := rectFromBBox(box)
		celda := [2]int{int(math.Floor(e.Posicion[0] / reticula)), int(math.Floor(e.Posicion[2] / reticula))}
		if celdasProhibidas(r, huecos)[celda] {
			return fmt.Errorf("entidad %s en celda frente a una puerta de %s", e.ID, e.Habitacion)
		}
	}
	return nil
}

// rectFromBBox reconvierte una bbox en metros a celdas para validar.
func rectFromBBox(b [4]float64) rectArea {
	return rectArea{
		x: int(math.Round(b[0] / reticula)),
		z: int(math.Round(b[1] / reticula)),
		w: int(math.Round(b[2] / reticula)),
		d: int(math.Round(b[3] / reticula)),
	}
}
