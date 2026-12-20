package main

import (
	"log"
	"vyshmarket/internal/api"
	"vyshmarket/internal/bus"
	"vyshmarket/internal/payments"
)

func main() {
	db, err := bus.Open(api.Env("DB_PATH", "payments.db"), "accounts", "inbox")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	service := payments.Service{DB: db}
	go bus.Run(db, bus.Results, bus.Requests, "payments", service.Pay)
	api.Serve(":8082", service.Handler())
}
