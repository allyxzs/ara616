package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const endereco = "127.0.0.1:6160"

type pedidoBusca struct {
	Texto    string `json:"texto"`
	Consulta string `json:"consulta"`
	Autor    string `json:"autor"`
	SoMidia  bool   `json:"so_midia"`
}

type fitaJSON struct {
	Quando  string   `json:"quando"`
	Autor   string   `json:"autor"`
	Texto   string   `json:"texto"`
	Sistema bool     `json:"sistema"`
	Midia   bool     `json:"midia"`
	Links   []string `json:"links,omitempty"`
	Hash    string   `json:"hash"`
}

func fitas(msgs []Mensagem) []fitaJSON {
	saida := make([]fitaJSON, 0, len(msgs))
	for _, m := range msgs {
		texto, _ := MascararSegredos(m.Texto)
		saida = append(saida, fitaJSON{m.Quando.Format("02/01/2006 15:04"), m.Autor, texto, m.Sistema, m.Midia, m.Links, m.Hash})
	}
	return saida
}

func responderJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

// novoMux monta as rotas locais: UI de gavetas, health e API JSON do domínio.
func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, map[string]any{"ok": true, "agente": "ara616", "versao": versao})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		msgs := mensagensDemo()
		responderJSON(w, map[string]any{
			"rotulo":       "conversa fictícia local (simulação, sem conexão viva)",
			"estatisticas": CalcularEstatisticas(msgs),
			"mensagens":    fitas(msgs),
		})
	})
	mux.HandleFunc("POST /api/buscar", func(w http.ResponseWriter, r *http.Request) {
		var p pedidoBusca
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&p); err != nil {
			http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
			return
		}
		texto := p.Texto
		if texto == "" {
			texto = conversaDemo
		}
		achadas := Buscar(ParseConversa(texto), p.Consulta, p.Autor, p.SoMidia)
		responderJSON(w, map[string]any{"total": len(achadas), "mensagens": fitas(achadas)})
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		var p pedidoBusca
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&p); err != nil {
			http.Error(w, `{"erro":"JSON inválido"}`, http.StatusBadRequest)
			return
		}
		msgs := ParseConversa(p.Texto)
		responderJSON(w, map[string]any{
			"estatisticas": CalcularEstatisticas(msgs),
			"mensagens":    fitas(msgs),
		})
	})
	return mux
}

func servir() error {
	fmt.Println("ARA 616 — Arquivador de Chats em http://" + endereco + " (só localhost, Ctrl+C para parar)")
	return http.ListenAndServe(endereco, novoMux())
}
