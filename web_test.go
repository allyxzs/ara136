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
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara136" || corpo["porta"] != float64(1360) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaFrasco(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	html := rec.Body.String()
	if !strings.Contains(html, "Ciência para Curiosos") || !strings.Contains(html, "frasco") {
		t.Error("página sem o herói frasco")
	}
}

func TestDemoECatalogoAPI(t *testing.T) {
	for _, rota := range []string{"/api/demo", "/api/catalogo"} {
		rec := httptest.NewRecorder()
		novoMux().ServeHTTP(rec, httptest.NewRequest("GET", rota, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "feijao-e-luz") {
			t.Errorf("%s inesperado: %d", rota, rec.Code)
		}
	}
}

func TestPostAnalisar(t *testing.T) {
	corpo, _ := json.Marshal(projetoDemo())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(string(corpo)))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Total != 7 || a.QualidadeDesenho != 100 {
		t.Errorf("análise inesperada: %+v", a)
	}
}

func TestPostInvalidoE404(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar",
		strings.NewReader(`{"titulo":"x"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("esperado 404, veio %d", rec.Code)
	}
}
