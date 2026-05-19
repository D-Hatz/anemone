package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func (h *Handler) HandleDebugSession(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	pid, err := h.debugService.GetBackendPID(r.Context())

	if err != nil {
		log.Printf("Error getting backend PID: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pid": pid,
		"duration_ms": time.Since(start).Milliseconds(),
	})
}