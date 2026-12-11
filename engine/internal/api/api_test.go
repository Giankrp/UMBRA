package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/Giankrp/umbra/engine/internal/generator"
)

func TestSalud(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatalf("GET /api/health: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("estado HTTP: got %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}

	cuerpo, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("leyendo el cuerpo: %v", err)
	}
	if got := strings.TrimSpace(string(cuerpo)); got != `{"status":"ok"}` {
		t.Errorf("cuerpo: got %q, want {\"status\":\"ok\"}", got)
	}
}

func TestSaludRechazaMetodosDistintosDeGET(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/health", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST /api/health: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("estado HTTP: got %d, want 405", resp.StatusCode)
	}
}

// --- POST /api/world/generate (micro-pasos 3-4: límite + validación + plano derivado) ---

func TestGenerarPlano(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
		strings.NewReader(`{"semilla":12345,"numHabitaciones":1,"tamanioHabitaciones":"pequeno","deterioro":0.65}`))
	if err != nil {
		t.Fatalf("POST /api/world/generate: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		cuerpo, _ := io.ReadAll(resp.Body)
		t.Fatalf("estado HTTP: got %d, want 200 — cuerpo: %s", resp.StatusCode, cuerpo)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}

	var plano generator.Plano
	if err := json.NewDecoder(resp.Body).Decode(&plano); err != nil {
		t.Fatalf("decodificando el plano: %v", err)
	}

	if plano.VersionGenerador != generator.Version {
		t.Errorf("versionGenerador: got %q, want %q", plano.VersionGenerador, generator.Version)
	}
	// Fórmula de derivación sobre la bbox real (h1 = sala-de-maquinas: perfil
	// con máquina obligada → suelo mínimo 2×2; el detalle geométrico fino se
	// prueba a fondo en el paquete generator).
	if len(plano.Habitaciones) != 1 {
		t.Fatalf("habitaciones: got %+v, want 1", plano.Habitaciones)
	}
	cW := int(plano.Habitaciones[0].BBox[2] / 4)
	cD := int(plano.Habitaciones[0].BBox[3] / 4)
	arquitectura := 0
	for _, c := range plano.Colocaciones {
		switch c.Modulo {
		case "floor", "wall-straight", "wall-door", "corner-outer":
			arquitectura++
		}
	}
	if esperado := cW*cD + 2*(cW+cD) + 4; arquitectura != esperado {
		t.Errorf("colocaciones de arquitectura: got %d, want %d (%dx%d celdas)", arquitectura, esperado, cW, cD)
	}
	if cW < 2 || cD < 2 {
		t.Errorf("sala de máquinas con máquina obligada en %dx%d celdas — el suelo 2×2 falló", cW, cD)
	}
	if len(plano.Entidades) < 1 {
		t.Errorf("sala-de-maquinas sin generador: %+v", plano.Entidades)
	}
	if plano.Entidades == nil {
		t.Error("entidades debe ser lista vacía (no nil) para que el JSON sea []")
	}
	// La config devuelta debe venir NORMALIZADA (defaults aplicados, no los
	// huecos del request): esto es el contrato de docs/API.md.
	if plano.Config.TipoInstalacion != "industrial" {
		t.Errorf("default tipoInstalacion no aplicado: %+v", plano.Config)
	}
	if plano.Config.NumHabitaciones != 1 || plano.Config.Deterioro != 0.65 || plano.Config.Semilla != 12345 {
		t.Errorf("config no devuelta normalizada: %+v", plano.Config)
	}
}

// Dos llamadas con la misma semilla deben devolver el MISMO plano literal:
// el contrato de reproducibilidad cruza el límite HTTP, no solo el paquete.
func TestGenerarReproduciblePorHTTP(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	cuerpo := `{"semilla":4242,"numHabitaciones":1,"tamanioHabitaciones":"grande","deterioro":0.5}`
	uno := postGenerar(t, srv.URL, cuerpo)
	dos := postGenerar(t, srv.URL, cuerpo)
	if !reflect.DeepEqual(uno, dos) {
		t.Error("misma semilla vía HTTP produjo planos distintos")
	}
}

