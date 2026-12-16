package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaMarquise(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"marquise", "cortina", "letreiro", "Bilheteria", "Programa da sessão", "Storyboard"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "https://") {
		t.Fatal("página referencia recurso externo")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("faltou Cache-Control: no-store")
	}
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	var dados map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados["ok"] != true || dados["agente"] != "ara844" || dados["porta"] != float64(8440) {
		t.Fatalf("health = %v", dados)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/demo = %d", rec.Code)
	}
	var dados struct {
		Roteiro       Roteiro `json:"roteiro"`
		StoryboardSVG string  `json:"storyboardSvg"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados.Roteiro.Marca != "Luar Filmes" || len(dados.Roteiro.Beats) != 6 {
		t.Fatalf("demo inesperada: %+v", dados.Roteiro)
	}
	if !strings.Contains(dados.StoryboardSVG, "<svg") {
		t.Fatal("demo sem storyboard SVG")
	}
}

func TestAPIRoteiroPost(t *testing.T) {
	corpo := `{"marca":"Café Aurora","slogan":"o dia começa aqui","genero":"produto",` +
		`"tom":"acolhedor","duracaoAlvoSeg":8,"formato":"9:16",` +
		`"paleta":["#2A1608","#E8B84B"],"elementos":["xícara fumegante","sol nascendo"]}`
	rec := pedir(t, "POST", "/api/roteiro", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/roteiro = %d: %s", rec.Code, rec.Body.String())
	}
	var dados struct {
		Roteiro Roteiro `json:"roteiro"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	r := dados.Roteiro
	if r.Marca != "Café Aurora" || r.DuracaoSeg != 8 || len(r.Beats) != 6 {
		t.Fatalf("roteiro inesperado: %+v", r)
	}
	if !strings.Contains(r.Beats[0].Visual, "xícara fumegante") {
		t.Fatalf("elemento não entrou no gancho: %s", r.Beats[0].Visual)
	}
	// inválidos: JSON quebrado, sem marca, método errado, rota desconhecida
	if rec := pedir(t, "POST", "/api/roteiro", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado = %d", rec.Code)
	}
	if rec := pedir(t, "POST", "/api/roteiro", `{"genero":"cinema"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("sem marca = %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/roteiro", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/roteiro = %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida = %d", rec.Code)
	}
}

func TestAPIStoryboardSVG(t *testing.T) {
	rec := pedir(t, "GET", "/api/storyboard.svg", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/storyboard.svg = %d", rec.Code)
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("content-type = %s", rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "Luar Filmes") {
		t.Fatal("storyboard sem a marca da demo")
	}
}
