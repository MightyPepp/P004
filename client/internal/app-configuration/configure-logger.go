package config

import (
	"log"
	"os"
)

func GetAndConfigLoggerFunc(cfg *AppConfig) (appLogger *log.Logger, file *os.File, err error) {
	const op = "ConfigLoggerFunc"

	logFile, err := os.OpenFile(cfg.LoggerConfig.PathToLogfile, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка открытия файла логов: %s", op, err)
		return nil, nil, err
	}

	appLogger = &log.Logger{}

	appLogger.SetPrefix(cfg.LoggerConfig.LoggerPrefix)
	appLogger.SetOutput(logFile)
	appLogger.SetFlags(appLogger.Flags() | log.Ldate | log.Ltime)

	log.Println("Настройка логгера прошла успешно")
	appLogger.Println("Настройка логгера прошла успешно")
	appLogger.Println("++++++++++++++++++++Начат запуск приложения++++++++++++++++++++")
	return appLogger, logFile, nil
}
