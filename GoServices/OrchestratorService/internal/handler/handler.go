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
	Refiner  service.TextRefiner
}

type AnalyzeRequest struct {
	Prompt       string `json:"Prompt"`
	PreviousText string `json:"PreviousText"`
	AutoCorrect  bool   `json:"AutoCorrect"`
}

type AnalysisFrame struct {
	Type         string          `json:"type"`
	Text         string          `json:"text"`
	Model        json.RawMessage `json:"model"`
	Verification json.RawMessage `json:"verification"`
	Explanation  json.RawMessage `json:"explanation"`
	Verified     bool            `json:"verified"`
	Corrected    bool            `json:"corrected"`
}

func NewHandler(llm *client.LLMClient, checker *client.ModelCheckerClient) *Handler {
	return &Handler{
		Analyzer: service.NewAnalyzer(llm, checker),
		Refiner:  llm,
	}
}

func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	var request AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(request.Prompt) == "" {
		http.Error(w, "prompt is empty", http.StatusBadRequest)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	encoder := json.NewEncoder(w)
	send := func(value interface{}) error {
		if err := encoder.Encode(value); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	if request.AutoCorrect {
		result, err := h.Analyzer.AnalyzeWithRefinement(
			r.Context(),
			request.Prompt,
			request.PreviousText,
			h.Refiner,
			send,
		)
		if err != nil {
			handleError(send, err)
			return
		}
		final := result.Original
		corrected := false
		if result.Corrected != nil {
			final = result.Corrected
			corrected = true
		}
		if err := send(AnalysisFrame{
			Type:         "analysis_result",
			Text:         final.Text,
			Model:        final.Model,
			Verification: final.Verification,
			Explanation:  final.Explanation,
			Verified:     result.Verified,
			Corrected:    corrected,
		}); err != nil {
			return
		}
	} else {
		prompt := request.Prompt
		if strings.TrimSpace(request.PreviousText) != "" {
			if err := send(map[string]string{
				"type":   "orchestrator_status",
				"status": "LLMRefiningText",
			}); err != nil {
				return
			}
			refined, err := h.Refiner.Refine(r.Context(), request.PreviousText, prompt)
			if err != nil {
				sendError(send, "refinement", err)
				return
			}
			prompt = refined
		}
		_, err := h.Analyzer.Analyze(r.Context(), prompt, send)
		if err != nil {
			handleError(send, err)
			return
		}
	}
	send(map[string]string{
		"type":   "orchestrator_status",
		"status": "Finished",
	})
}

func handleError(send service.FrameSender, err error) {
	var analysisErr *service.AnalysisError
	if errors.As(err, &analysisErr) {
		sendError(send, analysisErr.Stage, analysisErr.Err)
	}
}

func sendError(send func(interface{}) error, stage string, err error) {
	send(map[string]string{
		"type":    "orchestrator_error",
		"stage":   stage,
		"message": err.Error(),
	})
}
