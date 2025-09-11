package handlers

import (
	"encoding/json"
	"fmt"
	"infra/services"
	"log"
	"net/http"
)

func MetricsHandler(w http.ResponseWriter, r *http.Request) {

	// this log is for Filebeat to capture request details
	log.Printf("Request received: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

	sysInfo, err := services.GetSystemInfo()
	if err != nil {

		// this log is for Filebeat to capture request details
		log.Printf("Error in GetSystemInfo: %v", err)
		http.Error(w, "Failed to get system info", http.StatusInternalServerError)
		return
	}
	// Set CORS headers to allow requests from any origin
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Set content type
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ") // Pretty print the JSON
	if err := encoder.Encode(sysInfo); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, fmt.Sprintf("Failed to encode response: %v", err), http.StatusInternalServerError)
	}
}
