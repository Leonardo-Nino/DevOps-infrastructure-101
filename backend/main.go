package main

import (
	"infra/handlers"
	"infra/services"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	status := http.StatusOK
	services.StartMetricsCollector()

	r := mux.NewRouter()

	// Apply the metrics middleware to all routes
	r.Use(handlers.MetricsMiddleware)

	r.HandleFunc("/metrics", handlers.MetricsHandler).Methods("GET")
	r.HandleFunc("/prometheus", handlers.Prometheus).Methods("GET")

	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "endpoint not found", http.StatusNotFound)
		log.Printf("Request: %s %s from %s -> %d (duration: %.4fs)",
			r.Method, r.URL.Path, r.RemoteAddr, status, 0.0000)
	})
	port := "8000"
	log.Println("Routes: /metrics (JSON system info), /prometheus (Prometheus format)")
	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

}
