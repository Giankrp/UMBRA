package generator

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func configBase(t *testing.T) Config {
	t.Helper()
	c, err := Normalizar(Config{Semilla: 7, NumHabitaciones: 1})
	if err != nil {
		t.Fatalf("config base inválida: %v", err)
	}
	return c
}

// La fórmula de derivación es la promesa de que "no hay paredes volando":
// para UNA sala de cW×cD celdas → exactamente cW·cD suelos + 2(cW+cD) muros
// + 4 postes (sin vecinos: todo es frontera exterior). Se comprueba sobre
// todas las semillas y tamaños posibles.
// Barrido de la garantía v1: TODA instalación tiene entre 1 y 3 fugas (sin
// fuga el mundo sería estático — la regla de simulación solo acumula agua en
// las salas con fuga; el techo mantiene el drama localizado). Se comprueba
// además que la fuga es una entidad más válida (su celda respeta E4 porque
// validar() ya corre dentro de GenerarPlano).
func TestFugasGarantizadasYPorRango(t *testing.T) {
	for n := range 8 {
		n += 1
		for semilla := range 60 {
			cfg := configBase(t)
			cfg.NumHabitaciones = n
			cfg.TamanioHabitaciones = tamanioMedio
			cfg.Deterioro = 0.6
			cfg.Semilla = uint64(semilla)

			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("n=%d semilla=%d: %v", n, semilla, err)
			}
			fugas := 0
			bombas := 0
			generadores := 0
			for _, e := range plano.Entidades {
				switch e.Tipo {
				case "fuga":
					fugas++
				case "bomba":
					bombas++
				case "generador":
					generadores++
				}
			}
			if fugas < 1 || fugas > fugaMaxPorPlano+2 {
				// decorativas ≤2 + hasta 2 estructurales (una por sala de bombas)
				t.Fatalf("n=%d semilla=%d: %d fugas (permitido 1–%d)", n, semilla, fugas, fugaMaxPorPlano+2)
			}
			// Ley v3: todo mundo de ≥2 salas tiene al menos UNA sala de
			// bombas — siempre existe al menos una inundación frenable.
			if n >= 2 {
				tiposPlano := map[string]bool{}
				for _, h := range plano.Habitaciones {
					tiposPlano[h.Tipo] = true
				}
				if !tiposPlano["sala-de-bombas"] {
					t.Fatalf("n=%d semilla=%d: mundo sin sala de bombas", n, semilla)
				}
			}
			// Garantía global del MVP: todo plano legal tiene generador y
			// bomba, incluso el mundo de una sola sala (sala-de-maquinas).
			if bombas == 0 {
				t.Fatalf("n=%d semilla=%d: plano sin bomba", n, semilla)
			}
			if generadores == 0 {
				t.Fatalf("n=%d semilla=%d: plano sin generador", n, semilla)
			}
		}
	}
}

// Semillas concretas donde el azar de perfiles pone la fuga JUNTO a la
// bomba (su sala es la que hay que desaguear — el caso más dramático y la
// comprobación de que la garantía no rompe la validez del plano). La
// garantía puede colocar en CUALQUIER sala con celda libre (incluidas las
// sin perfil: el drama localizado importa más que el purismo de perfil).
func TestFugaConviveConBombaAlgunasSemillas(t *testing.T) {
	convive := 0
	for semilla := range 40 {
		cfg := configBase(t)
		cfg.NumHabitaciones = 5
		cfg.Semilla = uint64(semilla)
		plano, err := GenerarPlano(cfg)
		if err != nil {
			t.Fatalf("semilla=%d: %v", semilla, err)
		}
		salaBomba, salaFuga := "", ""
		for _, e := range plano.Entidades {
			switch e.Tipo {
			case "bomba":
				salaBomba = e.Habitacion
			case "fuga":
				if salaFuga == "" {
					salaFuga = e.Habitacion
				}
			}
		}
		if salaBomba != "" && salaBomba == salaFuga {
			convive++
		}
	}
	if convive == 0 {
		t.Error("ninguna semilla 0–39 pone fuga en la sala de la bomba — el reparto está sesgado")
	}
}

