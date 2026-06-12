package main

import (
	"example/cotacao-viagem/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Inicializa o roteador padrão do Gin
	r := gin.Default()

	// Define a rota e vincula ao Handler correto
	//r.GET("/quotes", handlers.calculate)
	r.POST("/quotes", handlers.Calculate)

	// Sobe o servidor na porta 8080
	r.Run(":8080")
}
