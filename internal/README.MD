# Gateway de Pagamento - API Gateway (Go)

Este é o microsserviço API Gateway desenvolvido em Go, parte do projeto Gateway de Pagamento criado durante a [Imersão Full Stack & Full Cycle](https://imersao.fullcycle.com.br/evento/). Ele atua como ponto de entrada para o sistema, gerenciando contas e faturas.

## Aviso Importante

Este projeto foi desenvolvido exclusivamente para fins didáticos como parte da Imersão Full Stack & Full Cycle. Ele não deve ser usado em um ambiente de produção sem as devidas adaptações e testes.

## Sobre o Projeto

O Gateway de Pagamento é um sistema distribuído composto pelos seguintes componentes:

*   **Frontend em Next.js:** A interface web para os usuários.
*   **API Gateway em Go (este repositório):** Responsável por gerenciar contas, faturas e rotear as requisições para os serviços adequados.
*   **Sistema de Antifraude em Nest.js:** Um microsserviço para analisar transações e detectar possíveis fraudes.
*   **Apache Kafka:** Um sistema de mensageria para comunicação assíncrona entre os serviços, principalmente para o envio de transações para o sistema de antifraude e para receber as respostas.

## Status Atual do Projeto

Até o momento, as seguintes funcionalidades estão implementadas:

*   **Gerenciamento de Contas:**
    *   Criação de contas
    *   Consulta de dados de contas
*   **Sistema de Faturas (Invoices):**
    *   Criação de novas faturas
    *   Processamento automático de pagamentos
    *   Validação de limites (faturas com valor acima de R$ 10.000 ficam pendentes para aprovação manual)
    *   Consulta de dados de uma fatura específica
    *   Listagem de todas as faturas de uma conta
    *   Atualização automática do saldo da conta após o processamento de um pagamento.

Funcionalidades pendentes:

*   **Integração com Apache Kafka:**
    *   Envio de transações para o microsserviço de antifraude.
    *   Consumo de respostas do serviço de antifraude.
*   **Processamento de Pagamentos baseado na Análise de Fraude:**
    *   Implementar o fluxo completo de aprovação ou recusa de pagamentos baseado na análise do serviço de antifraude.

## Pré-requisitos

*   [Go](https://golang.org/doc/install) 1.21 ou superior
*   [Docker](https://www.docker.com/get-started)
    *   Para Windows: [WSL2](https://docs.docker.com/desktop/windows/wsl/) é necessário
*   [golang-migrate](https://github.com/golang-migrate/migrate)
    *   Instalação: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`
*   [Extensão REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) (opcional, para testes)

## Setup do Projeto

1.  Clone o repositório:
bash git clone https://github.com/AndreLuisdaSilva/GatewayGOnestJs.git cd gatewaypagar

2.  Configure as variáveis de ambiente:


bash cp .env.example .env

3.  Inicie o banco de dados:


bash docker compose up -d

4.  Execute as migrations:


bash migrate -path /home/user/gatewaypagar/migrations -database "postgresql://postgres:postgres@localhost:5432/gateway?sslmode=disable" up


5.  Execute a aplicação:


bash go run cmd/app/main.go

## API Endpoints

### Gerenciamento de Contas

#### Criar Conta


http POST /accounts Content-Type: application/json

{ "name": "John Doe", "email": "john@doe.com" }

Retorna os dados da conta criada, incluindo o `API Key` para autenticação.

#### Consultar Conta


http GET /accounts X-API-Key: {api_key}

Retorna os dados da conta associada ao `API Key`.

### Gerenciamento de Faturas

#### Criar Fatura


http POST /invoice Content-Type: application/json X-API-Key: {api_key}

{ "amount": 100.50, "description": "Compra de produto", "payment_type": "credit_card", "card_number": "4111111111111111", "cvv": "123", "expiry_month": 12, "expiry_year": 2025, "cardholder_name": "John Doe" }

Cria uma nova fatura e processa o pagamento. Faturas acima de R$ 10.000 ficam pendentes para análise manual.

#### Consultar Fatura


http GET /invoice/{id} X-API-Key: {api_key}

Retorna os dados de uma fatura específica.

#### Listar Faturas


http GET /invoice X-API-Key: {api_key}

Lista todas as faturas da conta.

## Testando a API

O projeto inclui um arquivo `test.http` que pode ser usado com a extensão REST Client do VS Code. Este arquivo contém:

*   Variáveis globais pré-configuradas.
*   Exemplos de todas as requisições.
*   Captura automática do `API Key` após a criação da conta.

Para usar:

1.  Instale a extensão [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) no VS Code.
2.  Abra o arquivo `test.http`.
3.  Clique em "Send Request" acima de cada requisição.