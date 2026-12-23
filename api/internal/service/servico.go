package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const formatoMes = "2006-01"

var ErrNaoEncontrado = errors.New("nenhum evento encontrado")

type Repositorio interface {
	Salvar(ctx context.Context, evento Evento) error
	ListarRecentes(ctx context.Context, developerID string, limite int) ([]Evento, error)
	ListarPorMes(ctx context.Context, developerID, mes string) ([]Evento, error)
	Verificar(ctx context.Context) error
}

type Servico struct {
	repo  Repositorio
	agora func() time.Time
}

func Novo(repo Repositorio, agora func() time.Time) *Servico {
	return &Servico{repo: repo, agora: agora}
}

func (s *Servico) Validar(entrada EventoEntrada) (Evento, []ErroCampo) {
	return ValidarEvento(entrada, s.agora())
}

func (s *Servico) Registrar(ctx context.Context, evento Evento) error {
	if err := s.repo.Salvar(ctx, evento); err != nil {
		return fmt.Errorf("registrar evento: %w", err)
	}

	return nil
}

func (s *Servico) ListarEventos(ctx context.Context, developerID string, limite int) ([]Evento, error) {
	eventos, err := s.repo.ListarRecentes(ctx, developerID, limite)
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}
	if len(eventos) == 0 {
		return nil, ErrNaoEncontrado
	}

	return eventos, nil
}

func (s *Servico) ObterResumo(ctx context.Context, developerID, mes string) (Resumo, error) {
	if mes == "" {
		mes = s.agora().UTC().Format(formatoMes)
	}
	if _, err := time.Parse(formatoMes, mes); err != nil {
		return Resumo{}, &ErroValidacao{Campos: []ErroCampo{
			{Campo: "month", Mensagem: "deve estar no formato AAAA-MM, por exemplo 2026-01"},
		}}
	}

	eventos, err := s.repo.ListarPorMes(ctx, developerID, mes)
	if err != nil {
		return Resumo{}, fmt.Errorf("obter resumo: %w", err)
	}
	if len(eventos) == 0 {
		return Resumo{}, ErrNaoEncontrado
	}

	return CalcularResumo(developerID, mes, eventos), nil
}

func (s *Servico) Saude(ctx context.Context) error {
	if err := s.repo.Verificar(ctx); err != nil {
		return fmt.Errorf("verificar banco: %w", err)
	}

	return nil
}
