package models

type CotacaoRequest struct {
	Destino    string     `json:"destino"`
	DataInicio string     `json:"data_inicio"`
	DataFim    string     `json:"data_fim"`
	Viajantes  []Viajante `json:"viajantes"`
}

type Viajante struct {
	Nome           string   `json:"nome"`
	DataNascimento string   `json:"data_nascimento"`
	Adicionais     []string `json:"adicionais"`
}