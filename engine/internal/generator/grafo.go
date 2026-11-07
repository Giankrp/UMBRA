package generator

// Grafo y colocación (pipeline pasos 1–4 de docs/PROCEDURAL-GENERATION.md).
//
// Modelo: cada habitación es un rectángulo de celdas enteras de la retícula
// de 4 m. h1 se ancla en el origen; toda sala siguiente SE ANEXA por arista a
// una ya colocada — así la conexión existe por construcción (el grafo es un
// árbol de anexión: conexiones = n−1 y todo es alcanzable desde h1, los
// invariantes de validación lo comprueban después).

// rectArea es un rectángulo en COORDENADAS DE CELDA (1 = 4 m). Las medidas de
// config (múltiplos de 4 m) quedan garantizadas por el tipo: no se puede
// colocar nada fuera de la retícula.
//
// Plano en planta (2D, ejes X y Z del mundo; NO lleva Y): la altura de las
// salas no es variable — la fija el catálogo de módulos (muro de 4 m,
// ADR-0003).
type rectArea struct {
	x int // celda de la esquina OESTE (origen en X)
	z int // celda de la esquina SUR (origen en Z)
	w int // width: nº de celdas de ancho a lo largo de X
	d int // depth: nº de celdas de fondo a lo largo de Z
}

func (r rectArea) solapa(o rectArea) bool {
	return r.x < o.x+o.w && o.x < r.x+r.w && r.z < o.z+o.d && o.z < r.z+r.d
}

// compartido devuelve la arista común de dos rectángulos tangentes: eje de la
// línea ("x" = muro perpendicular a X, corre sobre Z; "z" análogo), celda de
// la línea y el intervalo [desde, hasta) deOverlap en celdas.
func compartido(a, b rectArea) (eje string, fijo, desde, hasta int, ok bool) {
	if a.x+a.w == b.x {
		if d0, d1 := max(a.z, b.z), min(a.z+a.d, b.z+b.d); d0 < d1 {
			return "x", a.x + a.w, d0, d1, true
		}
	}
	if b.x+b.w == a.x {
		if d0, d1 := max(a.z, b.z), min(a.z+a.d, b.z+b.d); d0 < d1 {
			return "x", a.x, d0, d1, true
		}
	}
	if a.z+a.d == b.z {
		if d0, d1 := max(a.x, b.x), min(a.x+a.w, b.x+b.w); d0 < d1 {
			return "z", a.z + a.d, d0, d1, true
		}
	}
	if b.z+b.d == a.z {
		if d0, d1 := max(a.x, b.x), min(a.x+a.w, b.x+b.w); d0 < d1 {
			return "z", a.z, d0, d1, true
		}
	}
	return "", 0, 0, 0, false
}

// hueco la conexión entre dos salas — la línea de muro compartida y la celda
// exacta (sorteada) donde irá LA puerta (tabique compartido de un solo muro).
type hueco struct {
	eje    string // "x" | "z"
	fijo   int    // celda de la línea compartida
	puerta int    // celda a lo largo del overlap donde abrimos hueco
}

