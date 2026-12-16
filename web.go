package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 1360

func escreverJSON(w http.ResponseWriter, status int, corpo interface{}) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}

func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagina))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true, "agente": "ara136", "porta": porta,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		p := projetoDemo()
		a, _ := Analisar(p)
		escreverJSON(w, http.StatusOK, map[string]interface{}{
			"referencia": dataReferencia,
			"catalogo":   catalogo,
			"projeto":    p,
			"analise":    a,
		})
	})
	mux.HandleFunc("/api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]interface{}{"catalogo": catalogo})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var p Projeto
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000))
		if err := dec.Decode(&p); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		a, err := Analisar(p)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, a)
	})
	return mux
}

func servir(p int) error {
	fmt.Printf("ARA 136 Ciência para Curiosos em http://127.0.0.1:%d\n", p)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", p), novoMux())
}
