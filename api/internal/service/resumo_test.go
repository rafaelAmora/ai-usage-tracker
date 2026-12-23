package service

import (
	"maps"
	"testing"
	"time"
)

func TestCalcularResumo_DuasFerramentasForaDeOrdem(t *testing.T) {
	eventos := []Evento{
		{
			EventID:     "evento-1",
			DeveloperID: "dev-001",
			Tool:        "copilot",
			Quantity:    10.11114,
			CostUSD:     1.004,
			Timestamp:   time.Date(2026, time.January, 10, 9, 0, 0, 0, time.UTC),
		},
		{
			EventID:     "evento-2",
			DeveloperID: "dev-001",
			Tool:        "devin",
			Quantity:    3,
			CostUSD:     4.5,
			Timestamp:   time.Date(2026, time.January, 20, 18, 30, 0, 0, time.UTC),
		},
		{
			EventID:     "evento-3",
			DeveloperID: "dev-001",
			Tool:        "copilot",
			Quantity:    5.22224,
			CostUSD:     2.004,
			Timestamp:   time.Date(2026, time.January, 5, 14, 0, 0, 0, time.UTC),
		},
	}

	resumo := CalcularResumo("dev-001", "2026-01", eventos)

	if resumo.DeveloperID != "dev-001" {
		t.Errorf("DeveloperID = %q, esperado %q", resumo.DeveloperID, "dev-001")
	}
	if resumo.Month != "2026-01" {
		t.Errorf("Month = %q, esperado %q", resumo.Month, "2026-01")
	}

	if resumo.TotalCostUSD != 7.51 {
		t.Errorf("TotalCostUSD = %v, esperado 7.51", resumo.TotalCostUSD)
	}
	if resumo.TotalEvents != 3 {
		t.Errorf("TotalEvents = %d, esperado 3", resumo.TotalEvents)
	}

	porFerramenta := map[string]ResumoFerramenta{
		"copilot": {Quantity: 15.3334, CostUSD: 3.01, Events: 2},
		"devin":   {Quantity: 3, CostUSD: 4.5, Events: 1},
	}
	if !maps.Equal(resumo.ByTool, porFerramenta) {
		t.Errorf("ByTool = %+v, esperado %+v", resumo.ByTool, porFerramenta)
	}

	ultimaAtividade := time.Date(2026, time.January, 20, 18, 30, 0, 0, time.UTC)
	if !resumo.LastActivity.Equal(ultimaAtividade) {
		t.Errorf("LastActivity = %v, esperado %v", resumo.LastActivity, ultimaAtividade)
	}
}

func TestCalcularResumo_ArredondaSomaDeDecimais(t *testing.T) {
	dataHora := time.Date(2026, time.January, 10, 9, 0, 0, 0, time.UTC)
	eventos := []Evento{
		{Tool: "bedrock", Quantity: 0.1, CostUSD: 0.1, Timestamp: dataHora},
		{Tool: "bedrock", Quantity: 0.2, CostUSD: 0.2, Timestamp: dataHora},
	}

	resumo := CalcularResumo("dev-001", "2026-01", eventos)

	if resumo.TotalCostUSD != 0.3 {
		t.Errorf("TotalCostUSD = %v, esperado 0.3", resumo.TotalCostUSD)
	}

	esperado := ResumoFerramenta{Quantity: 0.3, CostUSD: 0.3, Events: 2}
	if recebido := resumo.ByTool["bedrock"]; recebido != esperado {
		t.Errorf("ByTool[bedrock] = %+v, esperado %+v", recebido, esperado)
	}
}
