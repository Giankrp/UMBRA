package generator

import "math"

// Instalaciones de servicio del catálogo (Fase 6): luz y tubería. A
// diferencia de las entidades, no tienen estado simulado: son módulos
// estáticos que ambientan la sala. La colocación es determinista por sala
// (sin PRNG) y se apoya en la bbox ya derivada por el generador.
//
// Convenciones de pivote (ADR-0003):
//   - luz: pivote en la cara superior del difusor; suspensión hacia arriba.
//   - tuberia-recta: centro del tramo (eje X local); tuberia-codo: centro del
//     codo con salidas por -X e -Y locales.
//
// Reglas v0:
//   - Una luz por sala, centrada en la bbox y colgada a `alturaLuz` (los
//     platones quedan a ~3,95 m, bajo el techo de 4 m).
//   - Una L de tubería (codo en la esquina suroeste + tramo de 2 m por la
//     pared sur) en salas técnicas: máquinas, bombas, eléctrica, almacén y
//     genéricas. Nunca en pasillos (son de paso). A `alturaTuberia`, por
//     encima del vano de puerta (2,2 m) y con margen a la cara interior del
//     muro (0,2 m de espesor) para no cruzarlo.
const (
	alturaLuz     = 3.6
	alturaTuberia = 2.6
	// margen desde la línea de muro hasta el EJE de la tubería: media pared
	// (0,1 m) + radio del tubo (0,09 m) + holgura (0,05 m).
	margenTuberia = 0.24
	largoTramo    = 2.0
)

func tipoLlevaTuberia(tipo string) bool {
	switch tipo {
	case "sala-de-maquinas", "sala-de-bombas", "sala-electrica",
		"almacen", "habitacion-generica":
		return true
	default:
		return false
	}
}

// colocarInstalaciones devuelve las colocaciones de servicio para todas las
// salas (luz) y las salas técnicas (tubería). El orden es el del grafo.
func colocarInstalaciones(salas []salaColocada) []Colocacion {
	cols := make([]Colocacion, 0, len(salas)*2)
	for _, s := range salas {
		x0 := float64(s.rect.x) * reticula
		z0 := float64(s.rect.z) * reticula
		w := float64(s.rect.w) * reticula
		d := float64(s.rect.d) * reticula

		// Luz: centro de la sala, difusor bajo el techo.
		cols = append(cols, Colocacion{
			Modulo:     "luz",
			Habitacion: s.id,
			Posicion:   [3]float64{x0 + w/2, alturaLuz, z0 + d/2},
			Yaw:        0,
		})

		if !tipoLlevaTuberia(s.tipo) || w < margenTuberia+0.3+largoTramo+0.1 {
			continue
		}
		// Codo en la esquina suroeste, con las salidas hacia +X y +Z
		// (yaw = π invierte las salidas locales -X/-Y).
		cols = append(cols, Colocacion{
			Modulo:     "tuberia-codo",
			Habitacion: s.id,
			Posicion:   [3]float64{x0 + margenTuberia, alturaTuberia, z0 + margenTuberia},
			Yaw:        math.Pi,
		})
		// Tramo de 2 m por la pared sur, enganchado a la salida +X del codo
		// (brida del codo en x0+margen+0,3; brida del tramo a ±1 del centro).
		cols = append(cols, Colocacion{
			Modulo:     "tuberia-recta",
			Habitacion: s.id,
			Posicion:   [3]float64{x0 + margenTuberia + 0.3 + largoTramo/2, alturaTuberia, z0 + margenTuberia},
			Yaw:        0,
		})
	}
	return cols
}
