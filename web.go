package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor da marquise: escuta SÓ em 127.0.0.1, sem log de acesso,
// Cache-Control: no-store. Nenhum pedido sai da máquina.

func novoMux() http.Handler { return novoMuxPorta(8440) }

func novoMuxPorta(porta int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w, "GET")
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara844", "porta": porta,
			"nome": "Vinhetas & Aberturas", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/roteiro", apiRoteiro)
	mux.HandleFunc("/api/storyboard.svg", apiStoryboardDemo)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMuxPorta(porta),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 844 — marquise acesa em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga o letreiro)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func metodoNaoPermitido(w http.ResponseWriter, permitido string) {
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta marquise")
		return
	}
	if r.Method != http.MethodGet {
		metodoNaoPermitido(w, "GET")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoNaoPermitido(w, "GET")
		return
	}
	roteiro, err := GerarRoteiro(PedidoDemo())
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"pedido": PedidoDemo(), "roteiro": roteiro,
		"storyboardSvg": StoryboardSVG(roteiro),
	})
}

// POST /api/roteiro — corpo: pedido JSON; resposta: roteiro + storyboard.
func apiRoteiro(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		metodoNaoPermitido(w, "POST")
		return
	}
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "não consegui ler o pedido")
		return
	}
	var p Pedido
	if err := json.Unmarshal(corpo, &p); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	roteiro, err := GerarRoteiro(p)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"roteiro": roteiro, "storyboardSvg": StoryboardSVG(roteiro),
	})
}

func apiStoryboardDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoNaoPermitido(w, "GET")
		return
	}
	roteiro, _ := GerarRoteiro(PedidoDemo())
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	_, _ = w.Write([]byte(StoryboardSVG(roteiro)))
}
