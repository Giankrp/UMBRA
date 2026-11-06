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

// generarEntidades coloca las entidades de todas las salas. Orden canónico de
// consumo del PRNG (determinismo): salas en el orden del grafo → perfil en el
// orden declarado → recuento → por entidad: celda y giro.
func generarEntidades(salas []salaColocada, sec *Secuencia) []Entidad {
	ents := make([]Entidad, 0, len(salas))
	n := 0
	for _, s := range salas {
		perfis, ok := perfilesPorTipo[s.tipo]
		if !ok {
			continue
		}
		// Celdas libres de la sala como lista ordenada; cada entidad consume
		// una sin repetición (sin dos máquinas en el mismo centro de celda).
		celdas := make([][2]float64, 0, s.rect.w*s.rect.d)
		for cz := range s.rect.d {
			for cx := range s.rect.w {
				celdas = append(celdas, [2]float64{
					(float64(s.rect.x) + float64(cx) + 0.5) * reticula,
					(float64(s.rect.z) + float64(cz) + 0.5) * reticula,
				})
			}
		}
		for _, p := range perfis {
			recuento := sec.EnteroEntre(p.min, p.max)
			for k := 0; k < recuento && len(celdas) > 0; k++ {
				i := sec.EnteroEntre(0, len(celdas)-1)
				celda := celdas[i]
				celdas[i] = celdas[len(celdas)-1] // retirar sin reordenar el resto
				celdas = celdas[:len(celdas)-1]
				n++
				ents = append(ents, Entidad{
					ID:         "e" + itoa(n),
					Tipo:       p.tipo,
					Habitacion: s.id,
					Posicion:   [3]float64{celda[0], 0, celda[1]},
					Yaw:        float64(sec.EnteroEntre(0, 3)) * yawLateral,
				})
			}
		}
	}
	return ents
}
