package main

import (
	"arch_lab3/configs"
	"arch_lab3/db"
	"arch_lab3/routes"
	"database/sql"
	"fmt"
	"log"
	"net/http"
)

func main() {
	configs.LoadConfig()
	config := configs.GetConfig()

	var database *sql.DB
	var err error
	database, err = db.Connect(config)
	if err != nil {
		log.Printf("db connect warning: %v", err)
	} else {
		defer database.Close()
		if err = db.RunMigrations(database); err != nil {
			log.Printf("migration warning: %v", err)
		}
	}

	mux := http.NewServeMux()
	routes.SetupRoutes(mux, database)

	port := fmt.Sprintf(":%d", config.Server.Port)
	fmt.Printf("server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
