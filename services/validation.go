package services

import (
	"example/cotacao-viagem/models"
	"fmt"
	"slices"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

var validAddons = []string{"BAGAGEM", "ESPORTES_AVENTURA"}

func ValidateRequest(request models.CotacaoRequest) error {
	if err := validateDestination(request.Destino); err != nil {
		return err
	}

	inicio, _, err := validateTripDates(request.DataInicio, request.DataFim)
	if err != nil {
		return err
	}

	for _, viajante := range request.Viajantes {
		if err := validateTraveler(viajante, inicio); err != nil {
			return err
		}
	}

	return nil
}

func validateDestination(destino string) error {
	if _, ok := zoneDailyRates[destino]; !ok {
		return fmt.Errorf(
			"destino inválido: deve ser %s",
			strings.Join(validDestinations(), ", "),
		)
	}
	return nil
}

func validDestinations() []string {
	destinos := make([]string, 0, len(zoneDailyRates))
	for destino := range zoneDailyRates {
		destinos = append(destinos, destino)
	}
	slices.Sort(destinos)
	return destinos
}

func validateTripDates(dataInicio, dataFim string) (time.Time, time.Time, error) {
	inicio, err := parseDate(dataInicio, "data_inicio")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	fim, err := parseDate(dataFim, "data_fim")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if fim.Before(inicio) {
		return time.Time{}, time.Time{}, fmt.Errorf("data_fim deve ser igual ou posterior a data_inicio")
	}

	return inicio, fim, nil
}

func validateTraveler(viajante models.Viajante, dataInicio time.Time) error {
	nascimento, err := parseDate(viajante.DataNascimento, fmt.Sprintf("data_nascimento de %s", viajante.Nome))
	if err != nil {
		return err
	}

	if nascimento.After(dataInicio) {
		return fmt.Errorf("data_nascimento inválida para %s: não pode ser posterior à data de início da viagem", viajante.Nome)
	}

	for _, adicional := range viajante.Adicionais {
		if !slices.Contains(validAddons, adicional) {
			return fmt.Errorf(
				"adicional inválido para %s: %s. Valores permitidos: %s",
				viajante.Nome,
				adicional,
				strings.Join(validAddons, ", "),
			)
		}
	}

	return nil
}

func parseDate(value, field string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s inválida: use o formato YYYY-MM-DD", field)
	}
	return parsed, nil
}
