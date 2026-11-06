package generator

import "math"

// Geometría pactada de la retícula (docs/PROCEDURAL-GENERATION.md,
// docs/decisions/0003-asset-conventions.md).
const (
	reticula   = 4.0         // lado de celda en metros — dimensiones en múltiplos de 4 m
	grosorMuro = 0.2         // losa del muro recto
	desplaz    = 0.1         // grosorMuro/2: el muro se apoya hacia FUERA del borde
	yawLateral = math.Pi / 2 // muros de los bordes x0/x1 giran 90°
)

// GenerarPlano construye el plano a partir de una config YA normalizada (es
// responsabilidad del límite HTTP haber llamado a Normalizar; nunca se genera
// sobre datos sin validar).
//
// PROVISIONAL (Fase 3 en curso): genera UNA sola habitación cuyo tamaño sí
// honra tamanioHabitaciones, completamente cerrada por la convención de
// retícula. numHabitaciones > 1, el grafo, las posiciones multi-habitación y
// las conexiones (que son las que introducen wall-door) llegan en los
// micro-pasos siguientes. El devolutión error existe porque la validación de
// invariantes del plano puede fallar y debe poder decirlo (docs/
// PROCEDURAL-GENERATION.md: "nunca escena rota en silencio").
func GenerarPlano(cfg Config) (Plano, error) {
	sec := NuevaSecuencia(cfg.Semilla)

	hab := nuevaHabitacion("h1", cfg.TamanioHabitaciones, sec)
	cols := derivarColocaciones(hab, cfg.Deterioro, sec)

	return Plano{
		VersionGenerador: Version,
		Config:           cfg,
		Habitaciones:     []Habitacion{hab},
		Colocaciones:     cols,
		Entidades:        []Entidad{},
	}, nil
}

// rangoCeldas traduce el tamaño nominal a un rango de celdas de 4 m por lado.
// Orden de consumo del PRNG: SIEMPRE (ancho, largo) — cambiarlo cambiaría
// planos históricos (contrato de Version).
func rangoCeldas(tamanio string) (int, int) {
	switch tamanio {
	case tamanioPequeno:
		return 1, 1
	case tamanioGrande:
		return 2, 3
	default: // tamanioMedio (garantizado por Normalizar)
		return 1, 2
	}
}

// nuevaHabitacion coloca la primera habitación en el origen de la retícula
// (los desplazamientos multi-habitación llegan con el grafo). BBox =
// [x0, z0, w, d] en metros; interior enrasado a las líneas de retícula.
func nuevaHabitacion(id, tamanio string, sec *Secuencia) Habitacion {
	minC, maxC := rangoCeldas(tamanio)
	celdasW := sec.EnteroEntre(minC, maxC)
	celdasD := sec.EnteroEntre(minC, maxC)
	return Habitacion{
		ID:   id,
		Tipo: "habitacion-genérica", // tipos funcionales con el grafo (paso 5)
		BBox: [4]float64{0, 0, float64(celdasW) * reticula, float64(celdasD) * reticula},
	}
}

// derivarColocaciones genera TODAS las piezas a partir del rectángulo: nada
// de aquí está hardcodeado por pieza — si cambian las habitaciones cambian
// las colocaciones, que es la garantía de que ningún muro queda "volando".
//
// Orden canónico (determinismo del PRNG al asignar tintes):
//  1. suelos, por celdas (z creciente, luego x creciente)
//  2. muros de los bordes x0 y x1 (lateral: yaw 90°, a lo largo de z)
//  3. muros de los bordes z0 y z1 (frontal: yaw 0, a lo largo de x)
//  4. postes de esquina en los cuatro vértices: SO, SE, NO, NE
//
// El suelo 4×4 de catálogo tesela la huella por celdas: una habitación
// 8 × 4 lleva DOS suelos, no un módulo nuevo.
func derivarColocaciones(hab Habitacion, deterioro float64, sec *Secuencia) []Colocacion {
	x0, z0 := hab.BBox[0], hab.BBox[1]
	x1, z1 := x0+hab.BBox[2], z0+hab.BBox[3]
	cW, cD := int(hab.BBox[2]/reticula), int(hab.BBox[3]/reticula)

	cols := make([]Colocacion, 0, cW*cD+2*(cW+cD)+4)
	nueva := func(modulo string, x, z, yaw float64) {
		cols = append(cols, Colocacion{
			Modulo:     modulo,
			Habitacion: hab.ID,
			Posicion:   [3]float64{x, 0, z},
			Yaw:        yaw,
			Material:   "concrete-rough", // variantes de set llegan con sus texturas
			Tinte:      tinteDeteriorado(sec, deterioro),
		})
	}

	// 1 · suelos: centro exacto de cada celda (el interior enrasa a la línea).
	for cz := range cD {
		for cx := range cW {
			nueva("floor", x0+(float64(cx)+0.5)*reticula, z0+(float64(cz)+0.5)*reticula, 0)
		}
	}

	// 2 · muros laterales: apoyados hacia fuera (x0 − desplaz / x1 + desplaz),
	// longitud 4 m por segmento, recorriendo z.
	for cz := range cD {
		zc := z0 + (float64(cz)+0.5)*reticula
		nueva("wall-straight", x0-desplaz, zc, yawLateral)
		nueva("wall-straight", x1+desplaz, zc, yawLateral)
	}

	// 3 · muros frontales a lo largo de x (z0 − / z1 +).
	for cx := range cW {
		xc := x0 + (float64(cx)+0.5)*reticula
		nueva("wall-straight", xc, z0-desplaz, 0)
		nueva("wall-straight", xc, z1+desplaz, 0)
	}

	// 4 · postes en los vértices exteriores: el cuadrado de 0,2 × 0,2 que
	// ningún muro cubre, centrado en (vértice ± desplaz en ambos ejes).
	for _, v := range [][2]float64{
		{x0 - desplaz, z0 - desplaz}, // SO
		{x1 + desplaz, z0 - desplaz}, // SE
		{x0 - desplaz, z1 + desplaz}, // NO
		{x1 + desplaz, z1 + desplaz}, // NE
	} {
		nueva("corner-outer", v[0], v[1], 0)
	}

	return cols
}

// tinteDeteriorado sortea un multiplicador RGB propio para la pieza:
// 1 ± (deterioro × amplitud) por canal. Con deterioro 0 da exactamente
// [1,1,1] (cero variación — instalación recién hecha); consume SIEMPRE tres
// dibujos del PRNG por pieza, en orden fijo, para que la secuencia sea
// reproducible pase lo que pase con los valores.
func tinteDeteriorado(sec *Secuencia, deterioro float64) []float64 {
	amplitud := deterioro * 0.15
	tinte := make([]float64, 3)
	for i := range tinte {
		desi := sec.Flotante()*2 - 1 // [-1, 1)
		tinte[i] = math.Round((1+desi*amplitud)*10000) / 10000
	}
	return tinte
}
