package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const portaPadrao = 17200
const versao = "1.0.0"

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML()))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1720", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, demoResult())
	})
	mux.HandleFunc("/api/score", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		var in ScoreInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1000000)).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		res, err := scoreRecovery(in)
		if err != nil {
			writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func serve(port int) error {
	fmt.Printf("ARA 1720 Recovery Score Notebook at http://127.0.0.1:%d/ (Ctrl+C to stop)\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler())
}
