package config

import (
	"log"
	"net/http"
	middleware "p004/internal/middleware"
)

func GetWrappedMux(mux *http.ServeMux, logger *log.Logger, appServer *http.Server) {
	loggingMux := middleware.LoggingMiddleware(mux, logger)
	CORSMux := middleware.CORSMiddleware(loggingMux)
	appServer.Handler = CORSMux
}
