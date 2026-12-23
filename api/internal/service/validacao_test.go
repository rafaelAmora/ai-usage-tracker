package service

import (
	"slices"
	"testing"
	"time"
)

var _ error = ErroValidacao{}

var agoraTeste = time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)

func ponteiro(valor float64) *float64 {
	return &valor
}

func entradaValida() EventoEntrada {
	return EventoEntrada{
		EventID:     "3F2504E0-4F89-41D3-9A0C-0305E82C3301",
		DeveloperID: "dev-001",
		Tool:        "copilot",
		Quantity:    ponteiro(10),
		CostUSD:     ponteiro(0.25),
		Timestamp:   "2026-01-15T10:30:00Z",
	}
}

func TestValidarEvento_Valido(t *testing.T) {
	evento, erros := ValidarEvento(entradaValida(), agoraTeste)

	if len(erros) != 0 {
		t.Fatalf("não esperava erros, recebi %v", erros)
	}

	esperado := Evento{
		EventID:     "3f2504e0-4f89-41d3-9a0c-0305e82c3301",
		DeveloperID: "dev-001",
		Tool:        "copilot",
		Quantity:    10,
		CostUSD:     0.25,
		Timestamp:   time.Date(2026, time.January, 15, 10, 30, 0, 0, time.UTC),
	}
	if evento != esperado {
		t.Errorf("evento = %+v, esperado %+v", evento, esperado)
	}
}

func TestValidarEvento_Invalidos(t *testing.T) {
	casos := []struct {
		nome     string
		alterar  func(*EventoEntrada)
		campo    string
		mensagem string
	}{
		{"event_id ausente", func(e *EventoEntrada) { e.EventID = "" }, "event_id", "é obrigatório"},
		{"event_id fora do formato", func(e *EventoEntrada) { e.EventID = "123" }, "event_id", "deve ser um UUID no formato 8-4-4-4-12"},
		{"developer_id ausente", func(e *EventoEntrada) { e.DeveloperID = "" }, "developer_id", "é obrigatório"},
		{"developer_id só com espaços", func(e *EventoEntrada) { e.DeveloperID = "   " }, "developer_id", "é obrigatório"},
		{"tool fora da lista", func(e *EventoEntrada) { e.Tool = "chatgpt" }, "tool", "deve ser um de: devin, copilot, bedrock"},
		{"quantity ausente", func(e *EventoEntrada) { e.Quantity = nil }, "quantity", "é obrigatório"},
		{"quantity zero", func(e *EventoEntrada) { e.Quantity = ponteiro(0) }, "quantity", "deve ser maior que 0"},
		{"cost_usd ausente", func(e *EventoEntrada) { e.CostUSD = nil }, "cost_usd", "é obrigatório"},
		{"cost_usd negativo", func(e *EventoEntrada) { e.CostUSD = ponteiro(-0.01) }, "cost_usd", "deve ser maior ou igual a 0"},
		{"timestamp ausente", func(e *EventoEntrada) { e.Timestamp = "" }, "timestamp", "é obrigatório"},
		{"timestamp fora do formato", func(e *EventoEntrada) { e.Timestamp = "15/01/2026 10:30" }, "timestamp", "deve estar no formato RFC 3339, por exemplo 2026-01-15T10:30:00Z"},
		{"timestamp no futuro", func(e *EventoEntrada) { e.Timestamp = "2026-01-15T12:00:01Z" }, "timestamp", "não pode estar no futuro"},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			entrada := entradaValida()
			caso.alterar(&entrada)

			evento, erros := ValidarEvento(entrada, agoraTeste)

			esperado := []ErroCampo{{Campo: caso.campo, Mensagem: caso.mensagem}}
			if !slices.Equal(erros, esperado) {
				t.Errorf("erros = %v, esperado %v", erros, esperado)
			}
			if evento != (Evento{}) {
				t.Errorf("com erro, o evento deveria vir vazio, recebi %+v", evento)
			}
		})
	}
}

func TestValidarEvento_VazioDevolveTodosOsErros(t *testing.T) {
	_, erros := ValidarEvento(EventoEntrada{}, agoraTeste)

	var campos []string
	for _, erro := range erros {
		campos = append(campos, erro.Campo)
	}

	esperado := []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}
	if !slices.Equal(campos, esperado) {
		t.Errorf("campos com erro = %v, esperado %v", campos, esperado)
	}
}

func TestValidarEvento_LimitesAceitos(t *testing.T) {
	casos := []struct {
		nome    string
		alterar func(*EventoEntrada)
	}{
		{"custo igual a 0", func(e *EventoEntrada) { e.CostUSD = ponteiro(0) }},
		{"timestamp igual a agora", func(e *EventoEntrada) { e.Timestamp = agoraTeste.Format(time.RFC3339) }},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			entrada := entradaValida()
			caso.alterar(&entrada)

			if _, erros := ValidarEvento(entrada, agoraTeste); len(erros) != 0 {
				t.Errorf("não esperava erros, recebi %v", erros)
			}
		})
	}
}

func TestValidarEvento_ConverteFusoParaUTC(t *testing.T) {
	entrada := entradaValida()
	entrada.Timestamp = "2026-01-15T07:30:00-03:00"

	evento, erros := ValidarEvento(entrada, agoraTeste)
	if len(erros) != 0 {
		t.Fatalf("não esperava erros, recebi %v", erros)
	}

	const esperado = "2026-01-15T10:30:00Z"
	if recebido := evento.Timestamp.Format(time.RFC3339); recebido != esperado {
		t.Errorf("timestamp = %s, esperado %s", recebido, esperado)
	}
}