// Invariante Opción 2 (v2): TODA sala de bombeo termina CON SU FUGA — el
// drama nace donde el edificio previó defensa. La defensa (bombas) se
// preserva global: ningún plano pierde bombas (la rama 4 de la garantía mueve
// UNA bomba única de salas geométricamente extremas a otra sala, marcada
// como colateral — el barrido lo permite y el ciclo dramático lo verifica
// por HTTP). Se barre sobre el rango completo de tamaños y 120 semillas.
func TestFugasEnTodasLasSalasDeBombas(t *testing.T) {
	for n := 1; n <= 8; n++ {
		for semilla := range 120 {
			cfg := configBase(t)
			cfg.NumHabitaciones = n
			cfg.TamanioHabitaciones = tamanioMedio
			cfg.Deterioro = 0.6
			cfg.Semilla = uint64(semilla)

			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("n=%d semilla=%d: %v", n, semilla, err)
			}
			tipos := map[string]string{}
			for _, h := range plano.Habitaciones {
				tipos[h.ID] = h.Tipo
			}
			conBomba := map[string]bool{}
			conFuga := map[string]bool{}
			total := 0
			for _, e := range plano.Entidades {
				switch e.Tipo {
				case "bomba":
					conBomba[e.Habitacion] = true
				case "fuga":
					conFuga[e.Habitacion] = true
					total++
				}
			}
			if total < 1 {
				t.Fatalf("n=%d semilla=%d: plano sin fugas", n, semilla)
			}
			hayBomba := false
			for _, e := range plano.Entidades {
				if e.Tipo == "bomba" {
					hayBomba = true
					break
				}
			}
			if !hayBomba {
				for sala, tipo := range tipos {
					if tipo == "sala-de-bombas" && !conBomba[sala] {
						t.Fatalf("n=%d semilla=%d: plano sin ninguna bomba pese a tener %s", n, semilla, sala)
					}
				}
			}
			for sala, tipo := range tipos {
				if tipo != "sala-de-bombas" {
					continue
				}
				if !conFuga[sala] {
					t.Fatalf("n=%d semilla=%d: sala de bombas %s sin fuga drenable", n, semilla, sala)
				}
				if !conBomba[sala] {
					t.Fatalf("n=%d semilla=%d: sala de bombas %s sin bomba (reparación de tipo rota)", n, semilla, sala)
				}
			}
		}
	}
}

func TestDerivacionSalaUnicaRespetaFormula(t *testing.T) {
	for _, tamanio := range []string{tamanioPequeno, tamanioMedio, tamanioGrande} {
		for semilla := range 200 {
			cfg := configBase(t)
			cfg.TamanioHabitaciones = tamanio
			cfg.Semilla = uint64(semilla)
			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("%s semilla %d: %v", tamanio, semilla, err)
			}

			hab := plano.Habitaciones[0]
			cW := int(hab.BBox[2] / reticula)
			cD := int(hab.BBox[3] / reticula)

			minC, maxC := rangoCeldas(tamanio)
			// h1 es sala-de-maquinas: perfil con máquina obligada → suelo 2×2.
			minC, maxC = max(minC, 2), max(maxC, 2)
			if cW < minC || cW > maxC || cD < minC || cD > maxC {
				t.Fatalf("%s semilla %d: celdas (%d,%d) fuera de [%d,%d]", tamanio, semilla, cW, cD, minC, maxC)
			}
			esperado := cW*cD + 2*(cW+cD) + 4
			arquitectura := 0
			for _, c := range plano.Colocaciones {
				if esModuloArquitectura(c.Modulo) {
					arquitectura++
				}
			}
			if arquitectura != esperado {
				t.Fatalf("%s semilla %d: %d colocaciones de arquitectura, la fórmula exige %d (%dx%d)",
					tamanio, semilla, arquitectura, esperado, cW, cD)
			}
		}
	}
}

