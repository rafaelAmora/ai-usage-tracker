# AI Usage Tracker

Registra o consumo de ferramentas de IA (Devin, Copilot e Bedrock) e mostra o
resumo mensal por pessoa desenvolvedora.

**Tecnologias:** Go com Gin, DynamoDB (LocalStack), Angular 21 e Docker Compose.

## Como rodar

Pré-requisito: Docker com Docker Compose. No Windows, use o Git Bash.

```bash
git clone https://github.com/rafaelAmora/ai-usage-tracker.git
cd ai-usage-tracker
docker compose up -d --build
```

A tabela do DynamoDB é criada automaticamente. Espere os serviços subirem
(`docker compose ps`) e carregue os dados de exemplo:

```bash
bash scripts/seed.sh
```

- Tela: http://localhost:4200 (busque por `dev-123`, `dev-456` ou `dev-789`)
- API: http://localhost:8080

O LocalStack não guarda os dados: depois de `docker compose down`, rode o seed de novo.

## Como testar

Com Go 1.25+ e Node.js 24 instalados, a partir da raiz do projeto:

```bash
(cd api && go test ./...)
(cd frontend && npm ci && npm test -- --no-watch)
```

Os testes cobrem as regras de validação, o cálculo do resumo, os status dos
endpoints, o service do frontend e os estados da tela.

## Arquitetura

```text
Escrita:  curl ou seed.sh ──────────────► API (:8080) ──► DynamoDB no LocalStack (:4566)
Leitura:  navegador ──► nginx (:4200) ──► API (:8080) ──► DynamoDB no LocalStack (:4566)
```

| Pasta | Responsabilidade |
|---|---|
| `api/internal/handler` | HTTP: rotas do Gin, leitura do request, status e log |
| `api/internal/service` | Regras: validação e cálculo do resumo |
| `api/internal/repository` | Acesso ao DynamoDB |
| `api/internal/config` | Variáveis de ambiente |
| `frontend/src/app` | Tela, componentes e service que chama a API |

A API é configurada por variáveis de ambiente, já definidas no `docker-compose.yml`:

| Variável | Uso |
|---|---|
| `PORT` | Porta da API (padrão 8080) |
| `DYNAMODB_TABLE` | Nome da tabela (obrigatória) |
| `DYNAMODB_ENDPOINT` | Endereço do DynamoDB. Vazia, usa a AWS real |

## API

| Método e rota | Descrição | Status |
|---|---|---|
| `POST /events` | Registra um evento | 201, 400 |
| `GET /developers/{id}/events?limit=20` | Eventos, do mais recente ao mais antigo | 200, 400, 404 |
| `GET /developers/{id}/summary?month=2026-11` | Resumo do mês. Sem `month`, usa o mês corrente | 200, 400, 404 |
| `GET /health` | Saúde da API e do banco | 200, 503 |

### Evento válido

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```

Responde `201 Created` com o evento gravado.

### Evento inválido

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"abc","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
```

Responde `400 Bad Request` com todos os erros de uma vez:

```json
{
  "errors": [
    { "field": "event_id", "message": "deve ser um UUID no formato 8-4-4-4-12" },
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" }
  ]
}
```

### Resumo do mês

```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-11"
```

Com os dados do seed, a resposta é:

```json
{
  "developer_id": "dev-123",
  "month": "2026-11",
  "total_cost_usd": 57.19,
  "total_events": 4,
  "by_tool": {
    "bedrock": { "quantity": 52000, "cost_usd": 19.76, "events": 1 },
    "copilot": { "quantity": 120, "cost_usd": 4.8, "events": 1 },
    "devin": { "quantity": 14.5, "cost_usd": 32.63, "events": 2 }
  },
  "last_activity": "2026-11-27T16:45:00Z"
}
```

## Modelagem do DynamoDB

| Chave | Formato | Exemplo |
|---|---|---|
| `pk` (partition key) | `DEV#<developer_id>` | `DEV#dev-123` |
| `sk` (sort key) | `<timestamp UTC>#<event_id>` | `2026-11-05T09:15:00.000000000Z#00000000-...` |

