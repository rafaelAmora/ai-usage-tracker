package service

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

var formatoUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type ErroCampo struct {
	Campo    string `json:"field"`
	Mensagem string `json:"message"`
}

type ErroValidacao struct {
	Campos []ErroCampo
}

func (e ErroValidacao) Error() string {
	partes := make([]string, 0, len(e.Campos))
	for _, campo := range e.Campos {
		partes = append(partes, campo.Campo+": "+campo.Mensagem)
	}
	return "evento inválido: " + strings.Join(partes, "; ")
}

func ValidarEvento(entrada EventoEntrada, agora time.Time) (Evento, []ErroCampo) {
	var erros []ErroCampo
	adicionar := func(campo, mensagem string) {
		erros = append(erros, ErroCampo{Campo: campo, Mensagem: mensagem})
	}

	var (
		quantidade float64
		custo      float64
		dataHora   time.Time
	)

	switch {
	case entrada.EventID == "":
		adicionar("event_id", "é obrigatório")
	case !formatoUUID.MatchString(entrada.EventID):
		adicionar("event_id", "deve ser um UUID no formato 8-4-4-4-12")
	}

	if strings.TrimSpace(entrada.DeveloperID) == "" {
		adicionar("developer_id", "é obrigatório")
	}

	if !slices.Contains(FerramentasValidas, entrada.Tool) {
		adicionar("tool", "deve ser um de: "+strings.Join(FerramentasValidas, ", "))
	}

	switch {
	case entrada.Quantity == nil:
		adicionar("quantity", "é obrigatório")
	case *entrada.Quantity <= 0:
		adicionar("quantity", "deve ser maior que 0")
	default:
		quantidade = *entrada.Quantity
	}

	switch {
	case entrada.CostUSD == nil:
		adicionar("cost_usd", "é obrigatório")
	case *entrada.CostUSD < 0:
		adicionar("cost_usd", "deve ser maior ou igual a 0")
	default:
		custo = *entrada.CostUSD
	}

	if entrada.Timestamp == "" {
		adicionar("timestamp", "é obrigatório")
	} else {
		lido, err := time.Parse(time.RFC3339, entrada.Timestamp)
		switch {
		case err != nil:
			adicionar("timestamp", "deve estar no formato RFC 3339, por exemplo 2026-01-15T10:30:00Z")
		case lido.After(agora):
			adicionar("timestamp", "não pode estar no futuro")
		default:
			dataHora = lido.UTC()
		}
	}

	if len(erros) > 0 {
		return Evento{}, erros
	}

	return Evento{
		EventID:     strings.ToLower(entrada.EventID),
		DeveloperID: entrada.DeveloperID,
		Tool:        entrada.Tool,
		Quantity:    quantidade,
		CostUSD:     custo,
		Timestamp:   dataHora,
	}, nil
}
