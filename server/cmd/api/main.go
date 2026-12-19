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
	"p004/internal/repository"
	"p004/internal/service"
	handlers "p004/internal/transport/http/handlers"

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

	mux.HandleFunc("/driver/get-traffic-violation", driverHandler.GetTrafficViolation)
	// mux.Handle("/driver/get-traffic-accident", handlers.driverHandler.GetTrafficAccident)
	// mux.Handle("/driver/get-driver-license", handlers.driverHandler.GetDriverLicense)
	// mux.Handle("/driver/get-vehicle", handlers.driverHandler.GetVehicle)
	//
	mux.HandleFunc("/inspector/register-traffic-violation", inspectorHandler.RegisterTrafficViolation)
	// mux.Handle("/inspector/register-traffic-accident", handlers.inspectorHandler.RegisterTrafficAccident)
	// mux.Handle("/inspector/add-accident-diagram", handlers.inspectorHandler.AddAccidentDiagram)
	// mux.Handle("/inspector/add-accident-involvement", handlers.inspectorHandler.AddAccidentInvolvement)
	//
	mux.HandleFunc("/register-departement/register-driver", RegistryHandler.RegisterDriver)
<<<<<<< HEAD
	// mux.Handle("/register-departement/register-vehicle", handlers.regDepEmployeeHandler.RegisterVehicle)
=======
	mux.HandleFunc("/register-departement/register-vehicle", RegistryHandler.RegisterVehicle)
>>>>>>> feature/register-vehicle
	// mux.Handle("/register-departement/register-driver-license", handlers.regDepEmployeeHandler.RegisterDriverLicense)
	// mux.Handle("/register-departement/register-driving", handlers.regDepEmployeeHandler.RegisterDriving)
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

func getDriverHandler(conn *pgx.Conn) *handlers.DriverHandler {
	driverRepo := repository.NewDriverRepository(conn)
	driverService := service.NewDriverService(driverRepo)
	return handlers.NewDriverHandler(driverService)
}

func getInspectorHandler(conn *pgx.Conn) *handlers.InspectorHandler {
	inspectorRepo := repository.NewInspectorRepository(conn)
	inspectorService := service.NewInspectorService(inspectorRepo)
	return handlers.NewInspectorHandler(inspectorService)
}

func getRegistryHandler(conn *pgx.Conn) *handlers.RegistryHandler {
	registryRepo := repository.NewRegisterRepository(conn)
	registryService := service.NewRegistryService(registryRepo)
	return handlers.NewRegisterHandler(registryService)
}
