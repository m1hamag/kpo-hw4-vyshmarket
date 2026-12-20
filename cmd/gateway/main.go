package main

import (
	"vyshmarket/internal/api"
	"vyshmarket/internal/gateway"
)

func main() {
	api.Serve(":8080", gateway.Handler(api.Env("ORDERS_URL", "http://localhost:8081"), api.Env("PAYMENTS_URL", "http://localhost:8082")))
}
