package main

import (
	"core-api/internal/app"
	"core-api/internal/config"
	"core-api/internal/context"
	"core-api/internal/database"
	"core-api/pkg"
	"fmt"
	"log"
	"os"
)

func main() {
	env := os.Getenv("APP_ENV")

	if env == "" {
		env = "dev"
	}

	cfg, err := pkg.LoadConfig[config.Config](fmt.Sprintf("etc/%s.yaml", env))
	if err != nil {
		panic(err)
	}

	db, err := database.NewPostgres(cfg.DataBase.DSN)
	if err != nil {
		panic(err)
	}

	svc := context.NewContext(cfg, db)

	g := app.NewEngine(svc)

	if err := g.Run(); err != nil {
		log.Fatal(err)
	}
}