// Geometría exacta de la convención para UNA celda de 4×4: muros a 0,1 m por
// fuera del borde, postes en los vértices, suelo al centro; con deterioro 0,
// tintes exactos [1,1,1]. Se prueba contra la derivación directamente (sala
// 1×1 tipo genérico, sin grafo) para aíslaar la geometría del suelo de tamaño.
func TestDerivacionGeometriaCeldaUnica(t *testing.T) {
	salas := []salaColocada{{id: "h1", tipo: "habitacion-generica", rect: rectArea{x: 0, z: 0, w: 1, d: 1}}}
	sec := NuevaSecuencia(7)
	cols := derivarColocaciones(salas, nil, 0, sec)

	deseadas := []struct {
		modulo string
		x, z   float64
		yaw    float64
	}{
		{"floor", 2, 2, 0},
		{"wall-straight", -0.1, 2, yawLateral},
		{"wall-straight", 4.1, 2, yawLateral},
		{"wall-straight", 2, -0.1, 0},
		{"wall-straight", 2, 4.1, 0},
		{"corner-outer", -0.1, -0.1, 0},
		{"corner-outer", 4.1, -0.1, 0},
		{"corner-outer", -0.1, 4.1, 0},
		{"corner-outer", 4.1, 4.1, 0},
	}
	if len(cols) != len(deseadas) {
		t.Fatalf("%d colocaciones, se esperaban %d", len(cols), len(deseadas))
	}
	for i, q := range deseadas {
		c := cols[i]
		if c.Modulo != q.modulo ||
			math.Abs(c.Posicion[0]-q.x) > 1e-9 ||
			math.Abs(c.Posicion[2]-q.z) > 1e-9 ||
			math.Abs(c.Yaw-q.yaw) > 1e-9 {
			t.Errorf("colocación %d: got %v en (%.2f,%.2f) yaw %.3f, want %v en (%.2f,%.2f) yaw %.3f",
				i, c.Modulo, c.Posicion[0], c.Posicion[2], c.Yaw, q.modulo, q.x, q.z, q.yaw)
		}
		if !reflect.DeepEqual(c.Tinte, []float64{1, 1, 1}) {
			t.Errorf("colocación %d con deterioro 0: tinte %v, want [1,1,1]", i, c.Tinte)
		}
	}
}

// Determinismo de plano completo y variedad de tintes con deterioro alto.
func TestPlanoDeterministaYVariedad(t *testing.T) {
	cfg := configBase(t)
	cfg.TamanioHabitaciones = tamanioGrande
	cfg.Deterioro = 0.65

	p1, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p1, p2) {
		t.Fatal("dos GenerarPlano con config idéntica divergieron")
	}

	unicos := map[[3]float64]bool{}
	for _, c := range p1.Colocaciones {
		if len(c.Tinte) == 3 {
			unicos[[3]float64{c.Tinte[0], c.Tinte[1], c.Tinte[2]}] = true
		}
	}
	if len(unicos) < 2 {
		t.Error("con deterioro 0,65 todos los tintes son idénticos — no hay variedad")
	}
}

// El tinte debe respetar su banda pactada: 1 ± deterioro·0,15.
func TestTinteDentroDeBanda(t *testing.T) {
	cfg := configBase(t)
	cfg.Deterioro = 1 // amplitud máxima: [0.85, 1.15]
	for semilla := range 50 {
		cfg.Semilla = uint64(semilla)
		plano, err := GenerarPlano(cfg)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range plano.Colocaciones {
			for _, v := range c.Tinte {
				if v < 0.85 || v > 1.15 {
					t.Fatalf("semilla %d: tinte %v fuera de banda [0.85, 1.15]", semilla, c.Tinte)
				}
			}
		}
	}
}

// El deterioro inicial es dato de plano por sala: dentro de rango, con daños
// conocidos y sin inventarlos cuando el config no tiene deterioro ni edad.
func TestDeterioroInicialPorSala(t *testing.T) {
	cfg := configBase(t)
	cfg.NumHabitaciones = 6
	cfg.Deterioro = 0.8
	cfg.Edad = 60
	plano, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range plano.Habitaciones {
		if h.DeterioroInicial < 0 || h.DeterioroInicial > 1 {
			t.Errorf("sala %s: deterioroInicial %v fuera de [0,1]", h.ID, h.DeterioroInicial)
		}
		if h.Danios == nil {
			t.Errorf("sala %s: danios debe ser [] no nil", h.ID)
		}
		for _, danio := range h.Danios {
			if !esDanioValido(danio) {
				t.Errorf("sala %s: daño desconocido %q", h.ID, danio)
			}
		}
	}

	cfg0 := configBase(t)
	cfg0.Deterioro, cfg0.Edad = 0, 0
	limpio, err := GenerarPlano(cfg0)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range limpio.Habitaciones {
		if h.DeterioroInicial != 0 || len(h.Danios) != 0 {
			t.Errorf("sala %s sin deterioro configurado: %v %v", h.ID, h.DeterioroInicial, h.Danios)
		}
	}
}

