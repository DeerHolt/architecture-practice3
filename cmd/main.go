package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "morse-server: ", log.LstdFlags)

	server := server.NewServer(logger)

	if err := server.Start(); err != nil {
		logger.Fatalf("server failed to start: %v", err)
	}
}
