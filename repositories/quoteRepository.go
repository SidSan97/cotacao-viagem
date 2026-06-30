package repositories

import (
	"database/sql"
	"example/cotacao-viagem/models"
	"example/cotacao-viagem/services"
	"fmt"
)

type QuoteRepository struct {
	db *sql.DB
}

func NewQuoteRepository(db *sql.DB) *QuoteRepository {
	return &QuoteRepository{db: db}
}

func (r *QuoteRepository) Save(request models.CotacaoRequest, response services.CotacaoResponse) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("iniciar transação: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO quotes (
			destino,
			data_inicio,
			data_fim,
			dias_cobrados,
			desconto_grupo_percentual,
			total_final
		) VALUES (?, ?, ?, ?, ?, ?)`,
		request.Destino,
		request.DataInicio,
		request.DataFim,
		response.DiasCobrados,
		response.DescontoGrupoPercentual,
		response.TotalFinal,
	)
	if err != nil {
		return 0, fmt.Errorf("inserir cotação: %w", err)
	}

	quoteID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("obter id da cotação: %w", err)
	}

	for i, resultado := range response.Viajantes {
		dataNascimento := ""
		if i < len(request.Viajantes) {
			dataNascimento = request.Viajantes[i].DataNascimento
		}

		travelerResult, err := tx.Exec(`
			INSERT INTO quote_travelers (
				quote_id,
				nome,
				data_nascimento,
				idade,
				subtotal,
				subtotal_bruto
			) VALUES (?, ?, ?, ?, ?, ?)`,
			quoteID,
			resultado.Viajante.Nome,
			dataNascimento,
			resultado.Viajante.Idade,
			resultado.Viajante.Subtotal,
			resultado.SubtotalBruto,
		)
		if err != nil {
			return 0, fmt.Errorf("inserir viajante %s: %w", resultado.Viajante.Nome, err)
		}

		travelerID, err := travelerResult.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("obter id do viajante %s: %w", resultado.Viajante.Nome, err)
		}

		for _, adicional := range resultado.Viajante.AdicionaisAplicados {
			if _, err := tx.Exec(`
				INSERT INTO quote_traveler_addons (quote_traveler_id, adicional)
				VALUES (?, ?)`,
				travelerID,
				adicional,
			); err != nil {
				return 0, fmt.Errorf("inserir adicional %s: %w", adicional, err)
			}
		}
	}

	for _, aviso := range response.Avisos {
		if _, err := tx.Exec(`
			INSERT INTO quote_warnings (quote_id, mensagem)
			VALUES (?, ?)`,
			quoteID,
			aviso,
		); err != nil {
			return 0, fmt.Errorf("inserir aviso: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("confirmar transação: %w", err)
	}

	return quoteID, nil
}
