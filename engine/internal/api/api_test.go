package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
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
