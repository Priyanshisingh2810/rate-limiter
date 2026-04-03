package main

import (
	"log/slog"
	"net/http"
	"rate-limiter/controller"
	"rate-limiter/service"
)

func main() {
	net := http.NewServeMux()

	service := service.NewRateLimiterService(10)
	controller := controller.NewCheckController(service)

	net.HandleFunc("/api/v1/check", controller.Check)
	slog.Info("Starting server")
	http.ListenAndServe("localhost:8090", net)

}
