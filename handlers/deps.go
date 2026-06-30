package handlers

import "example/cotacao-viagem/repositories"

var quoteRepo *repositories.QuoteRepository

func SetQuoteRepository(repo *repositories.QuoteRepository) {
	quoteRepo = repo
}
