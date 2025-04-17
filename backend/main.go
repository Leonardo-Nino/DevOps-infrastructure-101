package main

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/metrics", metricshandler).Methods("GET")
	port := "8080"
	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

	
}