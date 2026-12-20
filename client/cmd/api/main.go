package main

import (
	"context"
	"flag"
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

	// ++++++++++++++++++++Флаги для запуска с разным окружением++++++++++++++++++++
	env := flag.String("env", "local", "Окружение для запуска приложения")

	flag.Parse()

	// ++++++++++++++++++++Получаем сконфигурированные компоненты приложения++++++++++++++++++++
	appLogger, logFile, appServer, mux, err := cfg.ConfigureApp(*env)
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
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/homepage.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/driver", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/driver.html")
	})
	mux.HandleFunc("/gibdd/driver/violations", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/driver-violations.html")
	})
	mux.HandleFunc("/gibdd/driver/accidents", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/driver-accidents.html")
	})
	mux.HandleFunc("/gibdd/driver/licenses", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/driver-licenses.html")
	})
	mux.HandleFunc("/gibdd/driver/vehicles", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/driver-vehicles.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/inspector", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/inspector.html")
	})
	mux.HandleFunc("/gibdd/inspector/violations", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/inspector-violations.html")
	})
	mux.HandleFunc("/gibdd/inspector/accidents", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/inspector-accidents.html")
	})
	mux.HandleFunc("/gibdd/inspector/diagrams", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/inspector-diagrams.html")
	})
	mux.HandleFunc("/gibdd/inspector/involvements", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/inspector-involvements.html")
	})

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/gibdd/register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/register.html")
	})
	mux.HandleFunc("/gibdd/register/drivers", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/register-drivers.html")
	})
	mux.HandleFunc("/gibdd/register/vehicles", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/register-vehicles.html")
	})
	mux.HandleFunc("/gibdd/register/licenses", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/register-licenses.html")
	})
	mux.HandleFunc("/gibdd/register/drivings", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/home/mighty-pepp/Projects/P004/client/static/register-drivings.html")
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