// Garantía estructural del suelo 2×2 + tope de 3 puertas: una sala de bombas
// con TRES puertas en celdas distintas conserva al menos una celda libre y
// SIEMPRE recibe su bomba obligatoria (la estrella que rompió la semilla 5).
func TestSalaMaquinasTresPuertasConservaBomba(t *testing.T) {
	salas := []salaColocada{{id: "h1", tipo: "sala-de-bombas", rect: rectArea{x: 0, z: 0, w: 2, d: 2}}}
	huecos := []hueco{
		{eje: "x", fijo: 0, puerta: 0}, // oeste → bloquea (0,0)
		{eje: "x", fijo: 2, puerta: 1}, // este → bloquea (1,1)
		{eje: "z", fijo: 0, puerta: 1}, // sur → bloquea (1,0)
	}
	sec := NuevaSecuencia(3)
	ents := generarEntidades(salas, huecos, sec)
	if len(ents) == 0 {
		t.Fatal("sala de bombas 2×2 con 3 puertas sin bomba — la garantía estructural falló")
	}
	prohibidas := celdasProhibidas(salas[0].rect, huecos)
	for _, e := range ents {
		celda := [2]int{int(math.Floor(e.Posicion[0] / reticula)), int(math.Floor(e.Posicion[2] / reticula))}
		if prohibidas[celda] {
			t.Fatalf("%s colocada en celda prohibida %v", e.ID, celda)
		}
	}
}

// --- grafo multi-sala (micro-paso 6) ---

// Invariantes sobre muchas combinaciones n×semilla: n habitaciones, sin
// solapes, exactamente 2 puertas por conexión (árbol de anexión ⇒ n−1
// conexiones), cada sala con su suelo. Esto ES la garantía de que "las
// paredes no vuelan" — y validar() dentro de GenerarPlano rechaza lo contrario.
func TestGrafoMultiSalaInvariantes(t *testing.T) {
	for n := 1; n <= 6; n++ {
		for semilla := range 60 {
			cfg := configBase(t)
			cfg.NumHabitaciones = n
			cfg.TamanioHabitaciones = tamanioMedio
			cfg.Deterioro = 0.5
			cfg.Semilla = uint64(semilla)

			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("n=%d semilla=%d: %v", n, semilla, err)
			}
			if len(plano.Habitaciones) != n {
				t.Fatalf("n=%d: %d habitaciones generadas", n, len(plano.Habitaciones))
			}
			puertas := 0
			suelos := map[string]int{}
			for _, c := range plano.Colocaciones {
				if c.Modulo == "wall-door" {
					puertas++
				}
				if c.Modulo == "floor" {
					suelos[c.Habitacion]++
				}
			}
			if puertas != n-1 { // tabique compartido: UNA hoja por conexión
				t.Fatalf("n=%d semilla=%d: %d puertas, se esperaban %d (una por conexión)", n, semilla, puertas, n-1)
			}
			for _, h := range plano.Habitaciones {
				if suelos[h.ID] == 0 {
					t.Fatalf("n=%d semilla=%d: %s sin suelo", n, semilla, h.ID)
				}
			}
		}
	}
}

// Determinismo del plano COMPLETO (grafo + derivación + tintes): misma config,
// dos llamadas → struct idéntico.
func TestPlanoMultiSalaDeterminista(t *testing.T) {
	cfg := configBase(t)
	cfg.NumHabitaciones = 5
	cfg.TamanioHabitaciones = tamanioMedio
	cfg.Deterioro = 0.5
	cfg.Semilla = 987654321

	a, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerarPlano(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("dos planos con config idéntica divergieron")
	}
}

// Criterio de cierre de la Fase 3 (docs/ROADMAP.md): "distintas semillas →
// instalaciones distintas". Barrido de 60 semillas con la misma config: todas
// las firmas (recuentos + posiciones + tintes) deben ser distintas entre sí.
func TestDistintasSemillasInstalacionesDistintas(t *testing.T) {
	firmas := map[string]int{}
	for semilla := range 60 {
		cfg := configBase(t)
		cfg.NumHabitaciones = 5
		cfg.TamanioHabitaciones = tamanioMedio
		cfg.Deterioro = 0.6
		cfg.Semilla = uint64(semilla)
		plano, err := GenerarPlano(cfg)
		if err != nil {
			t.Fatalf("semilla %d: %v", semilla, err)
		}
		firma := fmt.Sprintf("%v", plano.Colocaciones) + fmt.Sprintf("%v", plano.Entidades)
		if previa, visto := firmas[firma]; visto {
			t.Fatalf("semillas %d y %d produjeron la MISMA instalación", previa, semilla)
		}
		firmas[firma] = semilla
	}
}

