package main

import (
	"fmt"
	"log"

	"github.com/dann/be-assesment/internal/config"
	"github.com/dann/be-assesment/internal/database"
	// "github.com/dann/be-assesment/internal/repository"
	// "github.com/dann/be-assesment/internal/handler"
	// "github.com/dann/be-assesment/internal/entity"
)

func main() {
	fmt.Println("Test")

	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Err", err)
	}

	db, err := db.NewPostgresDB(db.Config{
		Host:     cfg.Database.Host,
		User:     cfg.Database.User,
		Port:     cfg.Database.Port,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
	})
	if err != nil {
		log.Fatalf("Err", err)
	}

	defer db.Close()

	// productsRepo := repository.newProductsRepository()
	// productsUseCase := repository.productsUseCase
	// router := handler.NewRouter(handler)

	// return productsRepo
}
