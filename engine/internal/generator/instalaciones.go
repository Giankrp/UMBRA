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
// Reglas v0.2:
//   - Una luz por sala, centrada en la bbox y colgada a `alturaLuz` (los
//     platones quedan a ~3,95 m, bajo el techo de 4 m).
//   - En salas técnicas (máquinas, bombas, eléctrica, almacén y genéricas;
//     nunca pasillos): una L de tubería a `alturaTuberia` sobre la pared MÁS
//     LARGA, con codo en la esquina suroeste y tramo de 2 m, más un BAJANTE
//     vertical de 2,6 m que sube del suelo a la L — así la instalación no
//     flota. El margen a la línea de muro es 0,17 m: la abrazadera del módulo
//     llega a la cara interior del muro (0,1 m) y queda sujeta.
const (
	alturaLuz     = 3.6
	alturaTuberia = 2.6
	// margen desde la línea de muro hasta el EJE de la tubería: media pared
	// (0,1 m) + radio del tubo (0,06 m) + 0,01 m de holgura; la orejeta de la
	// abrazadera (0,11 m) muerde la cara interior del muro.
	margenTuberia = 0.17
	largoTramo    = 2.0
	largoBajante  = 2.6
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

		if !tipoLlevaTuberia(s.tipo) {
			continue
		}
		largoNecesario := margenTuberia + 0.3 + largoTramo + 0.1
		porX := w >= d // la L va por la pared más larga
		if (porX && w < largoNecesario) || (!porX && d < largoNecesario) {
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
		// Bajante vertical en la salida NO usada del codo: del suelo a la L.
		if porX {
			cols = append(cols, Colocacion{
				Modulo:     "tuberia-vertical",
				Habitacion: s.id,
				Posicion:   [3]float64{x0 + margenTuberia, largoBajante / 2, z0 + margenTuberia + 0.3},
				Yaw:        0,
			})
		} else {
			cols = append(cols, Colocacion{
				Modulo:     "tuberia-vertical",
				Habitacion: s.id,
				Posicion:   [3]float64{x0 + margenTuberia + 0.3, largoBajante / 2, z0 + margenTuberia},
				Yaw:        0,
			})
		}
		// Tramo de 2 m enganchado a la salida +X (pared sur) o +Z (pared oeste):
		// su brida de arranque coincide con la brida del codo (±1 del centro).
		if porX {
			cols = append(cols, Colocacion{
				Modulo:     "tuberia-recta",
				Habitacion: s.id,
				Posicion:   [3]float64{x0 + margenTuberia + 0.3 + largoTramo/2, alturaTuberia, z0 + margenTuberia},
				Yaw:        0,
			})
		} else {
			cols = append(cols, Colocacion{
				Modulo:     "tuberia-recta",
				Habitacion: s.id,
				Posicion:   [3]float64{x0 + margenTuberia, alturaTuberia, z0 + margenTuberia + 0.3 + largoTramo/2},
				Yaw:        -math.Pi / 2, // +X local → +Z del mundo
			})
		}
	}
	return cols
}