// salaColocada nodo del grafo con su rectángulo ya posicionado.
type salaColocada struct {
	id   string
	tipo string
	rect rectArea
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

// tiposSala rota determinísticamente por índice; la asignación por simulación
// (tipos funcionales reales) es de la Fase 4.
var tiposSala = []string{"sala-de-maquinas", "almacen", "sala-electrica", "sala-de-bombas", "pasillo", "habitacion-generica"}

// tipoDeSala: rotación por índice con una LEY de reparto (v3): en mundos de
// al menos 2 salas, la ÚLTIMA es siempre sala de bombas. Sin ella, un
// complejo pequeño (n 2–3, que la rotación pura dejaría sin defensa) sería
// puro desastre sin drama jugable; con ella todo mundo mediano tiene al menos
// una inundación frenable — y las ruinosas decorativas siguen existiendo.
func tipoDeSala(i, n int) string {
	tipo := tiposSala[i%len(tiposSala)]
	if n >= 2 && i == n-1 {
		tipo = "sala-de-bombas"
	}
	return tipo
}

// capacidadPuertas las salas con máquina obligada admiten COMO MUCHO 3
// puertas (padre + 2 hijos): con su suelo mínimo de 2×2 celdas, cada puerta
// bloquea como mucho 1 celda frente a E4 → siempre queda ≥1 celda libre.
// Pasillos y salas sin máquina obligada admiten las que haga falta.
func capacidadPuertas(tipo string) int {
	if perfilExigeMaquina(tipo) {
		return 3
	}
	return -1 // sin tope
}

// Orden canónico de consumo del PRNG en el grafo (docs/SIMULATION.md y
// PROCEDURAL-GENERATION.md — mismo orden SIEMPRE): por sala i ≥ 2 → ancho,
// largo, elección de anexo, celda de hueco. La primera sala: ancho y largo.
func generarGrafo(cfg Config, sec *Secuencia) ([]salaColocada, []hueco) {
	minC, maxC := rangoCeldas(cfg.TamanioHabitaciones)

	salas := make([]salaColocada, 0, cfg.NumHabitaciones)
	huecos := make([]hueco, 0, max(0, cfg.NumHabitaciones-1))
	puertasDe := make([]int, 0, cfg.NumHabitaciones) // puertas por sala (índice grafo)

	for i := range cfg.NumHabitaciones {
		w := sec.EnteroEntre(minC, maxC)
		d := sec.EnteroEntre(minC, maxC)
		tipo := tipoDeSala(i, cfg.NumHabitaciones)
		// Suelo de tamaño para salas que exigen máquina: 2×2 celdas como
		// mínimo (garantía estructural de al menos una celda libre, ver
		// capacidadPuertas).
		if perfilExigeMaquina(tipo) {
			w, d = max(w, 2), max(d, 2)
		}
		s := salaColocada{id: "h" + itoa(i+1), tipo: tipo}

		if i == 0 {
			s.rect = rectArea{x: 0, z: 0, w: w, d: d}
			puertasDe = append(puertasDe, 0)
		} else {
			rect, padre := anexar(salas, puertasDe, w, d, sec)
			s.rect = rect
			if padre >= 0 {
				puertasDe[padre]++
				puertasDe = append(puertasDe, 1)
				// Hueco con el padre: celda sorteada dentro del overlap compartido.
				if eje, fijo, desde, hasta, ok := compartido(rect, salas[padre].rect); ok {
					huecos = append(huecos, hueco{
						eje:    eje,
						fijo:   fijo,
						puerta: desde + sec.EnteroEntre(0, hasta-desde-1),
					})
				}
			} else {
				// Sin padre (no debe ocurrir con n≤16 y este crecimiento):
				// queda disjunta y validar() la rechaza por no ser árbol.
				puertasDe = append(puertasDe, 0)
			}
		}
		salas = append(salas, s)
	}
	// Reparación de tipo (ley v3): la sala de bombeo jamás puede nacer sin
	// espacio para su defensa y su agua. Con E4 + puerta de hijo, una 2×2
	// puede saturarse a CERO celdas libres (las 4 en paso de puerta): si eso
	// ocurre en una sala de bombas, se DEGRADA a pasillo y se PROMOCIONA la
	// sala no-bombas con más espacio (≥2 libres: bomba + agua caben sin
	// invadirse), en orden de grafo y prefiriendo salas de máquinas →
	// pasillo → genérica → almacén → eléctrica. Sin geometría nueva: mismo
	// grafo, mismo PRNG consumido; solo cambian etiquetas de tipo.
	repararTipoSalaDeBombas(&salas, huecos)
	return salas, huecos
}

// repararTipoSalaDeBombas — ver el pase en generarGrafo. Determinista:
// recorre listas ordenadas, sin maps.
func repararTipoSalaDeBombas(salas *[]salaColocada, huecos []hueco) {
	esPump := func(t string) bool { return t == "sala-de-bombas" }
	viable := func(s salaColocada) bool { return len(celdasLibresDe(s, huecos, map[[2]int]bool{})) >= 2 }
	for {
		rota := -1
		for i, s := range *salas {
			if esPump(s.tipo) && !viable(s) {
				rota = i
				break
			}
		}
		if rota < 0 {
			return
		}
		ordenPref := []string{"sala-de-maquinas", "pasillo", "habitacion-generica", "almacen", "sala-electrica"}
		candidato := -1
		for _, pref := range ordenPref {
			for i, s := range *salas {
				if i == rota || esPump(s.tipo) {
					continue
				}
				if s.tipo == pref && viable(s) {
					candidato = i
					break
				}
			}
			if candidato >= 0 {
				break
			}
		}
		(*salas)[rota].tipo = "pasillo"
		if candidato < 0 {
			return // sin candidato: el barrido de tests denunciaría la ley rota
		}
		(*salas)[candidato].tipo = "sala-de-bombas"
	}
}

// anexar busca posiciones libres adyacentes a la masa ya colocada. Orden de
// escaneo canónico (z-, luego x+, zona acotada por bounding box + margen) y
// elección por PRNG: determinista sin depender de iteración de maps. El padre
// es la primera sala TOCADA con cupo de puertas libre; un candidato solo
// tocado por salas saturadas se descarta. Devuelve padre = -1 si no hay
// ningún candidato válido (no debe ocurrir en tamaños MVP).
func anexar(colocadas []salaColocada, puertasDe []int, w, d int, sec *Secuencia) (rectArea, int) {
	minX, maxX := colocadas[0].rect.x, colocadas[0].rect.x+colocadas[0].rect.w
	minZ, maxZ := colocadas[0].rect.z, colocadas[0].rect.z+colocadas[0].rect.d
	for _, s := range colocadas {
		minX, maxX = min(minX, s.rect.x), max(maxX, s.rect.x+s.rect.w)
		minZ, maxZ = min(minZ, s.rect.z), max(maxZ, s.rect.z+s.rect.d)
	}
	// margen: la celda más larga del rango — suficiente para que si EXISTE
	// anexo, esté en la ventana (un anexo pegado a la masa nunca queda más
	// lejos de max(d) celdas del borde).
	pad := max(w, d) + 1
	type cand struct {
		rect  rectArea
		padre int
	}
	var cands []cand
	for z := minZ - pad; z <= maxZ; z++ {
		for x := minX - pad; x <= maxX; x++ {
			r := rectArea{x: x, z: z, w: w, d: d}
			descartado := false
			for _, s := range colocadas {
				if r.solapa(s.rect) {
					descartado = true
					break
				}
			}
			if descartado {
				continue
			}
			for i, s := range colocadas {
				if _, _, _, _, ok := compartido(r, s.rect); !ok {
					continue
				}
				if cap := capacidadPuertas(s.tipo); cap >= 0 && puertasDe[i] >= cap {
					continue // saturada de puertas: no puede ser el padre
				}
				cands = append(cands, cand{r, i})
				break // el padre canónico es la primera tocada con cupo
			}
		}
	}
	if len(cands) == 0 {
		// Invariante roto (no debe ocurrir con este crecimiento): se coloca
		// disjunto al este de la masa y validar() lo detectará porque faltará
		// una conexión/puerta.
		return rectArea{x: maxX + 1, z: minZ, w: w, d: d}, -1
	}
	elegido := cands[sec.EnteroEntre(0, len(cands)-1)]
	return elegido.rect, elegido.padre
}

// itoa mínimo para IDs ("h12") sin traer strconv aquí.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
