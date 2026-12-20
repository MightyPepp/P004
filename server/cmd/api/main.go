package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	cfg "p004/internal/app-configuration"
	"p004/internal/middleware"
	driver_repository "p004/internal/repository/driver-repository"
	inspector_repository "p004/internal/repository/inspector-repository"
	registry_repository "p004/internal/repository/registry-repository"
	driver_service "p004/internal/service/driver-service"
	inspector_service "p004/internal/service/inspector-service"
	registry_service "p004/internal/service/registry-service"
	handlers "p004/internal/transport/http/handlers"
	driver_handlers "p004/internal/transport/http/handlers/driver-handlers"
	inspector_handlers "p004/internal/transport/http/handlers/inspector-handlers"
	registry_handlers "p004/internal/transport/http/handlers/registry-handlers"

	"github.com/jackc/pgx/v5"
)

// TODO: golangci настроить
func main() {
	const op = "main"

	// ++++++++++++++++++++Костыль чтоб бд запустилась раньше++++++++++++++++++++
	time.Sleep(5 * time.Second)

	// ++++++++++++++++++++Флаги для запуска с разным окружением++++++++++++++++++++
	env := flag.String("env", "local", "Окружение для запуска приложения")

	flag.Parse()

	// ++++++++++++++++++++Получаем сконфигурированные компоненты приложения++++++++++++++++++++
	appLogger, logFile, appServer, mux, dburl, err := cfg.ConfigureApp(*env)
	defer logFile.Close()
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка получения сконфигурированного приложения: %s", op, err)
		return
	}

	// ++++++++++++++++++++I guess здесь оборачиваем mux в logging middleware++++++++++++++++++++
	loggingMux := middleware.LoggingMiddleware(mux, appLogger)
	CORSMux := middleware.CORSMiddleware(loggingMux)
	appServer.Handler = CORSMux

	// ++++++++++++++++++++Создаём и регистрируем обработчики++++++++++++++++++++
	conn, err := pgx.Connect(context.Background(), dburl)
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка создания подключения: %s", op, err)
		return
	}

	driverHandler := getDriverHandler(conn)
	inspectorHandler := getInspectorHandler(conn)
	RegistryHandler := getRegistryHandler(conn)
	healthHandler := handlers.NewHealthHandler()

	// Старые ручки оставляем, чтобы рабочий код не трогать на всякий случай
	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/api/violation/get", driverHandler.GetViolation)
	mux.HandleFunc("/api/driver-violations/get", driverHandler.GetViolations) // Новая (не реализована)
	mux.HandleFunc("/api/accident/get", driverHandler.GetAccident)
	mux.HandleFunc("/api/accidents/get", driverHandler.GetDriverAccidents) // Новая (не реализована)
	mux.HandleFunc("/api/driver-license/get", driverHandler.GetLicense)
	mux.HandleFunc("/api/driver-licenses/get", driverHandler.GetDriverLicenses) // Новая (не реализована)
	mux.HandleFunc("/api/vehicle/get", driverHandler.GetVehicle)
	mux.HandleFunc("/api/driver-vehicles/get", driverHandler.GetDriverVehicles) // Новая (не реализована)

	// ++++++++++++++++++++Для инспектора++++++++++++++++++++
	mux.HandleFunc("/api/violation/add", inspectorHandler.AddViolation)
	mux.HandleFunc("/api/violation/delete", inspectorHandler.DeleteViolation)       // Новая (не реализована)
	mux.HandleFunc("/api/violation/update", inspectorHandler.UpdateViolation)       // Новая (не реализована)
	mux.HandleFunc("/api/inspector-violations/get", inspectorHandler.GetViolations) // Новая (не реализована)

	mux.HandleFunc("/api/accident/add", inspectorHandler.AddAccident)
	mux.HandleFunc("/api/accident/update", inspectorHandler.UpdateAccident)             // Новая (не реализована)
	mux.HandleFunc("/api/accident/delete", inspectorHandler.DeleteAccident)             // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get", inspectorHandler.GetAccidents)                 // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get-participants", inspectorHandler.GetParticipants) // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get-diagram", inspectorHandler.GetDiagram)           // Новая (не реализована)

	mux.HandleFunc("/api/diagram/add", inspectorHandler.AddDiagram)
	mux.HandleFunc("/api/diagram/update", inspectorHandler.UpdateDiagram) // Новая (не реализована)
	mux.HandleFunc("/api/diagram/delete", inspectorHandler.DeleteDiagram) // Новая (не реализована)
	mux.HandleFunc("/api/diagrams/get", inspectorHandler.GetDiagrams)     // Новая (не реализована)

	mux.HandleFunc("/api/involvement/add", inspectorHandler.AddInvolvement)
	mux.HandleFunc("/api/involvement/update", inspectorHandler.UpdateInvolvement) // Новая (не реализована)
	mux.HandleFunc("/api/involvement/delete", inspectorHandler.DeleteInvolvement) // Новая (не реализована)
	mux.HandleFunc("/api/involvements/get", inspectorHandler.GetInvolvements)     // Новая (не реализована)

	// ++++++++++++++++++++Для сотрудника регистрационного отдела++++++++++++++++++++
	mux.HandleFunc("/api/driver/add", RegistryHandler.AddDriver)
	mux.HandleFunc("/api/driver/update", RegistryHandler.UpdateDriver) // Новая (не реализована)
	mux.HandleFunc("/api/driver/delete", RegistryHandler.DeleteDriver) // Новая (не реализована)
	mux.HandleFunc("/api/drivers/get", RegistryHandler.GetDrivers)     // Новая (не реализована)

	mux.HandleFunc("/api/vehicle/add", RegistryHandler.AddVehicle)
	mux.HandleFunc("/api/vehicle/update", RegistryHandler.UpdateVehicle) // Новая (не реализована)
	mux.HandleFunc("/api/vehicle/delete", RegistryHandler.DeleteVehicle) // Новая (не реализована)
	mux.HandleFunc("/api/vehicles/get", RegistryHandler.GetVehicles)     // Новая (не реализована)

	mux.HandleFunc("/api/license/add", RegistryHandler.AddLicense)
	mux.HandleFunc("/api/license/update", RegistryHandler.UpdateLicense) // Новая (не реализована)
	mux.HandleFunc("/api/license/delete", RegistryHandler.DeleteLicense) // Новая (не реализована)
	mux.HandleFunc("/api/licenses/get", RegistryHandler.GetLicenses)     // Новая (не реализована)

	mux.HandleFunc("/api/driving/add", RegistryHandler.AddDriving)
	mux.HandleFunc("/api/driving/update", RegistryHandler.UpdateDriving) // Новая (не реализована)
	mux.HandleFunc("/api/driving/delete", RegistryHandler.DeleteDriving) // Новая (не реализована)

	mux.Handle("/health", healthHandler)

	// ++++++++++++++++++++В отдельной горутине запускаем сервер++++++++++++++++++++
	go func() {
		appLogger.Printf("\nFROM: %s\nЗапуск сервера на %s...", op, appServer.Addr)
		if err := appServer.ListenAndServeTLS("", ""); err != nil {
			appLogger.Printf("\nFROM: %s\nОшибка запуска сервера: %s", op, err)
		}
	}()

	// ++++++++++++++++++++Слушаем сигналы Ctrl + C и kill по PID для graceful shutdown++++++++++++++++++++
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	<-sigChan
	appLogger.Printf("\nFROM: %s\nПолучен SIGTERM, работа сервера завершается...", op)
	if err := appServer.Shutdown(context.Background()); err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка остановки работы сервера: %s", op, err)
	}
	appLogger.Printf("\nFROM: %s\nСервер остановлен!", op)
}

func getDriverHandler(conn *pgx.Conn) *driver_handlers.DriverHandler {
	driverRepo := driver_repository.NewDriverRepository(conn)
	driverService := driver_service.NewDriverService(driverRepo)
	return driver_handlers.NewDriverHandler(driverService)
}

func getInspectorHandler(conn *pgx.Conn) *inspector_handlers.InspectorHandler {
	inspectorRepo := inspector_repository.NewInspectorRepository(conn)
	inspectorService := inspector_service.NewInspectorService(inspectorRepo)
	return inspector_handlers.NewInspectorHandler(inspectorService)
}

func getRegistryHandler(conn *pgx.Conn) *registry_handlers.RegistryHandler {
	registryRepo := registry_repository.NewRegisterRepository(conn)
	registryService := registry_service.NewRegistryService(registryRepo)
	return registry_handlers.NewRegisterHandler(registryService)
}
