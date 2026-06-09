package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/your-username/health-check-monitoring-service/monitor"
)

func HealthCheckHandler(monitorService *monitor.MonitorService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "invalid request method", http.StatusBadRequest)
			return
		}

		services, err := monitorService.GetServices()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(services); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func HealthCheckServiceHandler(monitorService *monitor.MonitorService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "invalid request method", http.StatusBadRequest)
			return
		}

		serviceName := r.URL.Path[len("/health-check/"):]

		service, err := monitorService.GetService(serviceName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		if err := json.NewEncoder(w).Encode(service); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}