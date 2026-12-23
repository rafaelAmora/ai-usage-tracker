#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
falhas=0

enviar() {
  local esperado="$1" descricao="$2" corpo="$3" resposta status
  resposta=$(curl -s -w '\n%{http_code}' -X POST "$API_URL/events" \
    -H 'Content-Type: application/json' -d "$corpo")
  status="${resposta##*$'\n'}"
  if [[ "$status" == "$esperado" ]]; then
    echo "[ok]    $status  $descricao"
  else
    echo "[FALHA] $status (esperado $esperado)  $descricao"
    falhas=$((falhas + 1))
  fi
  if [[ "$status" == 400 ]]; then echo "        ${resposta%$'\n'*}"; fi
}

minutos_atras() {
  local segundos=$(( $(date +%s) - $1 * 60 ))
  date -u -d "@$segundos" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null ||
    date -u -r "$segundos" +%Y-%m-%dT%H:%M:%SZ
}

valido() {
  local id
  id=$(printf '00000000-0000-4000-8000-%012d' "$1")
  enviar 201 "$2 $3 $6" "{\"event_id\":\"$id\",\"developer_id\":\"$2\",\"tool\":\"$3\",\"quantity\":$4,\"cost_usd\":$5,\"timestamp\":\"$6\"}"
}

valido 1 dev-123 devin 10.5 23.63 2026-11-05T09:15:00Z
valido 2 dev-123 copilot 120 4.80 2026-11-12T14:00:00Z
valido 3 dev-123 bedrock 52000 19.76 2026-11-20T18:30:00Z
valido 4 dev-123 devin 4 9.00 2026-11-27T16:45:00Z
valido 5 dev-123 devin 6 13.50 2026-10-08T10:00:00Z
valido 6 dev-123 copilot 80 3.20 2026-10-21T11:30:00Z
valido 7 dev-456 copilot 200 8.00 2026-11-10T13:00:00Z
valido 8 dev-456 bedrock 30000 11.40 2026-11-18T15:20:00Z
valido 9 dev-456 bedrock 15000 5.70 2026-10-15T09:00:00Z
valido 10 dev-789 devin 3.5 7.88 2026-11-25T17:10:00Z
valido 11 dev-789 copilot 45 1.80 2026-10-30T12:00:00Z

valido 12 dev-123 devin 2 4.50 "$(minutos_atras 60)"
valido 13 dev-123 copilot 15 0.60 "$(minutos_atras 30)"
valido 14 dev-123 bedrock 8000 3.04 "$(minutos_atras 10)"
valido 15 dev-456 devin 1.5 3.38 "$(minutos_atras 45)"
valido 16 dev-789 bedrock 5000 1.90 "$(minutos_atras 20)"

enviar 400 "inválido: ferramenta e quantidade" '{"event_id":"00000000-0000-4000-8000-000000000101","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-11-05T09:15:00Z"}'
enviar 400 "inválido: ID e data" '{"event_id":"abc","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2099-01-01T00:00:00Z"}'
enviar 400 "inválido: evento vazio" '{}'

if (( falhas > 0 )); then
  echo "$falhas envio(s) com resultado inesperado."
  exit 1
fi
echo "Seed concluído."
