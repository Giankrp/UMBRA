package generator

import (
	"fmt"
	"math"
	"slices"
)

// Geometría pactada de la retícula (docs/PROCEDURAL-GENERATION.md,
// docs/decisions/0003-asset-conventions.md).
const (
	reticula   = 4.0            // lado de celda en metros — dimensiones múltiplos de 4 m
	grosorMuro = 0.2            // losa del muro recto
	desplaz    = grosorMuro / 2 // 0,1 m: mitad de losa / apoyo hacia fuera del borde
	yawLateral = math.Pi / 2    // losa perpendicular a X (corre sobre Z)
)

// catalogoDanios son los efectos iniciales que puede declarar una sala en el
// plano. Son datos de presentación/simulación futura, no geometría.
var catalogoDanios = []string{"humedad", "grietas", "oxido", "escombros"}

// deterioroDeSala sortea el deterioro inicial de una sala a partir del
// deterioro/edad globales y la semilla. Es determinista: cada sala consume
// exactamente un flotante y, si procede, sus daños.
func deterioroDeSala(cfg Config, sec *Secuencia) (float64, []string) {
	base := math.Min(1, cfg.Deterioro+0.2*float64(cfg.Edad)/100)
	amplitud := 0.2 * math.Max(cfg.Deterioro, float64(cfg.Edad)/100)
	nivel := base + (sec.Flotante()*2-1)*amplitud
	nivel = math.Round(math.Min(1, math.Max(0, nivel))*10000) / 10000

	maxDanios := 0
	switch {
	case nivel >= 0.6:
		maxDanios = 2
	case nivel >= 0.25:
		maxDanios = 1
	}
	cantidad := 0
	if maxDanios > 0 {
		cantidad = sec.EnteroEntre(0, maxDanios)
	}
	danios := make([]string, 0, cantidad)
	for len(danios) < cantidad {
		danio := catalogoDanios[sec.EnteroEntre(0, len(catalogoDanios)-1)]
		if !slices.Contains(danios, danio) {
			danios = append(danios, danio)
		}
	}
	return nivel, danios
}

// GenerarPlano construye el plano a partir de una config YA normalizada (es
// responsabilidad del límite HTTP haber llamado a Normalizar; nunca se genera
// sobre datos sin validar).
//
// Pipeline honrado (docs/PROCEDURAL-GENERATION.md): 1 grafo + 2 posiciones +
// 3 dimensiones (grafo.go) + 4 conexiones (huecos) + 5 ensamblaje (derivar) +
// 6 colocación de entidades (entidades.go) + 7 deterioro inicial (tintes y
// datos por sala). El estado simulado vive en `world`/`simulation`.
func GenerarPlano(cfg Config) (Plano, error) {
	sec := NuevaSecuencia(cfg.Semilla)

	salas, huecos := generarGrafo(cfg, sec)
	cols := derivarColocaciones(salas, huecos, cfg.Deterioro, sec)
	ents := generarEntidades(salas, huecos, sec)
	cols = append(cols, colocarInstalaciones(salas, ents)...)

	habs := make([]Habitacion, 0, len(salas))
	for _, s := range salas {
		deterioro, danios := deterioroDeSala(cfg, sec)
		habs = append(habs, Habitacion{
			ID:   s.id,
			Tipo: s.tipo,
			BBox: [4]float64{
				float64(s.rect.x) * reticula, float64(s.rect.z) * reticula,
				float64(s.rect.w) * reticula, float64(s.rect.d) * reticula,
			},
			DeterioroInicial: deterioro,
			Danios:           danios,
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
