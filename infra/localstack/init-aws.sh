#!/bin/bash
set -euo pipefail

TABELA="${DYNAMODB_TABLE:-usage-events}"
REGIAO="${AWS_DEFAULT_REGION:-us-east-1}"

echo "Criando a tabela ${TABELA}..."

awslocal dynamodb create-table \
  --region "${REGIAO}" \
  --table-name "${TABELA}" \
  --attribute-definitions \
    AttributeName=pk,AttributeType=S \
    AttributeName=sk,AttributeType=S \
  --key-schema \
    AttributeName=pk,KeyType=HASH \
    AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST

echo "Tabela ${TABELA} criada."