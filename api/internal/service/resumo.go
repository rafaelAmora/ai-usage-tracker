package service

import (
	"math"
	"time"
)

type ResumoFerramenta struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type Resumo struct {
	DeveloperID  string                      `json:"developer_id"`
	Month        string                      `json:"month"`
	TotalCostUSD float64                     `json:"total_cost_usd"`
	TotalEvents  int                         `json:"total_events"`
	ByTool       map[string]ResumoFerramenta `json:"by_tool"`
	LastActivity time.Time                   `json:"last_activity"`
}

func CalcularResumo(developerID, mes string, eventos []Evento) Resumo {
	resumo := Resumo{
		DeveloperID: developerID,
		Month:       mes,
		TotalEvents: len(eventos),
		ByTool:      make(map[string]ResumoFerramenta),
	}

	for _, evento := range eventos {
		resumo.TotalCostUSD += evento.CostUSD

		ferramenta := resumo.ByTool[evento.Tool]
		ferramenta.Quantity += evento.Quantity
		ferramenta.CostUSD += evento.CostUSD
		ferramenta.Events++
		resumo.ByTool[evento.Tool] = ferramenta

		if evento.Timestamp.After(resumo.LastActivity) {
			resumo.LastActivity = evento.Timestamp
		}
	}

	resumo.TotalCostUSD = arredondar(resumo.TotalCostUSD, 2)
	for nome, ferramenta := range resumo.ByTool {
		ferramenta.Quantity = arredondar(ferramenta.Quantity, 4)
		ferramenta.CostUSD = arredondar(ferramenta.CostUSD, 2)
		resumo.ByTool[nome] = ferramenta
	}

	return resumo
}

func arredondar(valor float64, casas int) float64 {
	fator := math.Pow10(casas)
	return math.Round(valor*fator) / fator
}
