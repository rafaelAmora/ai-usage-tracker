package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ai-usage-tracker/api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	tamanhoMaxCorpo = 1 << 20
	limitePadrao    = "20"
	limiteMaximo    = 100
	tempoMaxSaude   = 2 * time.Second
)

type api struct {
	servico *service.Servico
	log     *slog.Logger
}

func Novo(servico *service.Servico, log *slog.Logger) *gin.Engine {
	a := &api{servico: servico, log: log}

	rotas := gin.New()
	rotas.Use(registrarRequisicoes(log), gin.Recovery())

	rotas.POST("/events", a.criarEvento)
	rotas.GET("/developers/:developer_id/events", a.listarEventos)
	rotas.GET("/developers/:developer_id/summary", a.obterResumo)
	rotas.GET("/health", a.saude)

	return rotas
}

func (a *api) criarEvento(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, tamanhoMaxCorpo)

	corpo, err := io.ReadAll(c.Request.Body)
	if err != nil || !ehObjetoJSON(corpo) {
		responderCorpoInvalido(c)
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(corpo))

	var entrada service.EventoEntrada
	var erroTipo *json.UnmarshalTypeError
	err = c.ShouldBindJSON(&entrada)
	switch {
	case errors.As(err, &erroTipo) && erroTipo.Field != "":
		// Tipo errado em um campo (ex.: quantity como texto): segue para a
		// validação, para informar também os outros problemas.
	case err != nil:
		responderCorpoInvalido(c)
		return
	}

	evento, erros := a.servico.Validar(entrada)
	if erroTipo != nil {
		erros = marcarTipoInvalido(erros, erroTipo.Field)
	}
	if len(erros) > 0 {
		responderInvalido(c, erros...)
		return
	}

	if err := a.servico.Registrar(c.Request.Context(), evento); err != nil {
		a.responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, evento)
}

func (a *api) listarEventos(c *gin.Context) {
	limite, err := strconv.Atoi(c.DefaultQuery("limit", limitePadrao))
	if err != nil || limite < 1 || limite > limiteMaximo {
		responderInvalido(c, service.ErroCampo{Campo: "limit", Mensagem: "deve ser um número inteiro de 1 a 100"})
		return
	}

	eventos, err := a.servico.ListarEventos(c.Request.Context(), c.Param("developer_id"), limite)
	if err != nil {
		a.responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": paraItens(eventos)})
}

func (a *api) obterResumo(c *gin.Context) {
	resumo, err := a.servico.ObterResumo(c.Request.Context(), c.Param("developer_id"), c.Query("month"))
	if err != nil {
		a.responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, resumo)
}

func (a *api) saude(c *gin.Context) {
	ctx, cancelar := context.WithTimeout(c.Request.Context(), tempoMaxSaude)
	defer cancelar()

	if err := a.servico.Saude(ctx); err != nil {
		a.log.Error("falha na verificação de saúde", "erro", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func ehObjetoJSON(corpo []byte) bool {
	return json.Valid(corpo) && bytes.HasPrefix(bytes.TrimSpace(corpo), []byte("{"))
}

func marcarTipoInvalido(erros []service.ErroCampo, campo string) []service.ErroCampo {
	const mensagem = "tipo de dado inválido"

	for i := range erros {
		if erros[i].Campo == campo {
			erros[i].Mensagem = mensagem
			return erros
		}
	}

	return append(erros, service.ErroCampo{Campo: campo, Mensagem: mensagem})
}

func registrarRequisicoes(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()

		c.Next()

		log.Info("requisição",
			"metodo", c.Request.Method,
			"caminho", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"status", c.Writer.Status(),
			"duracao_ms", float64(time.Since(inicio).Microseconds())/1000,
		)
	}
}
