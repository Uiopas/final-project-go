package main

import (
	"log"

	"web/pkg/config"
	"web/pkg/db"
	"web/pkg/server"
)

func main() {
	cfg := config.Load()

	if err := db.Init(cfg.DBFile); err != nil {
		log.Fatal(err)
	}

	if err := server.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
