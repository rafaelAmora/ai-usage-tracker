package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	idValido    = "3f2504e0-4f89-41d3-9a0c-0305e82c3301"
	corpoValido = `{"event_id":"3F2504E0-4F89-41D3-9A0C-0305E82C3301","developer_id":"dev-001","tool":"copilot","quantity":10,"cost_usd":0.25,"timestamp":"2026-12-15T07:30:00-03:00"}`
)

func agoraFixo() time.Time {
	return time.Date(2026, time.December, 15, 12, 0, 0, 0, time.UTC)
}

type repositorioFalso struct {
	eventos  []service.Evento
	erro     error
	limite   int
	temPrazo bool
}

func (r *repositorioFalso) Salvar(_ context.Context, evento service.Evento) error {
	if r.erro != nil {
		return r.erro
	}
	r.eventos = append(r.eventos, evento)
	return nil
}

func (r *repositorioFalso) ListarRecentes(_ context.Context, developerID string, limite int) ([]service.Evento, error) {
	r.limite = limite
	encontrados := r.filtrar(developerID, "")
	slices.SortFunc(encontrados, func(a, b service.Evento) int {
		return b.Timestamp.Compare(a.Timestamp)
	})
	return encontrados[:min(limite, len(encontrados))], r.erro
}

func (r *repositorioFalso) ListarPorMes(_ context.Context, developerID, mes string) ([]service.Evento, error) {
	return r.filtrar(developerID, mes), r.erro
}

func (r *repositorioFalso) Verificar(ctx context.Context) error {
	_, r.temPrazo = ctx.Deadline()
	return r.erro
}

func (r *repositorioFalso) filtrar(developerID, mes string) []service.Evento {
	var encontrados []service.Evento
	for _, evento := range r.eventos {
		if evento.DeveloperID == developerID && strings.HasPrefix(evento.Timestamp.Format(time.RFC3339), mes) {
			encontrados = append(encontrados, evento)
		}
	}
	return encontrados
}

func repositorioComEventos() *repositorioFalso {
	return &repositorioFalso{eventos: []service.Evento{
		{EventID: "evento-1", DeveloperID: "dev-001", Tool: "copilot", Quantity: 10, CostUSD: 1.5, Timestamp: time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)},
		{EventID: "evento-2", DeveloperID: "dev-001", Tool: "devin", Quantity: 2, CostUSD: 4, Timestamp: time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC)},
		{EventID: "evento-3", DeveloperID: "dev-001", Tool: "copilot", Quantity: 5, CostUSD: 0.5, Timestamp: time.Date(2026, time.November, 20, 9, 0, 0, 0, time.UTC)},
	}}
}

func requisitar(repo *repositorioFalso, saidaLog io.Writer, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewJSONHandler(saidaLog, nil))
	rotas := Novo(service.Novo(repo, agoraFixo), log)

	resposta := httptest.NewRecorder()
	rotas.ServeHTTP(resposta, httptest.NewRequest(metodo, caminho, strings.NewReader(corpo)))
	return resposta
}

func conferirStatus(t *testing.T, resposta *httptest.ResponseRecorder, esperado int) {
	t.Helper()
	if resposta.Code != esperado {
		t.Fatalf("status = %d, esperado %d, corpo %s", resposta.Code, esperado, resposta.Body)
	}
}

func conferirCorpo(t *testing.T, resposta *httptest.ResponseRecorder, esperado string) {
	t.Helper()
	if recebido := resposta.Body.String(); recebido != esperado {
		t.Errorf("corpo = %s\nesperado %s", recebido, esperado)
	}
}

