// Command seed-demo installs deterministic local testing fixtures.
package main

import (
	"context"
	"log"

	db_config "myapp/config"
	"myapp/demo"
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
	if err := demo.Seed(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Printf("Demo clients are ready. Password for client1..client7@demo.nephos.local: %s", demo.DefaultPassword)
}
