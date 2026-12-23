package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	cfg "p004/internal/app-configuration"
	handlers "p004/internal/handlers"
	middleware "p004/internal/middleware"
	"syscall"
)

// TODO: golangci настроить
func main() {
	const op = "main"

	log.SetPrefix("CLIENT-STD-LOGGER:\n")
	log.Println("++++++++++++++++++++Начат запуск приложения++++++++++++++++++++")

	// ++++++++++++++++++++Флаги для запуска с разным окружением++++++++++++++++++++
	env := flag.String("env", "local", "Окружение для запуска приложения")

	flag.Parse()

	// ++++++++++++++++++++Получаем сконфигурированные компоненты приложения++++++++++++++++++++
	pathToStatics, appLogger, logFile, appServer, mux, err := cfg.ConfigureApp(*env)
	defer logFile.Close()
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка получения сконфигурированного приложения: %s", op, err)
		return
	}

	// ++++++++++++++++++++I guess здесь оборачиваем mux в logging middleware++++++++++++++++++++
	loggingMux := middleware.LoggingMiddleware(mux, appLogger)
	appServer.Handler = loggingMux

	// ++++++++++++++++++++Создаём и регистрируем обработчики++++++++++++++++++++

	healthHandler := handlers.NewHealthHandler()

	mux.HandleFunc("/gibdd/homepage", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/homepage.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/driver", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/driver.html")
	})
	mux.HandleFunc("/gibdd/driver/violations", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/driver-violations.html")
	})
	mux.HandleFunc("/gibdd/driver/accidents", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/driver-accidents.html")
	})
	mux.HandleFunc("/gibdd/driver/licenses", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/driver-licenses.html")
	})
	mux.HandleFunc("/gibdd/driver/vehicles", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/driver-vehicles.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/inspector", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/inspector.html")
	})
	mux.HandleFunc("/gibdd/inspector/violations", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/inspector-violations.html")
	})
	mux.HandleFunc("/gibdd/inspector/accidents", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/inspector-accidents.html")
	})
	mux.HandleFunc("/gibdd/inspector/diagrams", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/inspector-diagrams.html")
	})
	mux.HandleFunc("/gibdd/inspector/involvements", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/inspector-involvements.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/register.html")
	})
	mux.HandleFunc("/gibdd/register/drivers", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/register-drivers.html")
	})
	mux.HandleFunc("/gibdd/register/vehicles", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/register-vehicles.html")
	})
	mux.HandleFunc("/gibdd/register/licenses", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/register-licenses.html")
	})
	mux.HandleFunc("/gibdd/register/drivings", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pathToStatics+"/register-drivings.html")
	})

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
