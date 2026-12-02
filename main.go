package main

import (
	"fmt"
	"log"
	"net/http"
	"realtimegateway/internal/handler"
	"realtimegateway/internal/hub"
)

func main() {
	wsHub := hub.NewHub()
	go wsHub.Run()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/metrics/stream", handler.SSEHandler)
	mux.Handle("/api/v1/ws", handler.NewWSHandler(wsHub))

	fmt.Println("=== Сервіс реального часу (SSE & WebSockets Gateway) ===")
	fmt.Println("[СЕРВЕР] Диспетчер WebSocket Hub успішно запущено")
	fmt.Println("[СЕРВЕР] HTTP-слухач відкрито на порту :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Помилка запуску сервера: %v", err)
	}
}