func conferirErros(t *testing.T, resposta *httptest.ResponseRecorder, esperado ...service.ErroCampo) {
	t.Helper()
	conferirStatus(t, resposta, http.StatusBadRequest)

	var corpo struct {
		Errors []service.ErroCampo `json:"errors"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if !slices.Equal(corpo.Errors, esperado) {
		t.Errorf("erros = %v, esperado %v", corpo.Errors, esperado)
	}
}

func TestCriarEvento_Valido(t *testing.T) {
	repo := &repositorioFalso{}
	resposta := requisitar(repo, io.Discard, http.MethodPost, "/events", corpoValido)

	conferirStatus(t, resposta, http.StatusCreated)
	conferirCorpo(t, resposta, `{"event_id":"`+idValido+`","developer_id":"dev-001","tool":"copilot","quantity":10,"cost_usd":0.25,"timestamp":"2026-12-15T10:30:00Z"}`)

	if len(repo.eventos) != 1 || repo.eventos[0].EventID != idValido {
		t.Errorf("eventos gravados = %+v, esperado só o %s", repo.eventos, idValido)
	}
}

func TestCriarEvento_DevolveTodosOsErros(t *testing.T) {
	repo := &repositorioFalso{}
	resposta := requisitar(repo, io.Discard, http.MethodPost, "/events", `{}`)

	conferirErros(t, resposta,
		service.ErroCampo{Campo: "event_id", Mensagem: "é obrigatório"},
		service.ErroCampo{Campo: "developer_id", Mensagem: "é obrigatório"},
		service.ErroCampo{Campo: "tool", Mensagem: "deve ser um de: devin, copilot, bedrock"},
		service.ErroCampo{Campo: "quantity", Mensagem: "é obrigatório"},
		service.ErroCampo{Campo: "cost_usd", Mensagem: "é obrigatório"},
		service.ErroCampo{Campo: "timestamp", Mensagem: "é obrigatório"},
	)
	if len(repo.eventos) != 0 {
		t.Errorf("evento inválido não deveria ser gravado: %+v", repo.eventos)
	}
}

func TestCriarEvento_CorpoInvalido(t *testing.T) {
	casos := []struct {
		nome  string
		corpo string
	}{
		{"vazio", ""},
		{"malformado", `{"event_id":`},
		{"texto depois do objeto", corpoValido + "lixo"},
		{"lista", `[]`},
		{"texto", `"oi"`},
		{"número", `123`},
		{"null", `null`},
		{"maior que 1 MB", `{"tool":"` + strings.Repeat("a", 1024*1024) + `"}`},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			repo := &repositorioFalso{}
			resposta := requisitar(repo, io.Discard, http.MethodPost, "/events", caso.corpo)

			conferirErros(t, resposta, service.ErroCampo{Campo: "body", Mensagem: "deve ser um objeto JSON válido"})
			if len(repo.eventos) != 0 {
				t.Errorf("corpo inválido não deveria ser gravado: %+v", repo.eventos)
			}
		})
	}
}

func TestCriarEvento_RegrasQuebradas(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		esperado []service.ErroCampo
	}{
		{
			"duas regras quebradas",
			`{"event_id":"` + idValido + `","developer_id":"dev-001","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`,
			[]service.ErroCampo{
				{Campo: "tool", Mensagem: "deve ser um de: devin, copilot, bedrock"},
				{Campo: "quantity", Mensagem: "deve ser maior que 0"},
			},
		},
		{
			"tipo errado junto com regra quebrada",
			`{"event_id":"` + idValido + `","developer_id":"dev-001","tool":"chatgpt","quantity":"dez","cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`,
			[]service.ErroCampo{
				{Campo: "tool", Mensagem: "deve ser um de: devin, copilot, bedrock"},
				{Campo: "quantity", Mensagem: "tipo de dado inválido"},
			},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			repo := &repositorioFalso{}
			resposta := requisitar(repo, io.Discard, http.MethodPost, "/events", caso.corpo)

			conferirErros(t, resposta, caso.esperado...)
			if len(repo.eventos) != 0 {
				t.Errorf("evento inválido não deveria ser gravado: %+v", repo.eventos)
			}
		})
	}
}

func TestConsultas_Status(t *testing.T) {
	const (
		eventos = "/developers/dev-001/events"
		resumo  = "/developers/dev-001/summary"
	)

	casos := []struct {
		nome    string
		caminho string
		status  int
		trecho  string
	}{
		{"limit 0", eventos + "?limit=0", http.StatusBadRequest, `"field":"limit"`},
		{"limit 100", eventos + "?limit=100", http.StatusOK, `"items"`},
		{"limit 101", eventos + "?limit=101", http.StatusBadRequest, `"field":"limit"`},
		{"limit abc", eventos + "?limit=abc", http.StatusBadRequest, `"field":"limit"`},
		{"month ausente", resumo, http.StatusOK, `"month":"2026-12"`},
		{"month válido", resumo + "?month=2026-11", http.StatusOK, `"month":"2026-11"`},
		{"month sem dados", resumo + "?month=2026-01", http.StatusNotFound, "nenhum evento encontrado"},
		{"month abc", resumo + "?month=abc", http.StatusBadRequest, `"field":"month"`},
		{"month 2026-13", resumo + "?month=2026-13", http.StatusBadRequest, `"field":"month"`},
		{"eventos de developer inexistente", "/developers/ninguem/events", http.StatusNotFound, "nenhum evento encontrado"},
		{"resumo de developer inexistente", "/developers/ninguem/summary", http.StatusNotFound, "nenhum evento encontrado"},
		{"health", "/health", http.StatusOK, `"status":"ok"`},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := requisitar(repositorioComEventos(), io.Discard, http.MethodGet, caso.caminho, "")

			conferirStatus(t, resposta, caso.status)
			if !strings.Contains(resposta.Body.String(), caso.trecho) {
				t.Errorf("corpo = %s, deveria conter %s", resposta.Body, caso.trecho)
			}
		})
	}
}

