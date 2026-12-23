package config

import (
	"log"
	"net/http"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

const dockerConfigPath = "/application/cmd/api/config/config.docker.yml"
const localConfigPath = "/home/mighty-pepp/Projects/P004/client/cmd/api/config/config.local.yml"
const dockerComposeConfigPath = "/application/cmd/api/config/config.compose.yml"

type AppConfig struct {
	ServerConfig `yaml:"server"`
	LoggerConfig `yaml:"logger"`
	DBConfig     `yaml:"db"`
}

type ServerConfig struct {
	Port           string `yaml:"port"`
	PathToCertfile string `yaml:"path_to_certfile"`
	PathToKeyfile  string `yaml:"path_to_keyfile"`
	PathToStatics  string `yaml:"path_to_statics"`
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

	switch env {
	case "local":
		err = cleanenv.ReadConfig(localConfigPath, &cfg)
	case "docker":
		err = cleanenv.ReadConfig(dockerConfigPath, &cfg)
	case "compose":
		err = cleanenv.ReadConfig(dockerComposeConfigPath, &cfg)
	}

	if err != nil {
		log.Printf("\nFROM: %s\nОшибка парсинга файла конфигурации: %s", op, err)
		return nil, err
	}
	return &cfg, nil
}

func ConfigureApp(env string) (pathToStatics string, appLogger *log.Logger, logFile *os.File, appClient *http.Server, mux *http.ServeMux, err error) {
	const op = "ConfigureApp"

	// Один раз вызвать GetConfig
	cfg, err := GetConfig(env)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка парсинга файла конфигурации: %s", op, err)
		return "", nil, nil, nil, nil, err
	}

	// Настроить логгер, передав указатель на структуру конфига
	appLogger, logFile, err = GetAndConfigLoggerFunc(cfg)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка настройки логгера: %s", op, err)
		return "", nil, nil, nil, nil, err
	}

	// Настроить сервер, передав указатель на структуру конфига
	appClient, mux, err = GetAndConfigClientFunc(cfg)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка настройки клиента: %s", op, err)
		return "", nil, nil, nil, nil, err
	}

	pathToStatics = cfg.ServerConfig.PathToStatics
	if pathToStatics == "" {
		log.Printf("\nFROM: %s\nОшибка пути к статическим файлам: %s", op, err)
		return "", nil, nil, nil, nil, err
	}

	return pathToStatics, appLogger, logFile, appClient, mux, nil
}