func postGenerar(t *testing.T, url, cuerpo string) generator.Plano {
	t.Helper()
	resp, err := http.Post(url+"/api/world/generate", "application/json", strings.NewReader(cuerpo))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("estado HTTP: got %d, want 200", resp.StatusCode)
	}
	var plano generator.Plano
	if err := json.NewDecoder(resp.Body).Decode(&plano); err != nil {
		t.Fatalf("decodificando el plano: %v", err)
	}
	return plano
}

func TestGenerarRechazaConfigInvalidaConCampo(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
		strings.NewReader(`{"semilla":1,"numHabitaciones":3,"deterioro":2}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("estado HTTP: got %d, want 400", resp.StatusCode)
	}

	var cuerpo respuestaError
	if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
		t.Fatalf("decodificando el error: %v", err)
	}
	if cuerpo.Error.Code != "CONFIG_INVALIDA" {
		t.Errorf("code: got %q, want CONFIG_INVALIDA", cuerpo.Error.Code)
	}
	if cuerpo.Error.Campo != "deterioro" {
		t.Errorf("campo: got %q, want deterioro", cuerpo.Error.Campo)
	}
	if cuerpo.Error.Message == "" {
		t.Error("el error debe traer mensaje legible")
	}
}

// La semilla es obligatoria aunque su valor 0 sea legal: el límite debe
// distinguir "clave ausente" de "semilla cero".
func TestGenerarRechazaSemillaAusente(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
		strings.NewReader(`{"numHabitaciones":1}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("estado HTTP: got %d, want 400", resp.StatusCode)
	}
	var cuerpo respuestaError
	if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
		t.Fatalf("decodificando el error: %v", err)
	}
	if cuerpo.Error.Code != "CONFIG_INVALIDA" {
		t.Errorf("code: got %q, want CONFIG_INVALIDA", cuerpo.Error.Code)
	}
	if cuerpo.Error.Campo != "semilla" {
		t.Errorf("campo: got %q, want semilla", cuerpo.Error.Campo)
	}
}

func TestGenerarAceptaSemillaCero(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	plano := postGenerar(t, srv.URL, `{"semilla":0,"numHabitaciones":1}`)
	if plano.Config.Semilla != 0 {
		t.Errorf("semilla: got %d, want 0", plano.Config.Semilla)
	}
}

