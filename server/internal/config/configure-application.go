package config

import (
	"log"
	"net/http"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

const dockerConfigPath = "/app/cmd/api/config/config.docker.yml"
const localConfigPath = "/home/mighty-pepp/Projects/P004/server/cmd/api/configs/config.local.yml"

type AppConfig struct {
	ServerConfig `yaml:"server"`
	LoggerConfig `yaml:"logger"`
	DBConfig     `yaml:"db"`
}

type ServerConfig struct {
	Port           string `yaml:"port"`
	PathToCertfile string `yaml:"path_to_certfile"`
	PathToKeyfile  string `yaml:"path_to_keyfile"`
}

type LoggerConfig struct {
	LoggerPrefix  string `yaml:"logger_prefix"`
	PathToLogfile string `yaml:"path_to_logfile"`
}

// TODO: Сделат подлючение к БД и саму БД
type DBConfig struct {
	DBURL string `yaml:"dburl"`
}

func GetConfig(env string) (*AppConfig, error) {
	const op = "GetConfig"

	var cfg AppConfig
	var err error

	// if env == "local" {
	// 	err = cleanenv.ReadConfig(localConfigPath, &cfg)
	// } else if env == "docker" {
	// 	err = cleanenv.ReadConfig(dockerConfigPath, &cfg)
	// }

	// switch {
	// case env == "local":
	// 	err = cleanenv.ReadConfig(localConfigPath, &cfg)
	// case env == "docker":
	// 	err = cleanenv.ReadConfig(dockerConfigPath, &cfg)
	// }

	switch env {
	case "local":
		err = cleanenv.ReadConfig(localConfigPath, &cfg)
	case "docker":
		err = cleanenv.ReadConfig(dockerConfigPath, &cfg)
	}

	if err != nil {
		log.Printf("\nFROM: %s\nОшибка парсинга файла конфигурации: %s", op, err)
		return nil, err
	}
	return &cfg, nil
}

func ConfigureApp(env string) (appLogger *log.Logger, logFile *os.File, appServer *http.Server, mux *http.ServeMux, dburl string, err error) {
	const op = "ConfigureApp"

	// Один раз вызвать GetConfig
	cfg, err := GetConfig(env)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка парсинга файла конфигурации: %s", op, err)
		return nil, nil, nil, nil, "", err
	}

	// Настроить логгер, передав указатель на структуру конфига
	appLogger, logFile, err = GetAndConfigLoggerFunc(cfg)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка настройки логгера: %s", op, err)
		return nil, nil, nil, nil, "", err
	}

	// Настроить сервер, передав указатель на структуру конфига
	appServer, mux, err = GetAndConfigServerFunc(cfg)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка настройки сервера: %s", op, err)
		return nil, nil, nil, nil, "", err
	}

	// TODO: настроить подключение к БД, передав указатель на структуру конфига

	return appLogger, logFile, appServer, mux, cfg.DBConfig.DBURL, nil
}
