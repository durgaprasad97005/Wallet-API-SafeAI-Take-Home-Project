package main

import (
	"context"
	"log"

	"github.com/nyros-technologies/wallet-api/internal/config"
	"github.com/nyros-technologies/wallet-api/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	app := newApp()
	log.Fatal(app.Listen(":" + cfg.Port))
}
