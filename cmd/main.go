package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)

	// Создаем сервер
	srv := server.NewServer(logger)

	logger.Println("Server running on port 8080:")

	// Запускаем сервер
	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatal("Ошибка запуска сервера: ", err)
	}

}
