package generator

// Entidades del plano (pipeline paso 6 de docs/PROCEDURAL-GENERATION.md, en
// su versión de COLOCACIÓN: quién vive en cada sala y dónde, aún sin estado
// simulado — eso es la Fase 4).

// Perfil por tipo de sala: para cada tipo de entidad, un rango de celdas de
// recuento [min, max] sorteado por sala con el PRNG. No es un reparto
// uniforme — una sala-de-bombas pide 1–2 bombas y un almacén 1–3 depósitos;
// dos semillas distintas dan conteos distintos por sala, la misma semilla da
// SIEMPRE los mismos (determinismo: docs/SIMULATION.md).
type perfilEntidad struct {
	tipo string
	min  int
	max  int
}

var perfilesPorTipo = map[string][]perfilEntidad{
	"sala-de-maquinas":    {{tipo: "generador", min: 1, max: 2}, {tipo: "deposito", min: 0, max: 1}},
	"almacen":             {{tipo: "deposito", min: 1, max: 3}},
	"sala-electrica":      {{tipo: "cuadro-electrico", min: 1, max: 2}},
	"sala-de-bombas":      {{tipo: "bomba", min: 1, max: 2}, {tipo: "deposito", min: 0, max: 1}},
	"pasillo":             {},
	"habitacion-generica": {{tipo: "deposito", min: 0, max: 1}},
}

// celdasProhibidas: las celdas inmediatamente adyacentes a cada hueco por el
// lado de ESTA sala — una máquina delante de una puerta bloquearía el paso
// (invariante: docs/PROCEDURAL-GENERATION.md, "objetos dentro de sus límites").
// Índices de celda GLOBAL (columna, fila), no locales a la sala.
func celdasProhibidas(r rectArea, huecos []hueco) map[[2]int]bool {
	prohibidas := map[[2]int]bool{}
	for _, h := range huecos {
		switch {
		case h.eje == "x" && h.fijo == r.x: // pared oeste de la sala
			prohibidas[[2]int{r.x, h.puerta}] = true
		case h.eje == "x" && h.fijo == r.x+r.w: // pared este
			prohibidas[[2]int{r.x + r.w - 1, h.puerta}] = true
		case h.eje == "z" && h.fijo == r.z: // pared sur
			prohibidas[[2]int{h.puerta, r.z}] = true
		case h.eje == "z" && h.fijo == r.z+r.d: // pared norte
			prohibidas[[2]int{h.puerta, r.z + r.d - 1}] = true
		}
	}
	return prohibidas
}

// perfilExigeMaquina: true si el perfil de la sala pide AL MENOS una máquina
// (min ≥ 1). Esas salas reciben un suelo de tamaño y un tope de puertas para
// que la exclusión E4 (nada frente a huecos) no pueda dejarlas sin celdas.
func perfilExigeMaquina(tipo string) bool {
	for _, p := range perfilesPorTipo[tipo] {
		if p.min >= 1 {
			return true
		}
	}
	return false
}

// generarEntidades coloca las entidades de todas las salas, excluyendo las
// celdas frente a puertas. Orden canónico de consumo del PRNG (determinismo):
// salas en el orden del grafo → perfil en el orden declarado → recuento → por
// entidad: celda y giro. Si una sala no tiene celdas libres (todo frente a
// puertas), se colocan menos máquinas que el recuento sorteado — determinista
// y sin error: es una consecuencia geométrica legítima de salas diminutas.
func generarEntidades(salas []salaColocada, huecos []hueco, sec *Secuencia) []Entidad {
	ents := make([]Entidad, 0, len(salas))
	n := 0
	for _, s := range salas {
		perfis, ok := perfilesPorTipo[s.tipo]
		if !ok {
			continue
		}
		// Celdas libres de la sala como lista ordenada; cada entidad consume
		// una sin repetición (sin dos máquinas en el mismo centro de celda).
		prohibidas := celdasProhibidas(s.rect, huecos)
		type celda struct{ cx, cz int } // índices GLOBALES de columna/fila
		celdas := make([]celda, 0, s.rect.w*s.rect.d)
		for cz := 0; cz < s.rect.d; cz++ {
			for cx := 0; cx < s.rect.w; cx++ {
				gx, gz := s.rect.x+cx, s.rect.z+cz
				if prohibidas[[2]int{gx, gz}] {
					continue
				}
				celdas = append(celdas, celda{gx, gz})
			}
		}
		for _, p := range perfis {
			recuento := sec.EnteroEntre(p.min, p.max)
			for k := 0; k < recuento && len(celdas) > 0; k++ {
				i := sec.EnteroEntre(0, len(celdas)-1)
				c := celdas[i]
				celdas[i] = celdas[len(celdas)-1] // retirar sin reordenar el resto
				celdas = celdas[:len(celdas)-1]
				n++
				ents = append(ents, Entidad{
					ID:         "e" + itoa(n),
					Tipo:       p.tipo,
					Habitacion: s.id,
					Posicion:   [3]float64{(float64(c.cx) + 0.5) * reticula, 0, (float64(c.cz) + 0.5) * reticula},
					Yaw:        float64(sec.EnteroEntre(0, 3)) * yawLateral,
				})
			}
		}
	}
	return ents
}
