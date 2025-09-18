package main

import (
	"infra/handlers"
	"infra/services"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

var (
	infoLog  = log.New(os.Stdout, "", 0) // sin timestamp
	errorLog = log.New(os.Stderr, "", 0) // sin timestamp
)

func main() {

	services.StartMetricsCollector()

	r := mux.NewRouter()

	// Apply the metrics middleware to all routes
	r.Use(handlers.MetricsMiddleware)

	r.HandleFunc("/metrics", handlers.MetricsHandler).Methods("GET")
	r.HandleFunc("/prometheus", handlers.Prometheus).Methods("GET")

	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "endpoint not found", http.StatusNotFound)
		errorLog.Printf("Request: %s %s from %s -> %d (duration: %.4fs)",
			r.Method, r.URL.Path, r.RemoteAddr, http.StatusNotFound, 0.0)
	})
	port := "8000"
	infoLog.Println("Routes: /metrics (JSON system info), /prometheus (Prometheus format)")
	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

}
