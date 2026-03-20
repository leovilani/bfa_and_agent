# BFA em Go + IA Generativa

Este projeto implementa um desafio técnico com foco em backend resiliente e agentes de IA generativa. A arquitetura foi separada em dois serviços:

- um BFA em Go, responsável por expor a API HTTP, buscar dados do cliente e orquestrar a chamada ao agente;
- um agente em Python, responsável por analisar o contexto do cliente com LangGraph e enriquecer a resposta com um RAG simples baseado em arquivo local.

No estado atual, o BFA usa dados mockados para perfil e transações e integra com o agente por HTTP. O agente possui um workflow simples com etapas de planejamento, recuperação de contexto, análise do cliente e composição de resposta.

Observação: a massa de dados mockada utilizada no BFA e o RAG para base de conhecimento foram gerados com apoio de IA, apenas para fins de simulação do desafio, sem relação com dados reais.

O agente em Python foi testado com a API do Gemini, usando a chave configurada na variável de ambiente `GEMINI_API_KEY`.

## Arquitetura Atual

### BFA

O BFA está organizado em camadas simples:

- `routes`: definição dos endpoints HTTP;
- `usecase`: orquestração principal da busca de dados e chamada ao agente;
- `repository`: acesso aos mocks de dados e ao endpoint HTTP do agente;
- `dto`: contratos de entrada e saída entre camadas.

Endpoint principal:

- `GET /v1/assistant/:userId`

Health check:

- `GET /healthz`

### Agent

O agente em Python expõe:

- `POST /v1/agent`
- `GET /healthz`

O fluxo do agente usa LangGraph com as etapas:

1. `plan`
2. `retrieve_context`
3. `analyze_customer`
4. `compose_response`

O RAG atual é propositalmente simples e usa um arquivo local em `agent/rag/knowledge_base.txt`.

## Usuários de Teste

O BFA usa três clientes mockados que podem ser consultados pelo endpoint `GET /v1/assistant/:userId`:

1. `001` - `Loja Avenida Ltda`
   Perfil de varejo em São Paulo, risco médio, bom volume de vendas e despesas relevantes com fornecedores e folha.
2. `002` - `Metalurgica Horizonte`
   Perfil industrial em Campinas, risco baixo, faturamento mais alto e fluxo de caixa mais estável.
3. `003` - `Distribuidora Nova Rota`
   Perfil de logística em Belo Horizonte, risco alto, saldo menor e maior pressão de caixa no período.

## Como Rodar

### Opção 1: Docker Compose

Crie um arquivo `.env` na raiz do projeto com:

```env
GEMINI_API_KEY=sua_chave_do_gemini
MODEL=gemini-2.0-flash
```

Para obter sua chave da API Gemini:

1. Acesse o Google AI Studio: `https://aistudio.google.com/`
2. Entre com sua conta Google e abra a área de `Get API key`.
3. Crie uma nova chave em um projeto disponível ou use a chave padrão criada pelo AI Studio.
4. Copie a chave gerada e preencha `GEMINI_API_KEY` no `.env`.

Depois execute:

```bash
docker compose up --build
```

Serviços esperados:

- BFA: `http://localhost:8080`
- Agent: `http://localhost:8000`

Health checks:

- BFA: `GET http://localhost:8080/healthz`
- Agent: `GET http://localhost:8000/healthz`

### Opção 2: Rodando Localmente

#### BFA em Go

Na raiz do projeto:

```bash
go run ./src
```

O BFA sobe na porta `8080`.

Por padrão, ele tenta chamar o agente em:

```env
AGENT_URL=http://localhost:8000/v1/agent
```

#### Agent em Python

Com o ambiente virtual ativado, instale as dependências:

```bash
pip install -r agent/requirements.txt
```

Configure as variáveis necessárias:

```env
GEMINI_API_KEY=sua_chave_do_gemini
MODEL=gemini-2.0-flash
```

Depois execute:

```bash
uvicorn agent.app:app --host 0.0.0.0 --port 8000
```

O agente sobe na porta `8000`.

## Como Testar

### Testes do BFA

Para executar os testes em Go:

```bash
go test ./...
```

Os testes atuais cobrem:

- o use case principal do BFA;
- o repository HTTP que chama o agente;
- as rotas HTTP principais com `httptest`.

### Teste Básico do Agente

Foi adicionado um teste simples em Python para validar:

- que o caminho da base de conhecimento existe;
- que o endpoint `POST /v1/agent` responde corretamente com o grafo mockado.

Para executar:

```bash
.venv\Scripts\python.exe -m unittest agent.tests.test_agent_app -v
```

## Estrutura do Projeto

```text
src/
  main.go
  assistant/
    dto/
    mockdata/
    repository/
    routes/
    usecase/
    utils/

agent/
  app.py
  langgraph/
    agent_usecase.py
    graph.py
    state.py
    __init__.py
  models/
    request_model.py
    response_model.py
  rag/
    knowledge_base.txt
  utils/
    logger.py
  tests/
    test_agent_app.py
```

## Estado Atual

O projeto atualmente entrega:

- BFA em Go com rota principal e health check;
- integração HTTP entre BFA e agente;
- mocks locais para dados de cliente;
- agente em Python com LangGraph;
- RAG simples baseado em arquivo local;
- setup com Docker Compose;
- testes automatizados para o BFA;
- teste básico do agente em Python.

Alguns requisitos mais avançados do desafio ainda podem ser evoluídos depois, como observabilidade completa, retry/backoff, circuit breaker, cache TTL e métricas mais detalhadas.
