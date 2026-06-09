package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/your-username/health-check-monitoring-service/config"
	"github.com/your-username/health-check-monitoring-service/handler"
	"github.com/your-username/health-check-monitoring-service/monitor"
)

var configFile string

func init() {
	flag.StringVar(&configFile, "config", ".env", "path to config file")
}

func main() {
	flag.Parse()

	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		log.Fatal(err)
	}

	monitorService := monitor.NewMonitorService(cfg)

	http.HandleFunc("/health-check", handler.HealthCheckHandler(monitorService))
	http.HandleFunc("/health-check/", handler.HealthCheckServiceHandler(monitorService))

	srv := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: nil,
	}

	log.Printf("starting server on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}