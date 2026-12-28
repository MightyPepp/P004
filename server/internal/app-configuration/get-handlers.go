package config

import (
	driver_repository "p004/internal/repository/driver-repository"
	inspector_repository "p004/internal/repository/inspector-repository"
	registry_repository "p004/internal/repository/registry-repository"
	driver_service "p004/internal/service/driver-service"
	inspector_service "p004/internal/service/inspector-service"
	registry_service "p004/internal/service/registry-service"
	driver_handlers "p004/internal/transport/http/handlers/driver-handlers"
	inspector_handlers "p004/internal/transport/http/handlers/inspector-handlers"
	registry_handlers "p004/internal/transport/http/handlers/registry-handlers"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetDriverHandler(pool *pgxpool.Pool) *driver_handlers.DriverHandler {
	driverRepo := driver_repository.NewDriverRepository(pool)
	driverService := driver_service.NewDriverService(driverRepo)
	return driver_handlers.NewDriverHandler(driverService)
}

func GetInspectorHandler(pool *pgxpool.Pool) *inspector_handlers.InspectorHandler {
	inspectorRepo := inspector_repository.NewInspectorRepository(pool)
	inspectorService := inspector_service.NewInspectorService(inspectorRepo)
	return inspector_handlers.NewInspectorHandler(inspectorService)
}

func GetRegistryHandler(pool *pgxpool.Pool) *registry_handlers.RegistryHandler {
	registryRepo := registry_repository.NewRegisterRepository(pool)
	registryService := registry_service.NewRegistryService(registryRepo)
	return registry_handlers.NewRegisterHandler(registryService)
}
