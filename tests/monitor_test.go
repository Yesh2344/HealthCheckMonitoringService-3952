package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/your-username/health-check-monitoring-service/config"
	"github.com/your-username/health-check-monitoring-service/monitor"
)

func TestMonitorService_CheckService(t *testing.T) {
	monitorService := monitor.NewMonitorService(&config.Config{
		Services: map[string]config.Service{
			"test-service": {
				Url:     "http://example.com",
				Timeout: 5,
			},
		},
	})

	service, err := monitorService.GetService("test-service")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := monitorService.CheckService(ctx, service); err != nil {
		t.Fatal(err)
	}
}

func TestMonitorService_GetService(t *testing.T) {
	monitorService := monitor.NewMonitorService(&config.Config{
		Services: map[string]config.Service{
			"test-service": {
				Url:     "http://example.com",
				Timeout: 5,
			},
		},
	})

	service, err := monitorService.GetService("test-service")
	if err != nil {
		t.Fatal(err)
	}

	if service.Name != "test-service" {
		t.Fatal("service name mismatch")
	}
}