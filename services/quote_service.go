package services

import (
	"example/cotacao-viagem/models"
	"fmt"
	"slices"
	"strconv"
	"time"
)

const minChargedDays = 5

var zoneDailyRates = map[string]float64{
	"NACIONAL": 10.0,
	"AMERICAS": 16.0,
	"EUROPA":   22.0,
}

const bagagemDailyRate = 3.0
const esportesAventuraRate = 0.25
const esportesMinAge = 18
const esportesMaxAge = 64
const groupDiscountMinTravelers = 5
const groupDiscountRate = 0.10

type ViajanteCotacao struct {
	Nome                string   `json:"nome"`
	Idade               int      `json:"idade"`
	Subtotal            float64  `json:"subtotal"`
	AdicionaisAplicados []string `json:"adicionais_aplicados"`
}

type CotacaoResultado struct {
	Viajante      ViajanteCotacao `json:"viajante"`
	SubtotalBruto float64         `json:"subtotal_bruto"`
}

type CotacaoResponse struct {
	DiasCobrados            int                `json:"dias_cobrados"`
	Viajantes               []CotacaoResultado `json:"viajantes"`
	Avisos                  []string           `json:"avisos"`
	DescontoGrupoPercentual float64            `json:"desconto_grupo_percentual"`
	TotalFinal              float64            `json:"total_final"`
}

func CalculateQuote(request models.CotacaoRequest) (CotacaoResponse, error) {
	if err := ValidateRequest(request); err != nil {
		return CotacaoResponse{}, err
	}

	diasCobrados, err := calculateChargedDays(request.DataInicio, request.DataFim)
	if err != nil {
		return CotacaoResponse{}, err
	}

	tarifaDiaria := zoneDailyRates[request.Destino]
	avisos := []string{}
	resultados := []CotacaoResultado{}
	subtotalBruto := 0.0

	for _, viajante := range request.Viajantes {
		resultado, avisosAtuais := calculateTraveler(
			viajante,
			tarifaDiaria,
			diasCobrados,
			request.DataInicio,
			avisos,
		)
		data := []CotacaoResultado{resultado}
		resultados = append(resultados, data...)

		avisos = avisosAtuais

		subtotalBruto += resultado.SubtotalBruto
	}

	descontoPercentual := applyGroupDiscount(len(request.Viajantes))
	totalFinal := calculateFinalTotal(subtotalBruto, descontoPercentual)

	return CotacaoResponse{
		DiasCobrados:            diasCobrados,
		Viajantes:               resultados,
		Avisos:                  avisos,
		DescontoGrupoPercentual: descontoPercentual,
		TotalFinal:              roundMoney(totalFinal),
	}, nil
}

func calculateChargedDays(dataInicio string, dataFim string) (int, error) {
	inicio, err := time.Parse(dateLayout, dataInicio)
	if err != nil {
		return 0, fmt.Errorf("data_inicio inválida: use o formato YYYY-MM-DD")
	}

	fim, err := time.Parse(dateLayout, dataFim)
	if err != nil {
		return 0, fmt.Errorf("data_fim inválida: use o formato YYYY-MM-DD")
	}

	if fim.Before(inicio) {
		return 0, fmt.Errorf("data_fim deve ser igual ou posterior a data_inicio")
	}

	dias := int(fim.Sub(inicio).Hours()/24) + 1

	if dias < minChargedDays {
		return minChargedDays, nil
	}

	return dias, nil
}

func calculateTraveler(
	viajante models.Viajante,
	tarifaDiaria float64,
	diasCobrados int,
	dataInicio string,
	warnings []string,
) (CotacaoResultado, []string) {

	age := calculateAgeAt(viajante.DataNascimento, dataInicio)
	multiplier := resolveAgeMultiplier(age)
	addonsRequested := viajante.Adicionais

	subTotal := tarifaDiaria * float64(diasCobrados) * multiplier
	subTotal, warnings = applySportsAdventureAddon(subTotal, age, viajante.Nome, addonsRequested, warnings)
	subTotal = applyBaggageAddon(diasCobrados, subTotal, addonsRequested)

	return CotacaoResultado{
		Viajante: ViajanteCotacao{
			Nome:                viajante.Nome,
			Idade:               age,
			Subtotal:            roundMoney(subTotal),
			AdicionaisAplicados: resolveAppliedAddons(addonsRequested, age),
		},
		SubtotalBruto: subTotal,
	}, warnings
}

func calculateAgeAt(dataNascimento string, dataReferencia string) int {
	nascimento, err := time.Parse("2006-01-02", dataNascimento)
	if err != nil {
		return 0
	}

	referencia, err := time.Parse("2006-01-02", dataReferencia)
	if err != nil {
		return 0
	}

	idade := referencia.Year() - nascimento.Year()

	// Verifica se o aniversário ainda não ocorreu no ano de referência
	if referencia.Month() < nascimento.Month() ||
		(referencia.Month() == nascimento.Month() && referencia.Day() < nascimento.Day()) {
		idade--
	}

	return idade
}

func resolveAgeMultiplier(age int) float64 {
	if age <= 17 {
		return 0.5
	}

	if age <= 64 {
		return 1.0
	}

	return 2.0
}

func applySportsAdventureAddon(
	subTotal float64,
	age int,
	name string,
	addonsRequested []string,
	warnings []string,
) (float64, []string) {

	if !slices.Contains(addonsRequested, "ESPORTES_AVENTURA") {
		return subTotal, warnings
	}

	if age < esportesMinAge || age > esportesMaxAge {
		warnings = append(warnings, fmt.Sprintf("ESPORTES_AVENTURA não aplicado para %s: fora da faixa etária permitida (%d-%d)", name, esportesMinAge, esportesMaxAge))
		return subTotal, warnings
	}

	return subTotal + (subTotal * esportesAventuraRate), warnings
}

func applyBaggageAddon(daysCharged int, subTotal float64, addonsRequested []string) float64 {
	if !slices.Contains(addonsRequested, "BAGAGEM") {
		return subTotal
	}

	return subTotal + (bagagemDailyRate * float64(daysCharged))
}

func resolveAppliedAddons(addonsRequested []string, age int) []string {
	var addonsApplied []string

	for _, addons := range addonsRequested {
		switch addons {
		case "BAGAGEM":
			addonsApplied = append(addonsApplied, addons)

		case "ESPORTES_AVENTURA":
			if age >= esportesMinAge && age <= esportesMaxAge {
				addonsApplied = append(addonsApplied, addons)
			}
		}
	}

	return addonsApplied
}

func applyGroupDiscount(numTravelers int) float64 {
	if numTravelers >= groupDiscountMinTravelers {
		return groupDiscountRate * 100
	}
	return 0
}

func calculateFinalTotal(subtotal float64, discountPercentage float64) float64 {
	discount := subtotal * discountPercentage / 100
	return subtotal - discount
}

func roundMoney(value float64) float64 {
	text := fmt.Sprintf("%.2f", value)
	result, _ := strconv.ParseFloat(text, 64)

	return result
}
