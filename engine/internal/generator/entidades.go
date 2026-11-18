package generator

import "strconv"

// Entidades del plano (pipeline paso 6 de docs/PROCEDURAL-GENERATION.md, en
// su versión de COLOCACIÓN: quién vive en cada sala y dónde; el estado
// simulado vive en `world`/`simulation`).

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
	"sala-de-maquinas":    {{tipo: "generador", min: 1, max: 2}, {tipo: "deposito", min: 0, max: 1}, {tipo: "fuga", min: 0, max: 1}},
	"almacen":             {{tipo: "deposito", min: 1, max: 3}, {tipo: "fuga", min: 0, max: 1}},
	"sala-electrica":      {{tipo: "cuadro-electrico", min: 1, max: 2}},
	"sala-de-bombas":      {{tipo: "bomba", min: 1, max: 2}, {tipo: "deposito", min: 0, max: 1}, {tipo: "fuga", min: 0, max: 1}},
	"pasillo":             {{tipo: "fuga", min: 0, max: 1}},
	"habitacion-generica": {{tipo: "deposito", min: 0, max: 1}, {tipo: "fuga", min: 0, max: 1}},
}

// fugaMaxPorPlano techo de fugas DECORATIVAS por instalación: 0–1 por sala
// perfilada con un máximo global de 2 (v3: el caos ruinoso existe — esas no
// se pueden parar y nadie ha traído aún la regla de reparación — pero ningún
// mundo es puro desastre: las estructurales de las salas de bombas se
// garantizan aparte, son diseño, no azar; docs/SIMULATION.md).
const fugaMaxPorPlano = 2

