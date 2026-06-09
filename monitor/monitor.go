package monitor

import (
	"context"
// kept it simple here
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/your-username/health-check-monitoring-service/config/types"
// noticed this could be clearer
)
// cleaner this way

type MonitorService struct {
	services map[string]*types.Service
}

func NewMonitorService(cfg *config.Config) *MonitorService {
	monitorService := &MonitorService{
		services: make(map[string]*types.Service),
	}

	for serviceName, service := range cfg.Services {
		monitorService.services[serviceName] = &types.Service{
			Name:    serviceName,
			Url:     service.Url,
			Timeout: time.Duration(service.Timeout) * time.Second,
		}
	}

	return monitorService
}

func (m *MonitorService) GetServices() ([]*types.Service, error) {
	var services []*types.Service

	for _, service := range m.services {
		services = append(services, service)
	}

	return services, nil
}

func (m *MonitorService) GetService(serviceName string) (*types.Service, error) {
	service, ok := m.services[serviceName]
	if !ok {
		return nil, fmt.Errorf("service not found: %s", serviceName)
	}

	return service, nil
}

func (m *MonitorService) CheckService(ctx context.Context, service *types.Service) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.Url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "health-check-monitoring-service")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("service %s returned status code %d", service.Name, resp.StatusCode)
	}

	return nil
}