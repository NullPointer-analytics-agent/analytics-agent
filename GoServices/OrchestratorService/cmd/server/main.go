package main

import (
	"encoding/json"
	"log"
	"net/http"
	"orchestrator/internal/client"
	"orchestrator/internal/config"
	"orchestrator/internal/handler"
	"time"
)

func main() {
	cfg := config.Load()
	llm := client.NewLLMClient(cfg.LLMURL)
	checker := client.NewModelCheckerClient(cfg.ModelCheckerURL)
	h := handler.NewHandler(llm, checker)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat/", h.Analyze)
	mux.HandleFunc("/health", healthHandler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Orchestrator started on :%s", cfg.Port)
	log.Fatal(server.ListenAndServe())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "orchestrator",
	})
}
