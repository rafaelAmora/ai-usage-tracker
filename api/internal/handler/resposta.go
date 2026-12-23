package handler

import (
	"errors"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/service"

	"github.com/gin-gonic/gin"
)

type itemResposta struct {
	EventID   string    `json:"event_id"`
	Tool      string    `json:"tool"`
	Quantity  float64   `json:"quantity"`
	CostUSD   float64   `json:"cost_usd"`
	Timestamp time.Time `json:"timestamp"`
}

func paraItens(eventos []service.Evento) []itemResposta {
	itens := make([]itemResposta, 0, len(eventos))
	for _, evento := range eventos {
		itens = append(itens, itemResposta{
			EventID:   evento.EventID,
			Tool:      evento.Tool,
			Quantity:  evento.Quantity,
			CostUSD:   evento.CostUSD,
			Timestamp: evento.Timestamp,
		})
	}

	return itens
}

func responderInvalido(c *gin.Context, erros ...service.ErroCampo) {
	c.JSON(http.StatusBadRequest, gin.H{"errors": erros})
}

func responderCorpoInvalido(c *gin.Context) {
	responderInvalido(c, service.ErroCampo{Campo: "body", Mensagem: "deve ser um objeto JSON válido"})
}

func (a *api) responderErro(c *gin.Context, err error) {
	var invalido *service.ErroValidacao

	switch {
	case errors.As(err, &invalido):
		responderInvalido(c, invalido.Campos...)
	case errors.Is(err, service.ErrNaoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		a.log.Error("erro ao processar requisição",
			"metodo", c.Request.Method, "caminho", c.Request.URL.Path, "erro", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro interno"})
	}
}
