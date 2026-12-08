package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	cfg "p004/internal/config"
	handlers "p004/internal/handlers"
	"p004/internal/middleware"

	"github.com/jackc/pgx/v5"
)

// TODO: golangci настроить
func main() {
	const op = "main"

	// Костыль чтоб бд запустилась раньше
	time.Sleep(5 * time.Second)

	// +++++Флаги для запуска с разным окружением+++++
	env := flag.String("env", "local", "Окружение для запуска приложения")

	flag.Parse()

	// _____Настройка сервера_____

	// Получаем сконфигурированные компоненты приложения
	appLogger, logFile, appServer, mux, dburl, err := cfg.ConfigureApp(*env)
	defer logFile.Close()
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка получения сконфигурированного приложения: %s", op, err)
		return
	}

	// I guess здесь оборачиваем mux в logging middleware
	loggingMux := middleware.LoggingMiddleware(mux, appLogger)
	appServer.Handler = loggingMux

	// Создаём и регистрируем обработчики
	conn, err := pgx.Connect(context.Background(), dburl)
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка создания подключения: %s", op, err)
		return
	}

	getDataHandler := handlers.NewGetDataHandler(conn)
	healthHandler := handlers.NewHealthHandler()

	mux.Handle("/getdata", getDataHandler)
	mux.Handle("/health", healthHandler)

	// _____Запуск сервера_____

	// В отдельной горутине запускаем сервер
	go func() {
		appLogger.Printf("\nFROM: %s\nЗапуск сервера на %s...", op, appServer.Addr)
		if err := appServer.ListenAndServeTLS("", ""); err != nil {
			appLogger.Printf("\nFROM: %s\nОшибка запуска сервера: %s", op, err)
		}
	}()

	// Слушаем сигналы Ctrl + C и kill по PID для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	<-sigChan
	appLogger.Printf("\nFROM: %s\nПолучен SIGTERM, работа сервера завершается...", op)
	if err := appServer.Shutdown(context.Background()); err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка остановки работы сервера: %s", op, err)
	}
	appLogger.Printf("\nFROM: %s\nСервер остановлен!", op)
}
