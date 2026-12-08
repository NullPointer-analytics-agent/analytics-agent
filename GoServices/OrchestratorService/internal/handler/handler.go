package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"orchestrator/internal/client"
	"orchestrator/internal/service"
	"strings"
)

type Handler struct {
	Analyzer *service.Analyzer
}

type AnalyzeRequest struct {
	Prompt string `json:"Prompt"`
}

func NewHandler(
	llm *client.LLMClient,
	checker *client.ModelCheckerClient,
) *Handler {
	return &Handler{
		Analyzer: service.NewAnalyzer(llm, checker),
	}
}

func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		1024*1024,
	)
	var request AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"invalid JSON",
			http.StatusBadRequest,
		)
		return
	}
	if strings.TrimSpace(request.Prompt) == "" {
		http.Error(
			w,
			"prompt is empty",
			http.StatusBadRequest,
		)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(
			w,
			"streaming is not supported",
			http.StatusInternalServerError,
		)
		return
	}
	w.Header().Set(
		"Content-Type",
		"text/x-ndjson; charset=utf-8",
	)
	w.Header().Set("Cache-Control", "no-cache")
	encoder := json.NewEncoder(w)
	send := func(value interface{}) error {
		if err := encoder.Encode(value); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	_, err := h.Analyzer.Analyze(
		r.Context(),
		request.Prompt,
		send,
	)
	if err != nil {
		var analysisErr *service.AnalysisError
		if errors.As(err, &analysisErr) {
			sendError(
				send,
				analysisErr.Stage,
				analysisErr.Err,
			)
		}
		return
	}
	send(map[string]string{
		"type":   "orchestrator_status",
		"status": "Finished",
	})
}

func sendError(
	send func(interface{}) error,
	stage string,
	err error,
) {
	send(map[string]string{
		"type":    "orchestrator_error",
		"stage":   stage,
		"message": err.Error(),
	})
}
