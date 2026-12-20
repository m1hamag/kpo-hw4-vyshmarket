package main

import (
	"log"
	"vyshmarket/internal/api"
	"vyshmarket/internal/bus"
	"vyshmarket/internal/orders"
)

func main() {
	db, err := bus.Open(api.Env("DB_PATH", "orders.db"), "orders")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	service := orders.Service{DB: db}
	go bus.Run(db, bus.Requests, bus.Results, "orders", service.Complete)
	api.Serve(":8081", service.Handler())
}