- **Listar eventos:** `Query` na `pk`, com a `sk` em ordem decrescente e `Limit`.
- **Resumo do mês:** `Query` na `pk` com `begins_with(sk, "AAAA-MM-")`.
- Nenhuma consulta usa `Scan`.

### Por que essas chaves

Parti das consultas que a API precisa fazer. As duas leituras são sempre de uma
pessoa, então o developer é a partition key: os eventos dela ficam juntos e a
consulta não lê os das outras. As duas também dependem de data, então a sort key
começa com o timestamp. Como o DynamoDB já guarda os itens em ordem de sort key,
listar do mais recente é só ler de trás para frente, e buscar um mês é filtrar
pelo começo da chave.

O `event_id` fica no final porque dois eventos podem ter o mesmo horário. A data
tem sempre 9 casas decimais para que a ordem alfabética seja igual à cronológica.

## Decisões

- O mês é calculado em UTC, como nos exemplos do enunciado.
- Developer sem eventos no mês recebe 404 no resumo. A tela avisa que não houve
  consumo e ainda mostra os eventos recentes, se existirem.
- `limit` fora de 1 a 100 responde 400, em vez de ser ajustado em silêncio.
- `cost_usd` ausente é erro: tratar como zero esconderia um custo.
- JSON quebrado responde 400. Um campo com o tipo errado é informado junto com os
  outros erros do evento.
- A validação fica em uma função própria, sem as tags do Gin, para testar sem HTTP
  e devolver todos os erros em português.
- Erro interno responde 500 com mensagem genérica. O detalhe vai só para o log.
- O resumo é calculado na leitura. É mais simples e nunca diverge dos eventos.
- O nginx repassa `/api` para a API, então não foi preciso configurar CORS.
- Na tela, uma busca nova cancela a anterior, para uma resposta atrasada não
  aparecer no lugar errado.
- A imagem do LocalStack está fixada em 4.12, porque a `latest` exige token.

## Limitações e próximos passos

- **Evento duplicado:** reenviar um evento idêntico responde 201 e regrava o mesmo
  item, sem contar duas vezes. O mesmo `event_id` com outra data ou outro developer,
  porém, entra como evento novo. Eu resolveria com uma gravação condicional pelo
  `event_id`, na mesma transação do evento, respondendo 409.
- **Paginação:** a listagem devolve no máximo 100 eventos. Eu usaria a última chave
  lida pelo DynamoDB para gerar um `next_token`.
- **Autenticação:** qualquer pessoa consulta qualquer developer. Em produção, a API
  validaria um token e limitaria o acesso.
- **Valores em `float64`**, arredondados no resumo. Em produção, usaria centavos inteiros.
- **Testes de integração:** o acesso ao DynamoDB não tem teste automático; os testes
  usam um repositório em memória. O próximo passo seria rodá-los contra o LocalStack.
- **CI:** falta um pipeline que rode testes e build a cada push.
- O seletor de mês funciona melhor em Chrome e Edge.

## Uso de IA

Usei duas ferramentas:

- **Claude:** utilizei como apoio para organizar os requisitos, estruturar as etapas de implementação, 
esclarecer decisões técnicas, desenvolver funcionalidades e analisar erros.
- **ChatGPT:** utilizei principalmente para esclarecer dúvidas sobre tecnologias novas para mim, como a sintaxe de Go, 
o funcionamento dos ponteiros, Gin, Angular, DynamoDB com LocalStack e Docker Compose.

Trabalhei em uma etapa por vez, utilizando branches para organizar as funcionalidades. Durante o processo, 
acompanhava as alterações, executava os comandos e testes, verificava os resultados e buscava entender as decisões técnicas, fazendo comparações com o que já conhecia de TypeScript, Express e React.

Um exemplo de problema encontrado foi uma configuração no `tsconfig.app.json` que gerava um alerta no VS Code. 
Investiguei a mensagem com o auxílio do Claude e a solução foi declarar o `rootDir` nos arquivos de configuração do TypeScript.

O diário completo está em [docs/uso-de-ia.md](docs/uso-de-ia.md).
