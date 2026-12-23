# Diário de uso de IA

## Ferramentas

| Ferramenta | Para que usei |
|---|---|
| Claude | Orientação durante a implementação, explicação de decisões técnicas, apoio na criação de código e testes e análise de erros encontrados.
| ChatGPT | Dúvidas de sintaxe de Go, como o funcionamento dos ponteiros |

## Como trabalhei

1. Analisei o enunciado com o auxílio do Claude para organizar os requisitos e dividir a implementação em etapas menores.
2. Segui uma etapa por vez, cada uma em sua branch.
3. Durante cada etapa, utilizei o Claude como apoio na implementação, esclarecimento de dúvidas e resolução de problemas. Também executava os comandos e testes para verificar se as alterações funcionavam.
4. Quando encontrava conceitos novos, buscava entender como funcionavam e fazia comparações com TypeScript, Express e React, tecnologias com as quais já tinha experiência.

## O que cada etapa me ajudou a entender

| Etapa | O que foi feito | O porquê |
|---|---|---|
| Tabela no DynamoDB | Script que cria a tabela quando o LocalStack fica pronto | O healthcheck só passa quando a tabela existe, então a API não sobe antes dela |
| Validação | Função que confere todas as regras e devolve todos os erros | `quantity` e `cost_usd` são ponteiros para diferenciar "não veio" de "veio zero" |
| Resumo mensal | Função que soma os eventos, separada do banco | Sem banco nem relógio, o teste usa valores calculados à mão |
| Acesso ao banco | `Query` por developer e por mês | A chave nasce das consultas, ao contrário do PostgreSQL. `Scan` leria a tabela inteira |
| Endpoints com Gin | Rotas, status e log | Só o handler conhece o Gin. O erro interno vai para o log, não para a resposta |
| Docker | Imagens em dois estágios e serviços em ordem | A imagem final leva só o programa pronto |
| Seed | 16 eventos válidos e 3 inválidos | O total de `dev-123` em novembro (57.19) serve para conferir o resumo |
| Service do Angular | Duas chamadas em paralelo com `forkJoin` | Um 404 significa "sem dados", então não é tratado como falha |
| Tela | Um estado por vez e busca com `switchMap` | Uma busca nova cancela a anterior, para a resposta atrasada não aparecer |
| Frontend no Docker | nginx entrega a tela e repassa `/api` | Para o navegador, tudo vem da mesma origem, sem CORS |

## Problemas que apareceram

### Erro de `rootDir` no `tsconfig.app.json`

- **O que aconteceu:** o VS Code acusou que o `rootDir` precisava ser definido.
- **Como percebi:** o erro apareceu no editor, e enviei a mensagem ao Claude.
- **Causa:** o projeto usa TypeScript 5.9, mas o VS Code analisa os arquivos com a versão
  6 embutida nele, que passou a exigir o campo.
- **Correção:** `"rootDir": "./src"` em `tsconfig.app.json` e `tsconfig.spec.json`.

### `seed.sh` sobrescrito

- **O que aconteceu:** a versão inicial do script ficou por cima da versão completa, e o
  arquivo passou a ter 2 dos 19 envios.
- **Como foi percebido:** durante a revisão das alterações no Git, o problema foi identificado com o auxílio do Claude, antes do commit.
- **Correção:** `git restore scripts/seed.sh`, que trouxe de volta a versão do commit.
- **O que ficou:** conferir `git status` e `git diff` antes de cada `git add`.

### Teste que precisa falhar

- **O que foi feito:** Para verificar a qualidade do teste, foi simulada uma alteração de 404 para 405 no service do Angular.
- **Resultado:** o teste do 404 falhou, como deveria. Um teste que nunca falha não prova nada.