// --- E4: máquinas nunca frente a una puerta ---

// La función de bloqueo, caso unitario con las cuatro paredes de una sala
// 2×1: cada hueco bloquea la celda contigua POR DENTRO de la sala (línea
// oeste → columna x; línea este → última columna; sur/norte análogos en filas).
func TestCeldasProhibidasUnitario(t *testing.T) {
	r := rectArea{x: 0, z: 0, w: 2, d: 1}
	huecos := []hueco{
		{eje: "x", fijo: 0, puerta: 0}, // muro oeste
		{eje: "x", fijo: 2, puerta: 0}, // muro este → celda (1,0)
		{eje: "z", fijo: 0, puerta: 0}, // muro sur → celda (0,0)
		{eje: "z", fijo: 1, puerta: 1}, // muro norte → celda (1,0)
	}
	got := celdasProhibidas(r, huecos)
	queridas := [][2]int{{0, 0}, {1, 0}}
	for _, q := range queridas {
		if !got[q] {
			t.Errorf("celda %v debería estar prohibida, map: %v", q, got)
		}
	}
	if len(got) != 2 {
		t.Errorf("se esperaban 2 celdas prohibidas, got %d: %v", len(got), got)
	}
}

// Barrido: ni una sola entidad en la celda de paso de una puerta, sobre
// muchas semillas×salas (validar() ya lo rechaza con error → cualquier
// regresión en la exclusión revienta el plano y el test lo pilla).
func TestEntidadesNuncaFrenteAPuerta(t *testing.T) {
	for n := 2; n <= 6; n++ {
		for semilla := range 80 {
			cfg := configBase(t)
			cfg.NumHabitaciones = n
			cfg.TamanioHabitaciones = tamanioMedio
			cfg.Deterioro = 0.6
			cfg.Semilla = uint64(semilla)

			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("n=%d semilla=%d: %v", n, semilla, err)
			}
			// Comprobación EXPLÍCITA (además del gate de validar): a partir
			// de las propias colocaciones wall-door se derivan las celdas de
			// paso y se exige que ninguna entidad esté en ellas.
			for _, e := range plano.Entidades {
				for _, d := range plano.Colocaciones {
					if d.Modulo != "wall-door" {
						continue
					}
					for _, h := range plano.Habitaciones {
						if h.ID != e.Habitacion {
							continue
						}
						r := rectFromBBox(h.BBox)
						var prohibida [2]int
						switch {
						case d.Yaw == 0 && int(math.Round(d.Posicion[2]/reticula)) == r.z: // sur
							prohibida = [2]int{int(math.Round(d.Posicion[0]/reticula - 0.5)), r.z}
						case d.Yaw == 0 && int(math.Round(d.Posicion[2]/reticula)) == r.z+r.d: // norte
							prohibida = [2]int{int(math.Round(d.Posicion[0]/reticula - 0.5)), r.z + r.d - 1}
						case d.Yaw != 0 && int(math.Round(d.Posicion[0]/reticula)) == r.x: // oeste
							prohibida = [2]int{r.x, int(math.Round(d.Posicion[2]/reticula - 0.5))}
						case d.Yaw != 0 && int(math.Round(d.Posicion[0]/reticula)) == r.x+r.w: // este
							prohibida = [2]int{r.x + r.w - 1, int(math.Round(d.Posicion[2]/reticula - 0.5))}
						default:
							continue // la puerta no está en las paredes de esta sala
						}
						celdaEntidad := [2]int{int(math.Floor(e.Posicion[0] / reticula)), int(math.Floor(e.Posicion[2] / reticula))}
						if celdaEntidad == prohibida {
							t.Fatalf("n=%d semilla=%d: %s en celda de paso frente a puerta de %s",
								n, semilla, e.ID, h.ID)
						}
					}
				}
			}
		}
	}
}

