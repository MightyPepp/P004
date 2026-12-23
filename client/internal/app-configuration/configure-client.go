package config

import (
	"crypto/tls"
	"log"
	"net/http"
)

func GetAndConfigClientFunc(cfg *AppConfig) (client *http.Server, mux *http.ServeMux, err error) {
	const op = "ConfigServerFunc"

	cert, err := tls.LoadX509KeyPair(cfg.ServerConfig.PathToCertfile, cfg.ServerConfig.PathToKeyfile)
	if err != nil {
		log.Printf("\nFROM: %s\nОшибка чтения файла сертификата или ключа: %s", op, err)
		return nil, nil, err
	}

	mux = &http.ServeMux{}

	client = &http.Server{
		Addr: cfg.ServerConfig.Port,
		TLSConfig: &tls.Config{
			// ClientAuth:   tls.NoClientCert,
			Certificates: []tls.Certificate{cert},
		},
	}

	log.Println("Настройка клиента прошла успешно")
	return client, mux, nil
}
