package handlers

import (
	"encoding/json"
	"fmt"
	"infra/services"
	"log"
	"net/http"
	"time"
)

func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	sysInfo, err := services.GetSystemInfo()
	if err != nil {
		status := http.StatusInternalServerError
		http.Error(w, "Failed to get system info", status)

		log.Printf("Request: %s %s from %s -> %d (error: %v, duration: %.4fs)",
			r.Method, r.URL.Path, r.RemoteAddr, status, err, time.Since(start).Seconds())
		return
	}

	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Set content type and write response
	w.Header().Set("Content-Type", "application/json")
	status := http.StatusOK
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(sysInfo); err != nil {
		status = http.StatusInternalServerError
		http.Error(w, fmt.Sprintf("Failed to encode response: %v", err), status)

		log.Printf("Request: %s %s from %s -> %d (error: %v, duration: %.4fs)",
			r.Method, r.URL.Path, r.RemoteAddr, status, err, time.Since(start).Seconds())
		return
	}

	// ✅ log siempre la respuesta OK
	log.Printf("Request: %s %s -> %d (duration: %.4fs)",
		r.Method, r.URL.Path, status, time.Since(start).Seconds())
}