// Fase 6 (v7): instalación contextual — tubería SOLO en salas con bomba o
// generador, en la esquina más cercana a esa máquina y sin ramales muertos
// (bajante → codo vertical→horizontal → tramo). Una luz por sala, siempre.
func TestInstalacionesPorSala(t *testing.T) {
	for n := 1; n <= 8; n++ {
		for semilla := range 40 {
			cfg := configBase(t)
			cfg.NumHabitaciones = n
			cfg.TamanioHabitaciones = tamanioMedio
			cfg.Deterioro = 0.6
			cfg.Semilla = uint64(semilla)
			plano, err := GenerarPlano(cfg)
			if err != nil {
				t.Fatalf("n=%d semilla=%d: %v", n, semilla, err)
			}
			bbox := map[string][4]float64{}
			for _, h := range plano.Habitaciones {
				bbox[h.ID] = h.BBox
			}
			maquina := map[string]Entidad{}
			for _, e := range plano.Entidades {
				if e.Tipo != "bomba" && e.Tipo != "generador" {
					continue
				}
				if _, ok := maquina[e.Habitacion]; !ok {
					maquina[e.Habitacion] = e
				}
			}

			luces := map[string]int{}
			codos := map[string]int{}
			tramos := map[string]int{}
			bajantes := map[string]int{}
			codoPos := map[string][3]float64{}
			for _, c := range plano.Colocaciones {
				if c.Modulo != "luz" && c.Modulo != "tuberia-codo-vertical" &&
					c.Modulo != "tuberia-recta" && c.Modulo != "tuberia-vertical" {
					continue
				}
				b, ok := bbox[c.Habitacion]
				if !ok {
					t.Fatalf("instalación huérfana %s en %q", c.Modulo, c.Habitacion)
				}
				x, z := c.Posicion[0], c.Posicion[2]
				if x < b[0] || x > b[0]+b[2] || z < b[1] || z > b[1]+b[3] {
					t.Fatalf("n=%d semilla=%d: %s fuera de %s", n, semilla, c.Modulo, c.Habitacion)
				}
				switch c.Modulo {
				case "luz":
					luces[c.Habitacion]++
					if c.Posicion[1] != alturaLuz {
						t.Fatalf("luz a y=%v, want %v", c.Posicion[1], alturaLuz)
					}
				case "tuberia-codo-vertical":
					codos[c.Habitacion]++
					codoPos[c.Habitacion] = c.Posicion
					if c.Posicion[1] != alturaTuberia {
						t.Fatalf("codo a y=%v, want %v", c.Posicion[1], alturaTuberia)
					}
				case "tuberia-recta":
					tramos[c.Habitacion]++
					if c.Posicion[1] != alturaTuberia {
						t.Fatalf("tramo a y=%v, want %v", c.Posicion[1], alturaTuberia)
					}
				case "tuberia-vertical":
					bajantes[c.Habitacion]++
					if c.Posicion[1] != alturaBajante {
						t.Fatalf("bajante a y=%v, want %v", c.Posicion[1], alturaBajante)
					}
				}
			}

			for id, b := range bbox {
				if luces[id] != 1 {
					t.Fatalf("n=%d semilla=%d: sala %s con %d luces, want 1", n, semilla, id, luces[id])
				}
				m, tieneMaquina := maquina[id]
				if !tieneMaquina {
					if codos[id]+tramos[id]+bajantes[id] != 0 {
						t.Fatalf("n=%d semilla=%d: sala %s sin máquina con tubería", n, semilla, id)
					}
					continue
				}
				if codos[id] != 1 || tramos[id] != 1 || bajantes[id] != 1 {
					t.Fatalf("n=%d semilla=%d: %s incompleta (%d/%d/%d)",
						n, semilla, id, codos[id], tramos[id], bajantes[id])
				}
				// La esquina elegida debe ser la más cercana a la máquina.
				x0, z0, w, d := b[0], b[1], b[2], b[3]
				esquinas := [][2]float64{
					{x0 + margenTuberia, z0 + margenTuberia},
					{x0 + w - margenTuberia, z0 + margenTuberia},
					{x0 + margenTuberia, z0 + d - margenTuberia},
					{x0 + w - margenTuberia, z0 + d - margenTuberia},
				}
				mejor, mejorDist := 0, math.Inf(1)
				for i, e := range esquinas {
					dx, dz := m.Posicion[0]-e[0], m.Posicion[2]-e[1]
					if dist := dx*dx + dz*dz; dist < mejorDist {
						mejor, mejorDist = i, dist
					}
				}
				if codoPos[id][0] != esquinas[mejor][0] || codoPos[id][2] != esquinas[mejor][1] {
					t.Fatalf("n=%d semilla=%d: %s codo en %v, esquina esperada %v",
						n, semilla, id, codoPos[id], esquinas[mejor])
				}
			}
		}
	}
}

func esModuloArquitectura(modulo string) bool {
	switch modulo {
	case "floor", "wall-straight", "wall-door", "corner-outer":
		return true
	default:
		return false
	}
}
