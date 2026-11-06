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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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
	// pequeno = 1 celda → exactamente 1 suelo + 4 muros + 4 postes (fórmula
	// derivada; el detalle geométrico se prueba a fondo en el paquete).
	if len(plano.Colocaciones) != 9 {
		t.Errorf("colocaciones: got %d, want 9", len(plano.Colocaciones))
	}
	if len(plano.Habitaciones) != 1 || plano.Habitaciones[0].BBox != [4]float64{0, 0, 4, 4} {
		t.Errorf("habitaciones: got %+v, want [h1 bbox 0,0,4,4]", plano.Habitaciones)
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
	defer resp.Body.Close()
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
	defer resp.Body.Close()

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
			defer resp.Body.Close()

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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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

	plano := postGenerar(t, srv.URL, `{"numHabitaciones":3,"semilla":77,"inundacionInicial":0.3}`)

	resp, err := http.Get(srv.URL + "/api/world")
	if err != nil {
		t.Fatalf("GET /api/world: %v", err)
	}
	defer resp.Body.Close()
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
	// Agua inicial = inundacionInicial de la config con la que se generó.
	for _, s := range mundo.Salas {
		if s.NivelAgua != 0.3 {
			t.Errorf("sala %s: nivelAgua %v, want 0.3", s.ID, s.NivelAgua)
		}
		for _, ma := range mundo.Maquinas {
			if ma.Sala == s.ID && ma.Estado != "apagada" {
				t.Errorf("máquina %s: estado %q, want apagada", ma.ID, ma.Estado)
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
			defer resp.Body.Close()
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
	defer resp.Body.Close()
	var mundo respuestaMundo
	if err := json.NewDecoder(resp.Body).Decode(&mundo); err != nil {
		t.Fatalf("decodificando el mundo: %v", err)
	}
	return mundo
}
