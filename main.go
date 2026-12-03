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

	db, err := database.Connect(cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Client().Disconnect(context.Background())

	app := newApp(db)
	log.Fatal(app.Listen(":" + cfg.Port))
}
