package handlers

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Prometheus(w http.ResponseWriter, r *http.Request) {

	promhttp.Handler().ServeHTTP(w, r)

}
