package generator

import (
	"fmt"
	"math"
)

// Geometría pactada de la retícula (docs/PROCEDURAL-GENERATION.md,
// docs/decisions/0003-asset-conventions.md).
const (
	reticula   = 4.0            // lado de celda en metros — dimensiones múltiplos de 4 m
	grosorMuro = 0.2            // losa del muro recto
	desplaz    = grosorMuro / 2 // 0,1 m: el muro se apoya hacia FUERA del borde
	yawLateral = math.Pi / 2    // muros perpendicular a X (corren sobre Z)
)

// GenerarPlano construye el plano a partir de una config YA normalizada (es
// responsabilidad del límite HTTP haber llamado a Normalizar; nunca se genera
// sobre datos sin validar).
//
// Pipeline honrado hasta ahora (docs/PROCEDURAL-GENERATION.md): 1 grafo + 2
// posiciones + 3 dimensiones (grafo.go) + 4 conexiones (huecos) + 5 ensamblaje
// (derivar) + 7 deterioro inicial (tintes). Pendientes: 6 objetos/entidades
// (siempre []) y tipos funcionales por simulación (Fase 4).
func GenerarPlano(cfg Config) (Plano, error) {
	sec := NuevaSecuencia(cfg.Semilla)

	salas, huecos := generarGrafo(cfg, sec)
	cols := derivarColocaciones(salas, huecos, cfg.Deterioro, sec)
	ents := generarEntidades(salas, sec)

	habs := make([]Habitacion, 0, len(salas))
	for _, s := range salas {
		habs = append(habs, Habitacion{
			ID:   s.id,
			Tipo: s.tipo,
			BBox: [4]float64{float64(s.rect.x) * reticula, float64(s.rect.z) * reticula,
				float64(s.rect.w) * reticula, float64(s.rect.d) * reticula},
		})
	}

	plano := Plano{
		VersionGenerador: Version,
		Config:           cfg,
		Habitaciones:     habs,
		Colocaciones:     cols,
		Entidades:        ents,
	}
	if err := validar(plano, huecos); err != nil {
		return Plano{}, err // nunca escena rota en silencio: el límite responde 500
	}
	return plano, nil
}

// derivarColocaciones genera TODAS las piezas a partir de los rectángulos:
// aquí es donde "ninguna pared puede volar" deja de ser una esperanza y es
// aritmética — cada módulo se coloca desde la geometría del rectángulo, no a
// mano.
//
// Convenciones aplicadas (docs/PROCEDURAL-GENERATION.md):
//   - interior enrasado a la retícula; cada muro apoyado 0,1 m hacia FUERA;
//   - tabique interior = LOS muros a espalda (0,2 + 0,2): así ambas salas
//     conservan su interior enrasado; el hueco de conexión duplica el módulo
//     de puerta en las dos hojas, en la misma celda;
//   - poste de esquina SOLO en vértices donde el cuadrado exterior no cae
//     dentro de otra sala (los vértices cóncavos del polígono no llevan);
//   - suelo: un módulo floor por celda ocupada.
//
// Orden canónico por sala (determinismo de los dibujos del tinte): suelos
// (fila z, columna x) → muros oeste / este / sur / norte → postes SO SE NO NE.
func derivarColocaciones(salas []salaColocada, huecos []hueco, deterioro float64, sec *Secuencia) []Colocacion {
	cols := make([]Colocacion, 0, len(salas)*12)

	esPuerta := func(eje string, fijo, celda int) bool {
		for _, h := range huecos {
			if h.eje == eje && h.fijo == fijo && h.puerta == celda {
				return true
			}
		}
		return false
	}
	dentroDeAlguna := func(px, pz float64) bool {
		for _, s := range salas {
			x0, z0 := float64(s.rect.x)*reticula, float64(s.rect.z)*reticula
			x1, z1 := x0+float64(s.rect.w)*reticula, z0+float64(s.rect.d)*reticula
			if px > x0+1e-9 && px < x1-1e-9 && pz > z0+1e-9 && pz < z1-1e-9 {
				return true
			}
		}
		return false
	}
	nueva := func(modulo, hab string, x, z, yaw float64) {
		cols = append(cols, Colocacion{
			Modulo:     modulo,
			Habitacion: hab,
			Posicion:   [3]float64{x, 0, z},
			Yaw:        yaw,
			Material:   "concrete-rough", // variantes de set llegan con sus texturas
			Tinte:      tinteDeteriorado(sec, deterioro),
		})
	}

	for _, s := range salas {
		x0, z0 := float64(s.rect.x)*reticula, float64(s.rect.z)*reticula
		x1, z1 := x0+float64(s.rect.w)*reticula, z0+float64(s.rect.d)*reticula

		for cz := range s.rect.d {
			for cx := range s.rect.w {
				nueva("floor", s.id, x0+(float64(cx)+0.5)*reticula, z0+(float64(cz)+0.5)*reticula, 0)
			}
		}

		for k := range s.rect.d {
			zc := z0 + (float64(k)+0.5)*reticula
			m := "wall-straight"
			if esPuerta("x", s.rect.x, s.rect.z+k) {
				m = "wall-door"
			}
			nueva(m, s.id, x0-desplaz, zc, yawLateral)
		}
		for k := range s.rect.d {
			zc := z0 + (float64(k)+0.5)*reticula
			m := "wall-straight"
			if esPuerta("x", s.rect.x+s.rect.w, s.rect.z+k) {
				m = "wall-door"
			}
			nueva(m, s.id, x1+desplaz, zc, yawLateral)
		}
		for k := range s.rect.w {
			xc := x0 + (float64(k)+0.5)*reticula
			m := "wall-straight"
			if esPuerta("z", s.rect.z, s.rect.x+k) {
				m = "wall-door"
			}
			nueva(m, s.id, xc, z0-desplaz, 0)
		}
		for k := range s.rect.w {
			xc := x0 + (float64(k)+0.5)*reticula
			m := "wall-straight"
			if esPuerta("z", s.rect.z+s.rect.d, s.rect.x+k) {
				m = "wall-door"
			}
			nueva(m, s.id, xc, z1+desplaz, 0)
		}

		for _, v := range [][2]float64{
			{x0 - desplaz, z0 - desplaz}, // SO
			{x1 + desplaz, z0 - desplaz}, // SE
			{x0 - desplaz, z1 + desplaz}, // NO
			{x1 + desplaz, z1 + desplaz}, // NE
		} {
			if dentroDeAlguna(v[0], v[1]) {
				continue // vértice cóncavo: lo cubre el tabique del vecino
			}
			nueva("corner-outer", s.id, v[0], v[1], 0)
		}
	}
	return cols
}

