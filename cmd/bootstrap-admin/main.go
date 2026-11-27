// Command bootstrap-admin creates the configured admin without starting MQTT
// or the HTTP server.
package main

import (
	"context"
	"log"
	"os"

	"myapp/auth"
	db_config "myapp/config"
	model "myapp/models"
)

func main() {
	ctx := context.Background()
	pool, err := db_config.DBConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := model.CreateSchema(pool); err != nil {
		log.Fatal(err)
	}
	if err := auth.BootstrapAdmin(ctx, pool); err != nil {
		log.Fatal(err)
	}

	log.Printf("Admin account is ready: %s", os.Getenv("ADMIN_EMAIL"))
}
