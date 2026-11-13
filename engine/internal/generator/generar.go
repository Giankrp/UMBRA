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
	desplaz    = grosorMuro / 2 // 0,1 m: mitad de losa / apoyo hacia fuera del borde
	yawLateral = math.Pi / 2    // losa perpendicular a X (corre sobre Z)
)

// GenerarPlano construye el plano a partir de una config YA normalizada (es
// responsabilidad del límite HTTP haber llamado a Normalizar; nunca se genera
// sobre datos sin validar).
//
// Pipeline honrado hasta ahora (docs/PROCEDURAL-GENERATION.md): 1 grafo + 2
// posiciones + 3 dimensiones (grafo.go) + 4 conexiones (huecos) + 5 ensamblaje
// (derivar) + 6 colocación de entidades (entidades.go) + 7 deterioro inicial
// (tintes). Pendiente: estado simulado de entidades (Fase 4).
func GenerarPlano(cfg Config) (Plano, error) {
	sec := NuevaSecuencia(cfg.Semilla)

	salas, huecos := generarGrafo(cfg, sec)
	cols := derivarColocaciones(salas, huecos, cfg.Deterioro, sec)
	cols = append(cols, colocarInstalaciones(salas)...)
	ents := generarEntidades(salas, huecos, sec)

	habs := make([]Habitacion, 0, len(salas))
	for _, s := range salas {
		habs = append(habs, Habitacion{
			ID:   s.id,
			Tipo: s.tipo,
			BBox: [4]float64{
				float64(s.rect.x) * reticula, float64(s.rect.z) * reticula,
				float64(s.rect.w) * reticula, float64(s.rect.d) * reticula,
			},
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

// claveMuro identifica geométricamente la celda de muro (eje de su normal,
// línea de retícula y celda a lo largo): dos salas que reclaman la misma clave
// comparten UN único muro.
func claveMuro(eje string, linea, celda int) string {
	return fmt.Sprintf("%s|%d|%d", eje, linea, celda)
}

// derivarColocaciones genera TODAS las piezas a partir de los rectángulos:
// aquí es donde "ninguna pared puede volar" deja de ser una esperanza y es
// aritmética — cada módulo se coloca desde la geometría del rectángulo, no a
// mano.
//
// Convención de muros (docs/PROCEDURAL-GENERATION.md):
//   - frontera con vacío (muro exterior): losa de 0,2 m apoyada HACIA FUERA,
//     interior enrasado a la línea de retícula;
//   - frontera COMPARTIDA: UN solo muro CENTRADO en la línea (±0,1 m de
//     erosión por sala) — un tabique físico, una cara visible por sala;
//   - conexión (hueco): UNA sola `wall-door` en la celda compartida;
//   - suelo: un módulo `floor` por celda ocupada;
//   - postes `corner-outer`: solo donde el cuadrado exterior de 0,2 × 0,2 no
//     cae dentro de otra sala ni intersecta ninguna losa ya colocada (en
//     encuentros en T el propio cruce de losas hace de nudo).
//
// Orden canónico de emisión (los dados del tinte se consumen EN ESTE ORDEN):
// por sala: suelos (fila z, columna x) → sus muros demandados (oeste/este por
// fila, sur/norte por columna; primera demanda de cada clave gana) → postes
// (SO, SE, NO, NE).
func derivarColocaciones(salas []salaColocada, huecos []hueco, deterioro float64, sec *Secuencia) []Colocacion {
	cols := make([]Colocacion, 0, len(salas)*12)
	losas := make([][4]float64, 0, len(salas)*8) // AABB (x0,z0,x1,z1) de piezas colocadas

	type demanda struct {
		eje   string
		linea int
		celda int
		signo int // +1: exterior en sentido positivo de la línea; −1 en negativo
		sala  string
	}
	dem := make([]demanda, 0, len(salas)*8)
	veces := map[string]int{}
	for _, s := range salas {
		for k := 0; k < s.rect.d; k++ {
			o := demanda{"x", s.rect.x, s.rect.z + k, -1, s.id}
			e := demanda{"x", s.rect.x + s.rect.w, s.rect.z + k, +1, s.id}
			dem = append(dem, o, e)
			veces[claveMuro(o.eje, o.linea, o.celda)]++
			veces[claveMuro(e.eje, e.linea, e.celda)]++
		}
		for k := 0; k < s.rect.w; k++ {
			n := demanda{"z", s.rect.z, s.rect.x + k, -1, s.id}
			u := demanda{"z", s.rect.z + s.rect.d, s.rect.x + k, +1, s.id}
			dem = append(dem, n, u)
			veces[claveMuro(n.eje, n.linea, n.celda)]++
			veces[claveMuro(u.eje, u.linea, u.celda)]++
		}
	}

	esPuerta := func(eje string, linea, celda int) bool {
		for _, h := range huecos {
			if h.eje == eje && h.fijo == linea && h.puerta == celda {
				return true
			}
		}
		return false
	}
	nueva := func(modulo, hab string, x, z, yaw float64, losa [4]float64) {
		cols = append(cols, Colocacion{
			Modulo:     modulo,
			Habitacion: hab,
			Posicion:   [3]float64{x, 0, z},
			Yaw:        yaw,
			Material:   "concrete-rough", // variantes de set llegan con sus texturas
			Tinte:      tinteDeteriorado(sec, deterioro),
		})
		losas = append(losas, losa)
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
	chocaConLosa := func(px, pz float64) bool {
		px0, px1, pz0, pz1 := px-desplaz, px+desplaz, pz-desplaz, pz+desplaz
		for _, l := range losas {
			if max(px0, l[0]) < min(px1, l[2])-1e-9 && max(pz0, l[1]) < min(pz1, l[3])-1e-9 {
				return true
			}
		}
		return false
	}

	puesta := make(map[string]bool, len(dem))
	for _, s := range salas {
		x0, z0 := float64(s.rect.x)*reticula, float64(s.rect.z)*reticula
		x1, z1 := x0+float64(s.rect.w)*reticula, z0+float64(s.rect.d)*reticula

		// suelos por celda
		for cz := 0; cz < s.rect.d; cz++ {
			for cx := 0; cx < s.rect.w; cx++ {
				fx, fz := x0+(float64(cx)+0.5)*reticula, z0+(float64(cz)+0.5)*reticula
				nueva("floor", s.id, fx, fz, 0, [4]float64{fx - 2, fz - 2, fx + 2, fz + 2})
			}
		}

		// muros de esta sala: primera demanda de cada clave gana; si la clave
		// es compartida, la losa se CENTRA en la línea (tabique único).
		for _, d := range dem {
			if d.sala != s.id {
				continue
			}
			clave := claveMuro(d.eje, d.linea, d.celda)
			if puesta[clave] {
				continue
			}
			puesta[clave] = true
			modulo := "wall-straight"
			if esPuerta(d.eje, d.linea, d.celda) {
				modulo = "wall-door"
			}
			centro := float64(d.linea) * reticula
			if veces[clave] < 2 {
				centro += float64(d.signo) * desplaz // exterior: apoyado hacia fuera
			}
			if d.eje == "x" {
				zc := (float64(d.celda) + 0.5) * reticula
				nueva(modulo, d.sala, centro, zc, yawLateral,
					[4]float64{centro - desplaz, zc - reticula/2, centro + desplaz, zc + reticula/2})
			} else {
				xc := (float64(d.celda) + 0.5) * reticula
				nueva(modulo, d.sala, xc, centro, 0,
					[4]float64{xc - reticula/2, centro - desplaz, xc + reticula/2, centro + desplaz})
			}
		}

		// postes SO, SE, NO, NE — solo si el cuadrado exterior queda libre
		for _, v := range [][2]float64{
			{x0 - desplaz, z0 - desplaz},
			{x1 + desplaz, z0 - desplaz},
			{x0 - desplaz, z1 + desplaz},
			{x1 + desplaz, z1 + desplaz},
		} {
			if dentroDeAlguna(v[0], v[1]) || chocaConLosa(v[0], v[1]) {
				continue
			}
			nueva("corner-outer", s.id, v[0], v[1], 0,
				[4]float64{v[0] - desplaz, v[1] - desplaz, v[0] + desplaz, v[1] + desplaz})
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
// sale una escena rota en silencio.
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
