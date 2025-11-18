# Gateway de Pagamento - Frontend (Next.js)

Este é o frontend desenvolvido em Next.js, parte do projeto Gateway de Pagamento criado durante a [Imersão Full Stack & Full Cycle](https://imersao.fullcycle.com.br).

## Aviso Importante

Este projeto foi desenvolvido exclusivamente para fins didáticos como parte da Imersão Full Stack & Full Cycle.

## Demonstração Geral do Projeto

Este projeto representa o Gateway de Pagamento, um sistema distribuído composto por:

- Frontend desenvolvido com Next.js (este repositório)
- API Gateway construída em Go
- Serviço de Antifraude implementado em Nest.js
- Comunicação assíncrona via Apache Kafka


## Requisitos Necessários

- Docker instalado

## Importante!

⚠️ Certifique-se de iniciar o serviço go-gateway antes de subir este frontend, pois ele depende da rede Docker criada por esse serviço para funcionar corretamente.

## Como Executar o Projeto

1. Faça o clone do repositório:
```bash
git clone https://github.com/AndreLuisdaSilva/GatewayGOnestJs.git
cd gatewaypagar
```

2. Verifique se o serviço go-gateway.

3. Suba os containers utilizando o Docker Compose:
```bash
docker-compose up -d
```

4. Conecte a aplicação dentro do container:
```bash
docker-compose exec nextjs bash
npm run dev
```

O frontend estará disponível em `http://localhost:3000`.

## Funcionalidades

### Sistema de Autenticação
- Exibição de todas as faturas registradas

- Visualização detalhada de cada transação

- Criação de novas faturas (pagamentos)

- Exibição de status com cores: verde (aprovado), amarelo (pendente), vermelho (rejeitado)

### Navegação e Telas

- A aplicação conta com quatro telas principais:

- Tela de Login – Campo para inserção da API Key

- Dashboard de Faturas – Lista geral das transações realizadas

- Detalhes da Fatura – Visualização completa de uma fatura selecionada

- Nova Fatura – Formulário para cadastrar e processar um novo pagamento

- Há também uma barra de navegação fixa com o título “Full Cycle Gateway” e opção de logout.

## Interface de Usuário

O frontend possui 4 telas principais:

1. **Login** - Entrada da API Key para autenticação
2. **Listagem de Faturas** - Visão geral de todas as transações
3. **Detalhes da Fatura** - Informações completas de uma transação
4. **Criação de Fatura** - Formulário para processamento de um novo pagamento

Todas as telas incluem uma barra de navegação superior que exibe "Gateway" e um botão de logout.

## Integração com o Backend

- O frontend se comunica diretamente com a API Gateway para:

- Autenticar a chave de API

- Cadastrar e recuperar faturas

- Buscar detalhes de transações específicas

- Utilizar revalidação de tags para atualizações em tempo real

## Regras de Processamento

- Pagamentos acima de R$ 10.000 entram automaticamente em análise, com status “pendente”

- Valores menores são processados de imediato

- O status é destacado por cores, facilitando a leitura rápida

## Ambiente de Desenvolvimento

Durante o desenvolvimento, os arquivos do projeto são sincronizados com o container por meio de volumes Docker, permitindo atualização instantânea ao salvar as alterações.

## Tecnologias Utilizadas

- Next.js 15 com App Router
- Tailwind CSS para estilos modernos e responsivos
- TypeScript para tipagem estática
- Server Components e Server Actions
- Shadcn UI para construção de interface

O projeto adota práticas recomendadas do ecossistema Next.js e React, priorizando Server Components e utilizando Client Components apenas quando necessário para interações dinâmicas.

