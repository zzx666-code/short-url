package handler

import (
	"encoding/json"
	"net/http"

	"shorturl_service/api/internal/stats"
)

func DebugStatsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats.Get())
	}
}

func DebugResetHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats.Reset()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}