func TestListarEventos_MaisRecentesPrimeiro(t *testing.T) {
	repo := repositorioComEventos()
	resposta := requisitar(repo, io.Discard, http.MethodGet, "/developers/dev-001/events?limit=2", "")

	conferirStatus(t, resposta, http.StatusOK)
	conferirCorpo(t, resposta, `{"items":[`+
		`{"event_id":"evento-2","tool":"devin","quantity":2,"cost_usd":4,"timestamp":"2026-12-10T09:00:00Z"},`+
		`{"event_id":"evento-1","tool":"copilot","quantity":10,"cost_usd":1.5,"timestamp":"2026-12-01T09:00:00Z"}]}`)
}

func TestListarEventos_LimitesAceitos(t *testing.T) {
	casos := []struct {
		query    string
		esperado int
	}{
		{"", 20},
		{"?limit=1", 1},
		{"?limit=100", 100},
	}

	for _, caso := range casos {
		t.Run(caso.query, func(t *testing.T) {
			repo := repositorioComEventos()
			resposta := requisitar(repo, io.Discard, http.MethodGet, "/developers/dev-001/events"+caso.query, "")

			conferirStatus(t, resposta, http.StatusOK)
			if repo.limite != caso.esperado {
				t.Errorf("limite = %d, esperado %d", repo.limite, caso.esperado)
			}
		})
	}
}

func TestObterResumo(t *testing.T) {
	casos := []struct {
		nome     string
		query    string
		esperado string
	}{
		{
			"sem month usa o mês corrente", "",
			`{"developer_id":"dev-001","month":"2026-12","total_cost_usd":5.5,"total_events":2,"by_tool":{"copilot":{"quantity":10,"cost_usd":1.5,"events":1},"devin":{"quantity":2,"cost_usd":4,"events":1}},"last_activity":"2026-12-10T09:00:00Z"}`,
		},
		{
			"month informado", "?month=2026-11",
			`{"developer_id":"dev-001","month":"2026-11","total_cost_usd":0.5,"total_events":1,"by_tool":{"copilot":{"quantity":5,"cost_usd":0.5,"events":1}},"last_activity":"2026-11-20T09:00:00Z"}`,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := requisitar(repositorioComEventos(), io.Discard, http.MethodGet, "/developers/dev-001/summary"+caso.query, "")

			conferirStatus(t, resposta, http.StatusOK)
			conferirCorpo(t, resposta, caso.esperado)
		})
	}
}

func TestErroDoBanco_DetalheSoNoLog(t *testing.T) {
	casos := []struct {
		metodo  string
		caminho string
		corpo   string
	}{
		{http.MethodPost, "/events", corpoValido},
		{http.MethodGet, "/developers/dev-001/events", ""},
		{http.MethodGet, "/developers/dev-001/summary", ""},
	}

	for _, caso := range casos {
		t.Run(caso.metodo+" "+caso.caminho, func(t *testing.T) {
			var saidaLog bytes.Buffer
			repo := &repositorioFalso{erro: errors.New("tabela secreta fora do ar")}
			resposta := requisitar(repo, &saidaLog, caso.metodo, caso.caminho, caso.corpo)

			conferirStatus(t, resposta, http.StatusInternalServerError)
			conferirCorpo(t, resposta, `{"error":"erro interno"}`)
			if !strings.Contains(saidaLog.String(), "tabela secreta fora do ar") {
				t.Errorf("o detalhe do erro deveria estar no log: %s", saidaLog.String())
			}
		})
	}
}

func TestSaude(t *testing.T) {
	casos := []struct {
		nome   string
		erro   error
		status int
		corpo  string
	}{
		{"banco disponível", nil, http.StatusOK, `{"status":"ok"}`},
		{"banco fora do ar", errors.New("sem conexão"), http.StatusServiceUnavailable, `{"status":"indisponível"}`},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			repo := &repositorioFalso{erro: caso.erro}
			resposta := requisitar(repo, io.Discard, http.MethodGet, "/health", "")

			conferirStatus(t, resposta, caso.status)
			conferirCorpo(t, resposta, caso.corpo)
			if !repo.temPrazo {
				t.Error("Verificar deveria receber um contexto com timeout")
			}
		})
	}
}

func TestLogDaRequisicao(t *testing.T) {
	var saidaLog bytes.Buffer
	requisitar(repositorioComEventos(), &saidaLog, http.MethodGet, "/developers/dev-001/events?limit=0", "")

	var linha map[string]any
	if err := json.Unmarshal(saidaLog.Bytes(), &linha); err != nil {
		t.Fatalf("o log deveria ser uma linha JSON: %v", err)
	}

	esperado := map[string]any{
		"metodo":  "GET",
		"caminho": "/developers/dev-001/events",
		"query":   "limit=0",
		"status":  float64(http.StatusBadRequest),
	}
	for chave, valor := range esperado {
		if linha[chave] != valor {
			t.Errorf("%s = %v, esperado %v", chave, linha[chave], valor)
		}
	}
	if _, existe := linha["duracao_ms"]; !existe {
		t.Error("o log deveria ter duracao_ms")
	}
}
