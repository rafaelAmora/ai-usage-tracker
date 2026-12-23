package service

import "time"

var FerramentasValidas = []string{"devin", "copilot", "bedrock"}

type EventoEntrada struct {
	EventID string `json:"event_id"`

	DeveloperID string `json:"developer_id"`

	Tool string `json:"tool"`

	Quantity *float64 `json:"quantity"`

	CostUSD *float64 `json:"cost_usd"`

	Timestamp string `json:"timestamp"`
}

type Evento struct {
	EventID string `json:"event_id"`

	DeveloperID string `json:"developer_id"`

	Tool string `json:"tool"`

	Quantity float64 `json:"quantity"`

	CostUSD float64 `json:"cost_usd"`

	Timestamp time.Time `json:"timestamp"`
}
