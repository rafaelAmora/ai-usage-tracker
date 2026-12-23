package repository

import (
	"context"
	"fmt"
	"time"

	"ai-usage-tracker/api/internal/service"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const formatoChave = "2006-01-02T15:04:05.000000000Z" //data de referencia

type itemEvento struct {
	PK          string    `dynamodbav:"pk"`
	SK          string    `dynamodbav:"sk"`
	EventID     string    `dynamodbav:"event_id"`
	DeveloperID string    `dynamodbav:"developer_id"`
	Tool        string    `dynamodbav:"tool"`
	Quantity    float64   `dynamodbav:"quantity"`
	CostUSD     float64   `dynamodbav:"cost_usd"`
	Timestamp   time.Time `dynamodbav:"timestamp"`
}

type DynamoDB struct {
	cliente *dynamodb.Client
	tabela  string
}

func Novo(cliente *dynamodb.Client, tabela string) *DynamoDB {
	return &DynamoDB{cliente: cliente, tabela: tabela}
}

func (r *DynamoDB) Salvar(ctx context.Context, evento service.Evento) error {
	item, err := attributevalue.MarshalMap(paraItem(evento)) //MarshalMap Converte Go para atributos DynamoDB.
	if err != nil {
		return fmt.Errorf("MarshalMap: %w", err)
	}

	_, err = r.cliente.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tabela),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("PutItem: %w", err)
	}

	return nil
}

func (r *DynamoDB) ListarRecentes(ctx context.Context, developerID string, limite int) ([]service.Evento, error) {
	resposta, err := r.cliente.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tabela),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: chaveParticao(developerID)},
		},
		ScanIndexForward: aws.Bool(false), //false = decrescente
		Limit:            aws.Int32(int32(limite)),
	})
	if err != nil {
		return nil, fmt.Errorf("Query dos eventos recentes: %w", err)
	}

	return paraEventos(resposta.Items)
}

func (r *DynamoDB) ListarPorMes(ctx context.Context, developerID, mes string) ([]service.Evento, error) {
	paginas := dynamodb.NewQueryPaginator(r.cliente, &dynamodb.QueryInput{
		TableName:              aws.String(r.tabela),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :mes)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":  &types.AttributeValueMemberS{Value: chaveParticao(developerID)},
			":mes": &types.AttributeValueMemberS{Value: mes + "-"},
		},
	})

	var itens []map[string]types.AttributeValue
	for paginas.HasMorePages() {
		pagina, err := paginas.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("Query dos eventos do mês: %w", err)
		}
		itens = append(itens, pagina.Items...)
	}

	return paraEventos(itens)
}

func (r *DynamoDB) Verificar(ctx context.Context) error {
	_, err := r.cliente.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.tabela),
	})
	if err != nil {
		return fmt.Errorf("DescribeTable: %w", err)
	}

	return nil
}

func chaveParticao(developerID string) string {
	return "DEV#" + developerID
}

func chaveOrdenacao(evento service.Evento) string {
	return evento.Timestamp.UTC().Format(formatoChave) + "#" + evento.EventID
}

func paraItem(evento service.Evento) itemEvento {
	return itemEvento{
		PK:          chaveParticao(evento.DeveloperID),
		SK:          chaveOrdenacao(evento),
		EventID:     evento.EventID,
		DeveloperID: evento.DeveloperID,
		Tool:        evento.Tool,
		Quantity:    evento.Quantity,
		CostUSD:     evento.CostUSD,
		Timestamp:   evento.Timestamp.UTC(),
	}
}

func paraEventos(itens []map[string]types.AttributeValue) ([]service.Evento, error) {
	var registros []itemEvento
	if err := attributevalue.UnmarshalListOfMaps(itens, &registros); err != nil { //UnmarshalListOfMaps Converte atributos DynamoDB para Go.
		return nil, fmt.Errorf("UnmarshalListOfMaps: %w", err)
	}

	eventos := make([]service.Evento, 0, len(registros))
	for _, registro := range registros {
		eventos = append(eventos, service.Evento{
			EventID:     registro.EventID,
			DeveloperID: registro.DeveloperID,
			Tool:        registro.Tool,
			Quantity:    registro.Quantity,
			CostUSD:     registro.CostUSD,
			Timestamp:   registro.Timestamp,
		})
	}

	return eventos, nil
}