func TestGenerarRechazaTipoIncorrectoConCampo(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
		strings.NewReader(`{"semilla":"no-es-un-entero","numHabitaciones":1}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("estado HTTP: got %d, want 400", resp.StatusCode)
	}
	var cuerpo respuestaError
	if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
		t.Fatalf("decodificando el error: %v", err)
	}
	if cuerpo.Error.Code != "CONFIG_INVALIDA" || cuerpo.Error.Campo != "semilla" {
		t.Errorf("error: got %+v, want CONFIG_INVALIDA con campo semilla", cuerpo.Error)
	}
	if !strings.Contains(cuerpo.Error.Message, "tipo inválido") {
		t.Errorf("mensaje poco descriptivo: %q", cuerpo.Error.Message)
	}
}

func TestGenerarRechazaCuerpoRotoYCamposDesconocidos(t *testing.T) {
	casos := map[string]string{
		"cuerpo truncado":  `{`,
		"campo fantasma":   `{"semilla":1,"numHabitaciones":3,"patata":true}`,
		"sin body":         ``,
		"semilla negativa": `{"semilla":-1,"numHabitaciones":3}`,
	}
	for nombre, cuerpoJSON := range casos {
		t.Run(nombre, func(t *testing.T) {
			srv := httptest.NewServer(New())
			defer srv.Close()

			resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
				strings.NewReader(cuerpoJSON))
			if err != nil {
				t.Fatalf("POST: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("estado HTTP: got %d, want 400", resp.StatusCode)
			}
			var cuerpo respuestaError
			if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
				t.Fatalf("decodificando el error: %v", err)
			}
			if cuerpo.Error.Code != "CONFIG_INVALIDA" {
				t.Errorf("code: got %q, want CONFIG_INVALIDA", cuerpo.Error.Code)
			}
		})
	}
}

func TestGenerarRechazaGet(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/world/generate")
	if err != nil {
		t.Fatalf("GET /api/world/generate: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("estado HTTP: got %d, want 405", resp.StatusCode)
	}
}

// --- GET /api/world: el mundo activo (Fase 4, micro-paso 2) ---

func TestGetWorldSinMundo(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/world")
	if err != nil {
		t.Fatalf("GET /api/world: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("estado HTTP: got %d, want 404", resp.StatusCode)
	}
	var cuerpo respuestaError
	if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
		t.Fatalf("decodificando el error: %v", err)
	}
	if cuerpo.Error.Code != "SIN_MUNDO" {
		t.Errorf("code: got %q, want SIN_MUNDO", cuerpo.Error.Code)
	}
}

func TestGenerarLuegoGetCoherente(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	plano := postGenerar(t, srv.URL, `{"numHabitaciones":3,"semilla":77,"inundacionInicial":0.3,"humedad":0.25}`)

	resp, err := http.Get(srv.URL + "/api/world")
	if err != nil {
		t.Fatalf("GET /api/world: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("estado HTTP: got %d, want 200", resp.StatusCode)
	}

	var mundo respuestaMundo
	if err := json.NewDecoder(resp.Body).Decode(&mundo); err != nil {
		t.Fatalf("decodificando el mundo: %v", err)
	}
	if mundo.TiempoSimulado != 0 {
		t.Errorf("tiempoSimulado: got %d, want 0 (sin tick todavía)", mundo.TiempoSimulado)
	}
	if len(mundo.Salas) != len(plano.Habitaciones) {
		t.Fatalf("salas: got %d, want %d", len(mundo.Salas), len(plano.Habitaciones))
	}
	if len(mundo.Maquinas) != len(plano.Entidades) {
		t.Fatalf("máquinas: got %d, want %d", len(mundo.Maquinas), len(plano.Entidades))
	}
	// Agua inicial = inundacionInicial solo en salas con fuga; el resto nace seco.
	conFuga := map[string]bool{}
	for _, e := range plano.Entidades {
		if e.Tipo == "fuga" {
			conFuga[e.Habitacion] = true
		}
	}
	for _, s := range mundo.Salas {
		aguaEsperada := 0.0
		if conFuga[s.ID] {
			aguaEsperada = 0.3
		}
		if s.NivelAgua != aguaEsperada {
			t.Errorf("sala %s: nivelAgua %v, want %v", s.ID, s.NivelAgua, aguaEsperada)
		}
		if s.Humedad != 0.25 {
			t.Errorf("sala %s: humedad %v, want 0.25", s.ID, s.Humedad)
		}
		for _, ma := range mundo.Maquinas {
			if ma.Sala != s.ID {
				continue
			}
			estadoEsperado := "apagada"
			if ma.Tipo == "fuga" {
				estadoEsperado = "encendida"
			}
			if ma.Estado != estadoEsperado {
				t.Errorf("máquina %s (%s): estado %q, want %q", ma.ID, ma.Tipo, ma.Estado, estadoEsperado)
			}
		}
	}
}

// La respuesta debe ser idéntica entre llamadas (los maps internos no pueden
// filtrar su orden aleatorio al contrato).
func TestGetWorldOrdenEstable(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()
	postGenerar(t, srv.URL, `{"numHabitaciones":6,"semilla":9}`)

	primera := getMundo(t, srv.URL)
	segunda := getMundo(t, srv.URL)
	if !reflect.DeepEqual(primera, segunda) {
		t.Error("dos GET /api/world del mismo mundo difieren (orden de maps filtrado al contrato)")
	}
}

// Dos generate concurrentes no corrompen: todos los 200, y el mundo final es
// exactamente el de una de las semillas (nunca una mezcla). Ejecutar con
// `go test -race` en verificaciones fuertes.
func TestGeneratesConcurrentesNoCorrompen(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	const n = 8
	var wg sync.WaitGroup
	estados := make(chan *int, n)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(semilla int) {
			defer wg.Done()
			resp, err := http.Post(srv.URL+"/api/world/generate", "application/json",
				strings.NewReader(fmt.Sprintf(`{"numHabitaciones":4,"semilla":%d}`, semilla)))
			if err != nil {
				estados <- nil
				return
			}
			defer func() { _ = resp.Body.Close() }()
			code := resp.StatusCode
			estados <- &code
		}(i)
	}
	wg.Wait()
	close(estados)
	for e := range estados {
		if e == nil || *e != http.StatusOK {
			t.Fatalf("un generate concurrente no devolvió 200: %v", e)
		}
	}

	mundo := getMundo(t, srv.URL)
	if len(mundo.Salas) != 4 {
		t.Fatalf("mundo final con %d salas, se esperaban 4", len(mundo.Salas))
	}
	ids := map[string]bool{}
	for _, s := range mundo.Salas {
		ids[s.ID] = true
	}
	for _, ma := range mundo.Maquinas {
		if !ids[ma.Sala] {
			t.Fatalf("máquina %s referencia sala inexistente %q en el mundo final", ma.ID, ma.Sala)
		}
	}
}

func getMundo(t *testing.T, url string) respuestaMundo {
	t.Helper()
	resp, err := http.Get(url + "/api/world")
	if err != nil {
		t.Fatalf("GET /api/world: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var mundo respuestaMundo
	if err := json.NewDecoder(resp.Body).Decode(&mundo); err != nil {
		t.Fatalf("decodificando el mundo: %v", err)
	}
	return mundo
}

// --- POST /api/world/tick y POST /api/entities/{id}/action (Fase 4, paso 3) ---

func post(t *testing.T, url, cuerpo string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(cuerpo))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	var v map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&v)
	return resp.StatusCode, v
}

func codigoError(v map[string]any) string {
	e, _ := v["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func TestTickSinMundoYConMundo(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	if code, v := post(t, srv.URL+"/api/world/tick", `{"segundos":10}`); code != 404 || codigoError(v) != "SIN_MUNDO" {
		t.Fatalf("tick sin mundo: %d %v", code, v)
	}

	postGenerar(t, srv.URL, `{"numHabitaciones":2,"semilla":5}`)
	code, v := post(t, srv.URL+"/api/world/tick", `{"segundos":10}`)
	if code != 200 {
		t.Fatalf("tick válido: %d %v", code, v)
	}
	if tiempo, _ := v["tiempoSimulado"].(float64); tiempo != 10 {
		t.Errorf("tiempoSimulado: %v, want 10", v["tiempoSimulado"])
	}
	// Regla v0.1: el agua sube SOLO en las salas con una fuga (semilla 5 dos
	// salas: la garantía puso una). El resto permanece exactamente en 0.
	salas, _ := v["salas"].([]any)
	maquinas, _ := v["maquinas"].([]any)
	conFuga := map[string]bool{}
	for _, mq := range maquinas {
		if mm, _ := mq.(map[string]any); mm["tipo"] == "fuga" {
			conFuga[mm["sala"].(string)] = true
		}
	}
	if len(conFuga) == 0 {
		t.Fatal("mundo sin ninguna fuga — la garantía del generador falló")
	}
	for _, s := range salas {
		sm, _ := s.(map[string]any)
		nivel, _ := sm["nivelAgua"].(float64)
		id, _ := sm["id"].(string)
		if conFuga[id] && nivel <= 0 {
			t.Errorf("sala con fuga %v: agua %v tras 10 s, want > 0", id, nivel)
		}
		if !conFuga[id] && nivel != 0 {
			t.Errorf("sala sin fuga %v: agua %v, want 0", id, nivel)
		}
	}
}

func TestTickValidaSegundos(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()
	postGenerar(t, srv.URL, `{"numHabitaciones":1,"semilla":5}`)

	for _, cuerpo := range []string{`{"segundos":0}`, `{"segundos":-3}`, `{"segundos":301}`, `{}`} {
		if code, v := post(t, srv.URL+"/api/world/tick", cuerpo); code != 400 || codigoError(v) != "TIEMPO_INVALIDO" {
			t.Errorf("tick %s: got %d %v", cuerpo, code, v)
		}
	}
}

func TestAccionEntidadYDesague(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()
	// seed 2026 con 4 salas (verificado contra el generador v1): generador e1
	// en h1, fuga e4 en h2, bombas e6/e7 en h4 → solo h2 gana agua; h4 drena
	// solo si ADEMÁS hay corriente.
	postGenerar(t, srv.URL, `{"numHabitaciones":4,"semilla":2026}`)

	mundo := getMundo(t, srv.URL)
	var bomba, generador, fuga maquinaVista
	for _, mq := range mundo.Maquinas {
		switch mq.Tipo {
		case "bomba":
			if bomba.ID == "" {
				bomba = mq
			}
		case "generador":
			if generador.ID == "" {
				generador = mq
			}
		case "fuga":
			fuga = mq
		}
	}
	if bomba.ID == "" || generador.ID == "" || fuga.ID == "" {
		t.Fatalf("seed 2026 sin trío bomba/generador/fuga: %v %v %v", bomba, generador, fuga)
	}
	if mundo.Corriente {
		t.Fatal("corriente con todos los generadores apagados")
	}

	// Acciones inválidas / inexistentes / no operables.
	if code, v := post(t, srv.URL+"/api/entities/no-existe/action", `{"accion":"encender"}`); code != 404 || codigoError(v) != "ENTIDAD_NO_ENCONTRADA" {
		t.Errorf("entidad inexistente: %d %v", code, v)
	}
	if code, v := post(t, srv.URL+"/api/entities/"+bomba.ID+"/action", `{"accion":"volar"}`); code != 400 || codigoError(v) != "ACCION_INVALIDA" {
		t.Errorf("acción inválida: %d %v", code, v)
	}
	if code, v := post(t, srv.URL+"/api/entities/"+fuga.ID+"/action", `{"accion":"encender"}`); code != 409 || codigoError(v) != "ACCION_NO_PERMITIDA" {
		t.Errorf("encender una fuga: %d %v, want 409 ACCION_NO_PERMITIDA", code, v)
	}

	// v2 (Opción 2): la sala de bombeo SIEMPRE tiene su fuga; puede haber
	// más (decorativas). Solo las salas con fuga suben; el resto permanece
	// exactamente en 0.
	post(t, srv.URL+"/api/world/tick", `{"segundos":30}`)
	conFuga := map[string]bool{}
	for _, mq := range getMundo(t, srv.URL).Maquinas {
		if mq.Tipo == "fuga" {
			conFuga[mq.Sala] = true
		}
	}
	if !conFuga[bomba.Sala] {
		t.Fatalf("v2: la sala de bombeo %s debería tener su fuga propia", bomba.Sala)
	}
	niveles := map[string]float64{}
	for _, s := range getMundo(t, srv.URL).Salas {
		niveles[s.ID] = s.NivelAgua
	}
	for id, v := range niveles {
		if conFuga[id] && v <= 0 {
			t.Errorf("sala con fuga %s no subió: %v", id, v)
		}
		if !conFuga[id] && v != 0 {
			t.Errorf("sala %s sin fuga ganó agua: %v", id, v)
		}
	}

	// Bomba encendida SIN corriente: no drena (su sala con fuga sigue subiendo).
	if code, v := post(t, srv.URL+"/api/entities/"+bomba.ID+"/action", `{"accion":"encender"}`); code != 200 {
		t.Fatalf("encender bomba: %d %v", code, v)
	}
	post(t, srv.URL+"/api/world/tick", `{"segundos":30}`)
	if got := getMundo(t, srv.URL); got.Corriente {
		t.Error("corriente solo con la bomba encendida")
	} else {
		for _, s := range got.Salas {
			if conFuga[s.ID] && s.NivelAgua <= niveles[s.ID] {
				t.Errorf("bomba sin corriente drenó la sala con fuga %s: %v → %v", s.ID, niveles[s.ID], s.NivelAgua)
			}
		}
	}

	// Generador encendido → corriente en la vista → la bomba drena SU sala
	// (v2: la bomba vive justo donde está su fuga — el ciclo dramático
	// completo visible por HTTP: subir → red on → bajar).
	if code, v := post(t, srv.URL+"/api/entities/"+generador.ID+"/action", `{"accion":"encender"}`); code != 200 {
		t.Fatalf("encender generador: %d %v", code, v)
	}
	if !getMundo(t, srv.URL).Corriente {
		t.Fatal("generador encendido y la vista sigue sin corriente")
	}
	post(t, srv.URL+"/api/world/tick", `{"segundos":60}`)
	crecido := getMundo(t, srv.URL)
	salaBomba := -1.0
	for _, s := range crecido.Salas {
		if s.ID == bomba.Sala {
			salaBomba = s.NivelAgua
		}
	}
	if salaBomba >= niveles[bomba.Sala] {
		t.Errorf("bomba con corriente no drenó su sala: %v → %v", niveles[bomba.Sala], salaBomba)
	}
	for _, s := range crecido.Salas {
		if s.ID != bomba.Sala && conFuga[s.ID] && s.NivelAgua <= niveles[s.ID] && niveles[s.ID] < 1.0 {
			t.Errorf("la sala con fuga %s dejó de crecer: %v → %v", s.ID, niveles[s.ID], s.NivelAgua)
		}
		if !conFuga[s.ID] && s.NivelAgua != 0 {
			t.Errorf("sala %s sin fuga se humedeció con la red en marcha: %v", s.ID, s.NivelAgua)
		}
	}

	// APAGAR de nuevo (idempotencia y estado visible).
	if code, v := post(t, srv.URL+"/api/entities/"+bomba.ID+"/action", `{"accion":"apagar"}`); code != 200 {
		t.Fatalf("apagar: %d %v", code, v)
	}
	for _, mq := range getMundo(t, srv.URL).Maquinas {
		if mq.ID == bomba.ID && mq.Estado != "apagada" {
			t.Errorf("estado tras apagar: %q", mq.Estado)
		}
	}
}

// Dos servidores con la misma secuencia de operaciones terminan en el mismo
// estado exacto — la reproducibilidad cruza el tick y las acciones también.
func TestReproduccionConSimulacion(t *testing.T) {
	secuencia := func() respuestaMundo {
		srv := httptest.NewServer(New())
		defer srv.Close()
		postGenerar(t, srv.URL, `{"numHabitaciones":4,"semilla":2026}`)
		post(t, srv.URL+"/api/world/tick", `{"segundos":45}`)
		mundo := getMundo(t, srv.URL)
		for _, mq := range mundo.Maquinas {
			if mq.Tipo == "bomba" {
				post(t, srv.URL+"/api/entities/"+mq.ID+"/action", `{"accion":"encender"}`)
			}
		}
		post(t, srv.URL+"/api/world/tick", `{"segundos":90}`)
		return getMundo(t, srv.URL)
	}
	a, b := secuencia(), secuencia()
	if !reflect.DeepEqual(a, b) {
		t.Error("dos mundos con la misma semilla y operación divergieron")
	}
}

// Los acontecimientos viajan en la vista: array vacío al nacer (nunca null),
// uno solo por anegación y el de la acción del usuario.
func TestAcontecimientosEnVista(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()
	postGenerar(t, srv.URL, `{"numHabitaciones":2,"semilla":3}`)

	mundo := getMundo(t, srv.URL)
	if mundo.Acontecimientos == nil || len(mundo.Acontecimientos) != 0 {
		t.Fatalf("historial inicial: %#v, want lista vacía no-nil", mundo.Acontecimientos)
	}

	// 300 s: SOLO las salas con fuga se anegan → exactamente un aviso por
	// cada una; las salas sin fuga no se mojan y no generan nada. (v3: con
	// n=2 h2 es sala de bombas forzada → tiene fuga estructural segura; h1
	// puede tenerla o no según el azar decorativo.)
	conFuga := map[string]bool{}
	for _, mq := range mundo.Maquinas {
		if mq.Tipo == "fuga" {
			conFuga[mq.Sala] = true
		}
	}
	post(t, srv.URL+"/api/world/tick", `{"segundos":300}`)
	mundo = getMundo(t, srv.URL)
	anegadas := 0
	for _, a := range mundo.Acontecimientos {
		if a.Codigo == "sala-anegada" {
			anegadas++
		}
	}
	if anegadas != len(conFuga) {
		t.Fatalf("avisos de anegación: %d, want %d (uno por sala con fuga): %v", anegadas, len(conFuga), mundo.Acontecimientos)
	}
	for _, s := range mundo.Salas {
		if !conFuga[s.ID] && s.NivelAgua != 0 {
			t.Errorf("sala sin fuga %s con agua %v", s.ID, s.NivelAgua)
		}
	}

	// tick extra sin transición: no repite.
	post(t, srv.URL+"/api/world/tick", `{"segundos":60}`)
	if got := len(getMundo(t, srv.URL).Acontecimientos); got != len(conFuga) {
		t.Errorf("historial tras tick sin transición: %d, want %d", got, len(conFuga))
	}

	// Acción sobre la primera máquina → un evento más.
	accionable := mundo.Maquinas[0]
	for _, mq := range mundo.Maquinas {
		if mq.Tipo == "bomba" || mq.Tipo == "generador" {
			accionable = mq
			break
		}
	}
	post(t, srv.URL+"/api/entities/"+accionable.ID+"/action", `{"accion":"encender"}`)
	final := getMundo(t, srv.URL)
	want := len(conFuga) + 1
	if len(final.Acontecimientos) != want {
		t.Fatalf("historial tras acción: %d, want %d: %v", len(final.Acontecimientos), want, final.Acontecimientos)
	}
	if ultimo := final.Acontecimientos[len(final.Acontecimientos)-1]; ultimo.Codigo != "maquina-encendida" || ultimo.Maquina != accionable.ID {
		t.Errorf("evento de acción: %+v", ultimo)
	}
}

func TestResetSinMundoYConMundo(t *testing.T) {
	srv := httptest.NewServer(New())
	defer srv.Close()

	if code, v := post(t, srv.URL+"/api/world/reset", ""); code != http.StatusNotFound || codigoError(v) != "SIN_MUNDO" {
		t.Fatalf("reset sin mundo: got %d %v, want 404 SIN_MUNDO", code, v)
	}

	postGenerar(t, srv.URL, `{"numHabitaciones":3,"semilla":42,"deterioro":0.8,"edad":50,"humedad":0.2,"inundacionInicial":0.1}`)
	inicial := getMundo(t, srv.URL)

	for _, mq := range inicial.Maquinas {
		if mq.Tipo == "generador" || mq.Tipo == "bomba" {
			post(t, srv.URL+"/api/entities/"+mq.ID+"/action", `{"accion":"encender"}`)
		}
	}
	post(t, srv.URL+"/api/world/tick", `{"segundos":120}`)
	mutado := getMundo(t, srv.URL)
	if mutado.TiempoSimulado == 0 || len(mutado.Acontecimientos) == 0 {
		t.Fatalf("el mundo debería haber avanzado antes del reset: %+v", mutado)
	}

	resp, err := http.Post(srv.URL+"/api/world/reset", "application/json", strings.NewReader(""))
	if err != nil {
		t.Fatalf("POST /api/world/reset: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reset status: got %d, want 200", resp.StatusCode)
	}
	var reiniciado respuestaMundo
	if err := json.NewDecoder(resp.Body).Decode(&reiniciado); err != nil {
		t.Fatalf("decodificando reset: %v", err)
	}
	if !reflect.DeepEqual(reiniciado, inicial) {
		t.Errorf("reset no restauró exactamente el estado inicial:\ngot:  %+v\nwant: %+v", reiniciado, inicial)
	}
}
