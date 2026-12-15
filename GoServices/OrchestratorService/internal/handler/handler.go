package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"orchestrator/internal/client"
	"strings"
)

type Handler struct {
	LLM          *client.LLMClient
	ModelChecker *client.ModelCheckerClient
}

type AnalyzeRequest struct {
	Prompt string `json:"Prompt"`
}

func NewHandler(llm *client.LLMClient, checker *client.ModelCheckerClient) *Handler {
	return &Handler{
		LLM:          llm,
		ModelChecker: checker,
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

	model, err := h.LLM.Generate(r.Context(), request.Prompt, func(frame json.RawMessage) error {
		return send(frame)
	})
	if err != nil {
		sendError(send, "llm", err)
		return
	}

	if err := send(map[string]string{
		"type":   "orchestrator_status",
		"status": "ModelCheckerWorking",
	}); err != nil {
		return
	}

	result, err := h.ModelChecker.Check(r.Context(), model)
	if err != nil {
		sendError(send, "model_checker", err)
		return
	}

	if err := send(map[string]interface{}{
		"type":   "model_checker_result",
		"result": result,
	}); err != nil {
		return
	}

	var checkResult struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(result, &checkResult); err != nil {
		sendError(send, "model_checker", err)
		return
	}
	if checkResult.Status != "CHECK_COMPLETED" {
		sendError(send, "model_checker", fmt.Errorf("verification incomplete: %s", checkResult.Status))
		return
	}

	if err := send(map[string]string{
		"type":   "orchestrator_status",
		"status": "LLMWritingExplanation",
	}); err != nil {
		return
	}

	_, err = h.LLM.Explain(r.Context(), request.Prompt, model, result, func(frame json.RawMessage) error {
		return send(frame)
	})
	if err != nil {
		sendError(send, "explanation", err)
		return
	}

	send(map[string]string{
		"type":   "orchestrator_status",
		"status": "Finished",
	})
}

func sendError(send func(interface{}) error, stage string, err error) {
	send(map[string]string{
		"type":    "orchestrator_error",
		"stage":   stage,
		"message": err.Error(),
	})
}
