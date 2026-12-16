package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara980" || corpo["porta"] != float64(9800) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.H2EntregueKg != ResultadoDemo().H2EntregueKg || len(r.Etapas) != 6 {
		t.Errorf("demo endpoint divergente: %+v", r)
	}
}

func TestSimularEndpoint(t *testing.T) {
	corpo := `{"nome":"teste","energia_renovavel_kwh":3333,"eficiencia_eletrolise":1,"eficiencia_celula_combustivel":1}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/simular", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.H2ProduzidoKg < 99.9 || r.H2ProduzidoKg > 100.1 {
		t.Errorf("kg = %v", r.H2ProduzidoKg)
	}
}

func TestSimularInvalido(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/simular", strings.NewReader(`{"energia_renovavel_kwh":-5}`))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, esperado 400", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	novoMux().ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/simular", nil))
	if rec2.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET simular: status %d, esperado 405", rec2.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"ARA 980", "Hidrogênio Verde", "Simulação rotulada", "tanque", "valvula", "eletrolisador", "/api/simular"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "http://") && !strings.Contains(pagina, "127.0.0.1") {
		t.Error("página referencia rede externa")
	}
	for _, cdn := range []string{"cdn", "googleapis", "unpkg"} {
		if strings.Contains(strings.ToLower(pagina), cdn) {
			t.Errorf("página usa CDN: %s", cdn)
		}
	}
}
