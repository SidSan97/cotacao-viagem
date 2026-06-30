package main

import (
	"example/cotacao-viagem/database"
	"example/cotacao-viagem/handlers"
	"example/cotacao-viagem/repositories"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.Open("")
	if err != nil {
		log.Fatalf("erro ao abrir banco: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db, ""); err != nil {
		log.Fatalf("erro ao executar migrations: %v", err)
	}

	handlers.SetQuoteRepository(repositories.NewQuoteRepository(db))

	r := gin.Default()
	r.POST("/quotes", handlers.Calculate)
	r.Run(":8080")
}