// piso divide enteros redondeando hacia abajo. int() de Go trunca hacia
// cero: con posiciones negativas asignaría la celda contigua equivocada.
func piso(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// celdaDe traduce una posición del mundo a su índice de celda GLOBAL
// (columna, fila). Las entidades se colocan SIEMPRE en el centro de celda,
// así que la división es exacta salvo por el signo.
func celdaDe(pos [3]float64) [2]int {
	return [2]int{piso(int(pos[0]), int(reticula)), piso(int(pos[2]), int(reticula))}
}

// celdasProhibidas las celdas inmediatamente adyacentes a cada hueco por el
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

// perfilExigeMaquina true si el perfil de la sala pide AL MENOS una máquina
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

// esSalaDeBombas la sala de bombeo por diseño: donde el edificio previó la
// defensa hídrica (doctrina Opción 2 — su fuga estructural es obligatoria).
func esSalaDeBombas(tipo string) bool {
	return tipo == "sala-de-bombas"
}

// celdasLibresDe sala: celdas GLOBALES no prohibidas (E4) y no ocupadas, en
// orden de barrido fila a fila. Determinista (listas ordenadas, nunca maps).
func celdasLibresDe(s salaColocada, huecos []hueco, ocupadas map[[2]int]bool) [][2]int {
	prohibidas := celdasProhibidas(s.rect, huecos)
	libres := make([][2]int, 0, s.rect.w*s.rect.d)
	for cz := 0; cz < s.rect.d; cz++ {
		for cx := 0; cx < s.rect.w; cx++ {
			g := [2]int{s.rect.x + cx, s.rect.z + cz}
			if prohibidas[g] || ocupadas[g] {
				continue
			}
			libres = append(libres, g)
		}
	}
	return libres
}

// prohibidaPara true si la celda GLOBAL dada sería paso de puerta para la
// sala (misma geometría de celdasProhibidas, consulta puntual).
func prohibidaPara(s *salaColocada, huecos []hueco, g [2]int) bool {
	return celdasProhibidas(s.rect, huecos)[g]
}

// colocarEntidadEn añade una entidad del tipo pedido en la primera celda
// libre de la sala (orden de barrido, sin sorteo — la garantía es un acto de
// diseño, no de azar) y marca la celda como ocupada. Devuelve false si la
// sala está rellena.
func colocarEntidadEn(
	ents *[]Entidad, s salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int, tipo string,
) bool {
	for _, g := range celdasLibresDe(s, huecos, ocupadas) {
		*ents = append(*ents, Entidad{
			ID:         "e" + strconv.Itoa(*n+1),
			Tipo:       tipo,
			Habitacion: s.id,
			Posicion:   [3]float64{(float64(g[0]) + 0.5) * reticula, 0, (float64(g[1]) + 0.5) * reticula},
			Yaw:        0,
		})
		ocupadas[g] = true
		*n++
		return true
	}
	return false
}

func colocarFugaEn(
	ents *[]Entidad, s salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) bool {
	return colocarEntidadEn(ents, s, huecos, ocupadas, n, "fuga")
}

// colocarBombaEn se usa en la garantía global de bombeo (una instalación de
// una sola sala no tiene perfil de sala de bombas, pero el MVP exige bomba).
func colocarBombaEn(
	ents *[]Entidad, s salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) bool {
	return colocarEntidadEn(ents, s, huecos, ocupadas, n, "bomba")
}

func colocarGeneradorEn(
	ents *[]Entidad, s salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) bool {
	return colocarEntidadEn(ents, s, huecos, ocupadas, n, "generador")
}

// garantizarGeneradorEnPlano garantiza que todo plano tenga al menos un
// generador. La sala de máquinas suele aportarlo; si una geometría extrema la
// satura, se coloca en una celda libre o se convierte una entidad opcional.
func garantizarGeneradorEnPlano(
	ents *[]Entidad, salas []salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) {
	for _, e := range *ents {
		if e.Tipo == "generador" {
			return
		}
	}

	for _, s := range salas {
		if s.tipo == "sala-de-maquinas" && colocarGeneradorEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}
	// No ocupar la última celda de una sala de bombas: su reserva es para la
	// fuga estructural y para que la bomba nunca se quede sin sitio.
	for _, s := range salas {
		if s.tipo != "sala-de-bombas" && colocarGeneradorEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}
	for _, s := range salas {
		if colocarGeneradorEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}

	for i := range *ents {
		e := &(*ents)[i]
		if e.Tipo == "deposito" || e.Tipo == "cuadro-electrico" {
			e.Tipo = "generador"
			return
		}
	}

	// Último recurso: si hay varias bombas, una pasa a generador.
	bombas := 0
	for i := range *ents {
		if (*ents)[i].Tipo != "bomba" {
			continue
		}
		bombas++
		if bombas > 1 {
			(*ents)[i].Tipo = "generador"
			return
		}
	}
}

// garantizarBombaEnPlano garantiza el mínimo del MVP: todo plano tiene al
// menos una bomba. Normalmente la sala de bombas ya la aporta; en mundos de
// una sola sala (sala-de-maquinas) se coloca en una celda libre o se convierte
// un depósito/cuadro opcional, sin romper la validez ni el determinismo.
func garantizarBombaEnPlano(
	ents *[]Entidad, salas []salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) {
	for _, e := range *ents {
		if e.Tipo == "bomba" {
			return
		}
	}

	// 1) celda libre: primero la sala de bombas (es su función), después la
	// de máquinas y, por último, cualquier sala.
	for _, s := range salas {
		if s.tipo == "sala-de-bombas" && colocarBombaEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}
	for _, s := range salas {
		if s.tipo == "sala-de-maquinas" && colocarBombaEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}
	for _, s := range salas {
		if colocarBombaEn(ents, s, huecos, ocupadas, n) {
			return
		}
	}

	// 2) sin celda libre: convertir una entidad opcional en el sitio.
	for i := range *ents {
		e := &(*ents)[i]
		if e.Tipo == "deposito" || e.Tipo == "cuadro-electrico" {
			e.Tipo = "bomba"
			return
		}
	}

	// 3) último recurso: si hay varios generadores, uno se convierte. Nunca
	// se deja el plano sin generador.
	generadores := 0
	for i := range *ents {
		if (*ents)[i].Tipo != "generador" {
			continue
		}
		generadores++
		if generadores > 1 {
			(*ents)[i].Tipo = "bomba"
			return
		}
	}
}

// garantizarFugaEnDrenables (Opción 2 — verosimilitud industrial: el agua
// aparece donde el edificio previó defensa). Estrategias por sala de bombeo
// sin agua, en orden:
//  1. celda libre propia → colocar la fuga.
//  2. decoración propia → convertirla in situ (cero movimientos, cero riesgo).
//  3. INTERCAMBIO con decoración ajena: una fuga de otra sala ocupa la
//     primera celda libre de la sala de bombeo y el decorado viaja a la
//     celda natal de esa fuga (interior de sala y E4 comprobado; la
//     decoración jamás aterriza en paso de puerta). La bomba no se toca.
//  4. ÚLTIMO RECURSO (solo geometría extrema: 2×2 con 3 puertas donde la
//     bomba llena todo): la bomba viaja a una celda libre de otra sala NO
//     de bombeo — sigue existiendo y defiende desde fuera; la receptora
//     queda marcada como colateral y no exige agua propia.
//
// Sin salas de bombeo (mundo de 1 sala): garantía genérica — primera celda
// libre del plano o conversión de decoración; todo plano tiene ≥1 fuga.
// Determinismo: listas ordenadas, sin maps en las decisiones; el pase se
// repite hasta el punto fijo con cota dura de 4 rondas (terminación
// garantizada sea cual sea la geometría). Cada estrategia es una closure
// que devuelve si actuó — nada de breaks anidados que deshagan el trabajo.
func garantizarFugaEnDrenables(
	ents *[]Entidad, salas []salaColocada, huecos []hueco, ocupadas map[[2]int]bool, n *int,
) {
	esOpcional := func(tipo string) bool {
		return tipo == "deposito" || tipo == "cuadro-electrico"
	}
	salaDe := func(id string) *salaColocada {
		for i := range salas {
			if salas[i].id == id {
				return &salas[i]
			}
		}
		return nil
	}
	pumpSala := map[string]bool{}
	for _, s := range salas {
		if esSalaDeBombas(s.tipo) {
			pumpSala[s.id] = true
		}
	}
	contarFugas := func() (porSala map[string]int, total int) {
		porSala = map[string]int{}
		for _, e := range *ents {
			if e.Tipo == "fuga" {
				porSala[e.Habitacion]++
				total++
			}
		}
		return porSala, total
	}

	transplantes := map[string]bool{} // salas que recibieron maquinaria extra

	intercambioDeco := func(salaID string) bool {
		salaBomba := salaDe(salaID)
		if salaBomba == nil {
			return false
		}
		for i := range *ents {
			f := &(*ents)[i]
			if f.Tipo != "fuga" || f.Habitacion == salaID {
				continue
			}
			for j := range *ents {
				c := &(*ents)[j]
				if c.Habitacion == salaID || !esOpcional(c.Tipo) {
					continue
				}
				salaFuga := salaDe(f.Habitacion)
				if salaFuga == nil {
					continue
				}
				celdaDeco := celdaDe(c.Posicion)
				// el destino del decorado (celda natal de la fuga) no puede
				// ser paso de puerta de la sala de la fuga
				if prohibidaPara(salaFuga, huecos, celdaDeco) {
					continue
				}
				libres := celdasLibresDe(*salaBomba, huecos, ocupadas)
				if len(libres) == 0 {
					continue
				}
				g := libres[0]
				origenFuga := f.Habitacion
				f.Posicion = [3]float64{(float64(g[0]) + 0.5) * reticula, 0, (float64(g[1]) + 0.5) * reticula}
				f.Habitacion = salaID
				f.Yaw = 0
				c.Posicion = [3]float64{(float64(celdaDeco[0]) + 0.5) * reticula, 0, (float64(celdaDeco[1]) + 0.5) * reticula}
				c.Habitacion = origenFuga
				c.Yaw = 0
				ocupadas[g] = true
				ocupadas[celdaDeco] = true
				return true
			}
		}
		return false
	}

	bombaViajera := func(salaID string) bool {
		for i := range *ents {
			b := &(*ents)[i]
			if b.Habitacion != salaID || b.Tipo != "bomba" {
				continue
			}
			celdaBomba := celdaDe(b.Posicion)
			for _, d := range salas {
				if d.id == salaID || pumpSala[d.id] || transplantes[d.id] {
					continue
				}
				libres := celdasLibresDe(d, huecos, ocupadas)
				if len(libres) == 0 {
					continue
				}
				g := libres[0]
				b.Posicion = [3]float64{(float64(g[0]) + 0.5) * reticula, 0, (float64(g[1]) + 0.5) * reticula}
				b.Habitacion = d.id
				b.Yaw = 0
				ocupadas[g] = true
				ocupadas[celdaBomba] = false
				transplantes[d.id] = true
				return true
			}
		}
		return false
	}

	// cota dura 4 rondas: el punto fijo se alcanza mucho antes; garantiza
	// terminación sea cual sea la geometría (determinismo).
	for ronda := 0; ronda < 4; ronda++ {
		porSala, total := contarFugas()
		accion := false
		for _, s := range salas {
			if !pumpSala[s.id] || transplantes[s.id] || porSala[s.id] > 0 {
				continue
			}
			// 1) libre propia
			if colocarFugaEn(ents, s, huecos, ocupadas, n) {
				accion = true
				continue
			}
			// 2) decoración propia in situ
			convertida := false
			for i := range *ents {
				e := &(*ents)[i]
				if e.Habitacion == s.id && esOpcional(e.Tipo) {
					e.Tipo = "fuga"
					accion = true
					convertida = true
					break
				}
			}
			if convertida {
				continue
			}
			// 3) intercambio con decoración ajena
			if intercambioDeco(s.id) {
				accion = true
				continue
			}
			// 4) la bomba viaja (último recurso)
			if bombaViajera(s.id) {
				accion = true
			}
		}
		// garantía genérica SOLO en mundos sin bombeo: todo plano tiene ≥1 fuga
		if total == 0 && len(pumpSala) == 0 {
			colocada := false
			for _, s := range salas {
				if colocarFugaEn(ents, s, huecos, ocupadas, n) {
					colocada = true
					accion = true
					break
				}
			}
			if !colocada {
				for i := range *ents {
					e := &(*ents)[i]
					if esOpcional(e.Tipo) {
						e.Tipo = "fuga"
						accion = true
						break
					}
				}
			}
		}
		if !accion {
			break // punto fijo
		}
	}
}

// generarEntidades coloca las entidades de todas las salas, excluyendo las
// celdas frente a puertas. Orden canónico de consumo del PRNG (determinismo):
// salas en el orden del grafo → perfil en el orden declarado → recuento → por
// entidad: celda y giro. Si una sala no tiene celdas libres (todo frente a
// puertas), se colocan menos máquinas que el recuento sorteado — determinista
// y sin error: es una consecuencia geométrica legítima de salas diminutas.
//
// RESERVA DE CELDA (v2, doctrina Opción 2): en las salas de bombeo las
// máquinas ceden la ÚLTIMA celda libre al agua — entre todas pueden ocupar
// como mucho len(disp)-1 celdas y la restante es el sitio natal garantizado
// de la fuga (sorteada al final del perfil, sin tope decorativo). Las mínimas
// exigidas no sufren: la geometría de sala de bombeo (suelo 2×2 + tope de 3
// puertas) da ≥2 libres y la bomba exige 1.
func generarEntidades(salas []salaColocada, huecos []hueco, sec *Secuencia) []Entidad {
	ents := make([]Entidad, 0, len(salas))
	n := 0
	fugasDecorativas := 0
	ocupadas := map[[2]int]bool{} // celdas GLOBALES con entidad ya colocada
	for _, s := range salas {
		perfis, ok := perfilesPorTipo[s.tipo]
		if !ok {
			continue
		}
		type celda struct{ cx, cz int } // índices GLOBALES de columna/fila
		celdasGlobales := celdasLibresDe(s, huecos, ocupadas)
		disp := make([]celda, 0, len(celdasGlobales))
		for _, g := range celdasGlobales {
			disp = append(disp, celda{g[0], g[1]})
		}
		reservaAgua := esSalaDeBombas(s.tipo) && len(disp) >= 2
		maquinasPuestas := 0
		for _, p := range perfis {
			recuento := sec.EnteroEntre(p.min, p.max)
			switch {
			case p.tipo == "fuga":
				if !reservaAgua {
					recuento = min(recuento, max(fugaMaxPorPlano-fugasDecorativas, 0)) // techo decorativo
				}
			case reservaAgua:
				recuento = min(recuento, len(disp)-1-maquinasPuestas)
			}
			recuento = max(recuento, 0)
			for k := 0; k < recuento && len(disp) > 0; k++ {
				i := sec.EnteroEntre(0, len(disp)-1)
				c := disp[i]
				disp[i] = disp[len(disp)-1] // retirar sin reordenar el resto
				disp = disp[:len(disp)-1]
				if p.tipo == "fuga" {
					fugasDecorativas++
				} else {
					maquinasPuestas++
				}
				ocupadas[[2]int{c.cx, c.cz}] = true
				n++
				ents = append(ents, Entidad{
					ID:         "e" + strconv.Itoa(n),
					Tipo:       p.tipo,
					Habitacion: s.id,
					Posicion:   [3]float64{(float64(c.cx) + 0.5) * reticula, 0, (float64(c.cz) + 0.5) * reticula},
					Yaw:        float64(sec.EnteroEntre(0, 3)) * yawLateral,
				})
			}
		}
	}
	garantizarGeneradorEnPlano(&ents, salas, huecos, ocupadas, &n)
	garantizarBombaEnPlano(&ents, salas, huecos, ocupadas, &n)
	garantizarFugaEnDrenables(&ents, salas, huecos, ocupadas, &n)
	return ents
}
