package generator

import "math"

// Instalaciones de servicio (Fase 6): luz y tubería. A diferencia de las
// entidades, no tienen estado simulado: son módulos estáticos que ambientan
// la sala. La colocación es determinista y contextual: la tubería se ubica
// donde hay una máquina que la justifique y en la esquina más cercana a ella.
//
// Convenciones de pivote (ADR-0003):
//   - luz: pivote en la cara superior del difusor; suspensión hacia arriba.
//   - tuberia-recta / tuberia-vertical: centro del tramo.
//   - tuberia-codo-vertical: pivote en la esquina de ejes; el ramal vertical
//     baja 0,3 m y el horizontal sale +X 0,3 m — ambas bridas se conectan.
//
// Reglas v0.3 (v6):
//   - Una luz por sala, centrada en la bbox y colgada a `alturaLuz` (los
//     platones quedan a ~3,95 m, bajo el techo de 4 m).
//   - Tubería SOLO en salas con bomba o generador (no en almacenes, salas
//     eléctricas, genéricas ni pasillos): no se inventan instalaciones donde
//     no hay equipo que las necesite.
//   - En esas salas, la esquina se elige por cercanía a la MÁQUINA (no siempre
//     la suroeste): cada sala queda distinta según dónde esté su equipo. El
//     tramo corre por la pared más larga adyacente a esa esquina.
//   - Sin ramales muertos: bajante (2,6 m) → codo vertical→horizontal → tramo
//     de 2 m. Las tres piezas se conectan por bridas; el codo horizontal
//     antiguo no se usa.
//   - El eje horizontal queda a 2,9 m (el codo baja 0,3 m al bajante): por
//     encima del vano de puerta (2,2 m) y con margen 0,17 m a la pared para
//     que la abrazadera muerda la cara interior del muro.
const (
	alturaLuz       = 3.6
	alturaTuberia   = 2.9
	alturaBajante   = 1.3 // centro del módulo vertical (0 → 2,6 m)
	margenTuberia   = 0.17
	largoTramo      = 2.0
	largoBajante    = 2.6
	largoNecesario  = margenTuberia + 0.3 + largoTramo + 0.2
	salienteBajante = 0.3 // del codo al eje horizontal
)

// maquinaPorSala devuelve la primera máquina relevante (bomba o generador) de
// cada sala, en el orden estable de las entidades. Solo esas salas llevan
// instalación de tubería.
func maquinaPorSala(ents []Entidad) map[string]Entidad {
	porSala := make(map[string]Entidad, len(ents))
	for _, e := range ents {
		if e.Tipo != TipoBombaMaquina && e.Tipo != TipoGeneradorMaquina {
			continue
		}
		if _, ok := porSala[e.Habitacion]; ok {
			continue
		}
		porSala[e.Habitacion] = e
	}
	return porSala
}

// Vocabulario del generador para tipos de máquina (el de simulación es otro
// contrato; aquí manda el perfil de colocación).
const (
	TipoBombaMaquina     = "bomba"
	TipoGeneradorMaquina = "generador"
)

// esquinaMasCercana elige una de las cuatro esquinas interiores según la
// distancia a la máquina. Desempate estable por orden fijo (SO, SE, NO, NE).
func esquinaMasCercana(x0, z0, w, d, mx, mz float64) (float64, float64) {
	esquinas := [][2]float64{
		{x0 + margenTuberia, z0 + margenTuberia},         // SO
		{x0 + w - margenTuberia, z0 + margenTuberia},     // SE
		{x0 + margenTuberia, z0 + d - margenTuberia},     // NO
		{x0 + w - margenTuberia, z0 + d - margenTuberia}, // NE
	}
	mejor, mejorDist := 0, math.Inf(1)
	for i, e := range esquinas {
		dx, dz := mx-e[0], mz-e[1]
		if dist := dx*dx + dz*dz; dist < mejorDist {
			mejor, mejorDist = i, dist
		}
	}
	return esquinas[mejor][0], esquinas[mejor][1]
}

// colocarInstalaciones devuelve las colocaciones de servicio: una luz por
// sala y la L de tubería con bajante en salas con bomba/generador. Orden de
// grafo; sin PRNG (determinista por geometría y máquina).
func colocarInstalaciones(salas []salaColocada, ents []Entidad) []Colocacion {
	maquinas := maquinaPorSala(ents)
	cols := make([]Colocacion, 0, len(salas)*4)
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

		maquina, ok := maquinas[s.id]
		if !ok {
			continue // sin equipo que justifique tubería
		}
		cx, cz := esquinaMasCercana(x0, z0, w, d, maquina.Posicion[0], maquina.Posicion[2])
		// Esquina SO/SE/NO/NE → signo de avance por la pared más larga.
		oeste := cx < x0+w/2
		sur := cz < z0+d/2
		var dx, dz, yaw float64
		if w >= d { // pared horizontal (X), la más larga
			if w < largoNecesario {
				continue
			}
			if oeste {
				dx, yaw = 1, 0
			} else {
				dx, yaw = -1, math.Pi
			}
		} else { // pared vertical (Z)
			if d < largoNecesario {
				continue
			}
			if sur {
				dz, yaw = 1, -math.Pi/2
			} else {
				dz, yaw = -1, math.Pi/2
			}
		}

		// Bajante desde el suelo hasta 2,6 m, bajo la esquina del codo.
		cols = append(cols, Colocacion{
			Modulo:     "tuberia-vertical",
			Habitacion: s.id,
			Posicion:   [3]float64{cx, alturaBajante, cz},
			Yaw:        0,
		})
		// Codo vertical→horizontal en la esquina (pivote = esquina de ejes).
		cols = append(cols, Colocacion{
			Modulo:     "tuberia-codo-vertical",
			Habitacion: s.id,
			Posicion:   [3]float64{cx, alturaTuberia, cz},
			Yaw:        yaw,
		})
		// Tramo de 2 m por la pared, enganchado a la brida del codo.
		cols = append(cols, Colocacion{
			Modulo:     "tuberia-recta",
			Habitacion: s.id,
			Posicion:   [3]float64{cx + dx*(salienteBajante+largoTramo/2), alturaTuberia, cz + dz*(salienteBajante+largoTramo/2)},
			Yaw:        yaw,
		})
	}
	return cols
}
