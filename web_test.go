package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", err, r)
	}
	var saude map[string]any
	_ = json.NewDecoder(r.Body).Decode(&saude)
	if saude["ok"] != true || saude["agente"] != "ara616" {
		t.Fatalf("health corpo: %v", saude)
	}
	r2, err := http.Get(srv.URL + "/api/demo")
	if err != nil || r2.StatusCode != 200 {
		t.Fatalf("demo: %v", err)
	}
	var demo struct {
		Estatisticas Estatisticas `json:"estatisticas"`
		Mensagens    []fitaJSON   `json:"mensagens"`
	}
	_ = json.NewDecoder(r2.Body).Decode(&demo)
	if demo.Estatisticas.Total != 17 || len(demo.Mensagens) != 17 {
		t.Fatalf("demo total: %+v", demo.Estatisticas)
	}
}

func TestBuscarViaAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Post(srv.URL+"/api/buscar", "application/json",
		strings.NewReader(`{"consulta":"ata orcamento"}`))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("buscar: %v", err)
	}
	var resp struct {
		Total int `json:"total"`
	}
	_ = json.NewDecoder(r.Body).Decode(&resp)
	if resp.Total != 2 {
		t.Fatalf("buscar total=%d, esperava 2", resp.Total)
	}
}

func TestPaginaTemGavetas(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("pagina: %v", err)
	}
	buf := make([]byte, 65536)
	n, _ := r.Body.Read(buf)
	pagina := string(buf[:n])
	for _, trecho := range []string{"Arquivador de Chats", "gaveta", "fita", "rotuladora"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := textoDemo(), textoDemo()
	if a != b {
		t.Fatal("demo não determinística")
	}
	for _, trecho := range []string{"mensagens: 17", "busca \"ata orcamento\": 2", "••••9876"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
	if strings.Contains(a, "ficticio-demo") {
		t.Fatal("demo vazou segredo fictício sem máscara")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Marina") {
		t.Fatal("gráfico não determinístico ou sem autores")
	}
}
