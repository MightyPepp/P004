package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "p004/internal/app-configuration"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	const op = "main"
	log.SetPrefix("SERVER-STD-LOGGER:\n")

	log.Println("++++++++++++++++++++Начат запуск приложения++++++++++++++++++++")
	time.Sleep(5 * time.Second)

	env := flag.String("env", "local", "Окружение для запуска приложения")
	flag.Parse()

	appLogger, logFile, appServer, mux, dburl, err := config.ConfigureApp(*env)
	defer logFile.Close()
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка получения сконфигурированного приложения: %s", op, err)
		return
	}

	config.GetWrappedMux(mux, appLogger, appServer)

	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка создания подключения: %s", op, err)
		return
	}

	config.RegisterRoutes(mux, pool)

	go func() {
		appLogger.Printf("\nFROM: %s\nЗапуск сервера на %s...", op, appServer.Addr)
		if err := appServer.ListenAndServeTLS("", ""); err != nil {
			appLogger.Printf("\nFROM: %s\nОшибка запуска сервера: %s", op, err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	<-sigChan
	appLogger.Printf("\nFROM: %s\nПолучен SIGTERM, работа сервера завершается...", op)
	if err := appServer.Shutdown(context.Background()); err != nil {
		appLogger.Printf("\nFROM: %s\nОшибка остановки работы сервера: %s", op, err)
	}
	appLogger.Printf("\nFROM: %s\nСервер остановлен!", op)
}
