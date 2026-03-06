package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server — структура сервера с логгером и http-сервером.
type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// NewServer создаёт новый сервер, http-роутер и регистрирует хендлеры.
func NewServer(logger *log.Logger) *Server {
	// Создаём http-роутер (стандартный мультиплексор)
	mux := http.NewServeMux()

	// Регистрируем хендлеры
	mux.HandleFunc("/", handlers.RootHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// Создаём экземпляр http.Server
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger:     logger,
		HTTPServer: httpServer,
	}
}
