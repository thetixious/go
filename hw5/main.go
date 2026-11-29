package main

import (
	"log/slog"
	"net/http"
	"os"

	"hw5/internal/httpapi"
	"hw5/internal/users"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := httpapi.New(users.New(), logger)
	logger.Info("starting server", "port", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
