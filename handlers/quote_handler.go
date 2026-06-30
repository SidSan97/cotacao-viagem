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

	quoteID, err := quoteRepo.Save(request, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "falha ao salvar cotação"})
		return
	}

	fmt.Printf("cotação %d salva: %+v\n", quoteID, request)
	c.JSON(http.StatusOK, data)
}