// tinteDeteriorado sortea un multiplicador RGB propio para la pieza:
// 1 ± (deterioro × amplitud) por canal. Con deterioro 0 da exactamente
// [1,1,1]; consume SIEMPRE tres dibujos del PRNG por pieza.
func tinteDeteriorado(sec *Secuencia, deterioro float64) []float64 {
	amplitud := deterioro * 0.15
	tinte := make([]float64, 3)
	for i := range tinte {
		desi := sec.Flotante()*2 - 1 // [-1, 1)
		tinte[i] = math.Round((1+desi*amplitud)*10000) / 10000
	}
	return tinte
}

// validar es la red de seguridad que promete PROCEDURAL-GENERATION.md: si el
// plano violara un invariante, lo DECIMOS (error → 500 en el límite), jamás
// sale una escena rota en silencio. Comprobaciones mínimas pero de peso:
//  1. sin solapes entre habitaciones,
//  2. una colocación por posición exacta (cero módulos dobles),
//  3. puertas: dos módulos wall-door por conexión (las dos hojas del tabique),
//  4. toda colocación referencia una habitación existente.
func validar(p Plano, huecos []hueco) error {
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
	for _, h := range p.Habitaciones {
		ids[h.ID] = true
	}
	posiciones := make(map[string]bool, len(p.Colocaciones))
	puertas := 0
	for _, c := range p.Colocaciones {
		if !ids[c.Habitacion] {
			return fmt.Errorf("colocación huérfana %s (habitación %q)", c.Modulo, c.Habitacion)
		}
		key := fmt.Sprintf("%.2f|%.2f|%.4f", c.Posicion[0], c.Posicion[2], c.Yaw)
		if posiciones[key] {
			return fmt.Errorf("doble módulo en la posición %s", key)
		}
		posiciones[key] = true
		if c.Modulo == "wall-door" {
			puertas++
		}
	}
	if puertas != 2*len(huecos) {
		return fmt.Errorf("%d módulos de puerta, se esperaban %d (2 por conexión)", puertas, 2*len(huecos))
	}
	// Entidades: ID único, habitación existente y posición DENTRO de su
	// rectángulo (una máquina en el muro sería el mismo bug de "paredes
	// volando" pero en pequeño).
	seenID := make(map[string]bool, len(p.Entidades))
	boxPorSala := make(map[string][4]float64, len(p.Habitaciones))
	for _, h := range p.Habitaciones {
		boxPorSala[h.ID] = h.BBox
	}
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
