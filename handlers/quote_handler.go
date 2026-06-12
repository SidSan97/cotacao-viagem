package handlers

import (
	"example/cotacao-viagem/models"
	"example/cotacao-viagem/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Calculate(c *gin.Context) {
	var request models.CotacaoRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	data, err := services.CalculateQuote(request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	fmt.Printf("request recebida: %+v\n", request)
	c.JSON(http.StatusOK, data)
}
