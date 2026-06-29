package app

import (
	"fmt"
	"log"
	"net/http"
	"service/internal/config"
	"service/internal/db"
	"service/internal/handlers"
	"service/internal/routes"
)

func Run() {
	conf := config.LoadConfig()

	handlers.InitJWT(conf.JWTSecret)

	db := db.InitDB(conf)
	defer db.Close()

	r := routes.SetupRoutes(db)
	addr := fmt.Sprintf("%s:%s", conf.Host, conf.Port)

	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
