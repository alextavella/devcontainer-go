# Go DevContainer

Aplicação Go simples configurada para desenvolvimento com DevContainer.

## ⚡ Início Rápido

```bash
# 1. Abra no VS Code
code .

# 2. Pressione F1 e selecione: "Dev Containers: Reopen in Container"

# 3. Aguarde a construção (primeira vez ~3-5 min)

# 4. A aplicação inicia automaticamente no container
# Acesse: http://localhost:8080
```

## 📁 Estrutura do Projeto

```
.
├── apps/
│   └── go-app/
│       ├── main.go         # Aplicação principal (servidor HTTP)
│       ├── models.go        # Modelos e serviços
│       ├── handlers.go     # Handlers HTTP
│       ├── go.mod          # Dependências Go
│       └── migrations/     # Migrations do banco de dados
├── .devcontainer/
│   └── devcontainer.json  # Configuração do DevContainer
├── docker-compose.yaml    # Configuração do Docker Compose
└── README.md              # Este arquivo
```

## 🚀 Executando a Aplicação

### Com DevContainer (Recomendado)

1. Abra o projeto no VS Code
2. Pressione `F1` → `Dev Containers: Reopen in Container`
3. A aplicação inicia automaticamente via `postStartCommand`
4. Acesse: `http://localhost:8080`

### Localmente (Sem Docker)

**Pré-requisitos:**
- Go 1.21+
- PostgreSQL 15+

**Passos:**

```bash
# 1. Criar banco de dados
createdb tododb

# 2. Executar migration
psql -d tododb -f apps/go-app/migrations/001_init.sql

# 3. Configurar variáveis de ambiente
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=tododb
export PORT=8080

# 4. Executar aplicação
cd apps/go-app
go mod download
go run .
```

## 🌐 Endpoints da API

### Endpoints Gerais

- **`GET /`** - Mensagem de boas-vindas
- **`GET /health`** - Health check (verifica conexão com banco)

### API de TODOs

#### Estrutura de um TODO

```json
{
  "id": 1,
  "title": "Minha tarefa",
  "description": "Descrição opcional",
  "completed": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### Endpoints Disponíveis

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| `GET` | `/api/todos` | Lista todos os TODOs (filtro: `?completed=true/false`) |
| `GET` | `/api/todos/{id}` | Obtém um TODO por ID |
| `POST` | `/api/todos` | Cria um novo TODO |
| `PUT/PATCH` | `/api/todos/{id}` | Atualiza um TODO |
| `DELETE` | `/api/todos/{id}` | Remove um TODO |

#### Exemplos

```bash
# Criar TODO
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Minha tarefa", "description": "Descrição"}'

# Listar todos
curl http://localhost:8080/api/todos

# Obter por ID
curl http://localhost:8080/api/todos/1

# Atualizar
curl -X PUT http://localhost:8080/api/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"completed": true}'

# Deletar
curl -X DELETE http://localhost:8080/api/todos/1
```

## 🛠️ Desenvolvimento

### Comandos Úteis

```bash
# Executar aplicação
cd apps/go-app
go run .

# Compilar
go build -o app .

# Testes
go test ./...

# Formatação
go fmt ./...

# Verificar código
go vet ./...
```

### Variáveis de Ambiente

A aplicação carrega automaticamente um arquivo `.env` se existir em `apps/go-app/`.

**Variáveis disponíveis:**

- `PORT` - Porta do servidor (padrão: `8080`)
- `DB_HOST` - Host do PostgreSQL (padrão: `localhost`, no container: `postgres`)
- `DB_PORT` - Porta do PostgreSQL (padrão: `5432`)
- `DB_USER` - Usuário (padrão: `postgres`)
- `DB_PASSWORD` - Senha (padrão: `postgres`)
- `DB_NAME` - Nome do banco (padrão: `tododb`)

### Banco de Dados

**PostgreSQL:**
- Host: `localhost` (ou `postgres` dentro do container)
- Porta: `5432`
- Usuário: `postgres`
- Senha: `postgres`
- Database: `tododb`

**Estrutura da tabela `todos`:**
- `id` (SERIAL) - Chave primária
- `title` (VARCHAR) - Título (obrigatório)
- `description` (TEXT) - Descrição (opcional)
- `completed` (BOOLEAN) - Status (padrão: false)
- `created_at` (TIMESTAMP) - Data de criação
- `updated_at` (TIMESTAMP) - Data de atualização

## 📦 Configuração do DevContainer

O DevContainer está configurado com:
- **Go** (imagem oficial)
- **PostgreSQL 15** (container separado)
- **Extensão Go** para VS Code (instalada automaticamente)
- **Porta 8080** encaminhada automaticamente
- **Aplicação inicia automaticamente** via `postStartCommand`

## 🔧 Troubleshooting

**Container não inicia:**
- Verifique se o Docker está rodando
- Reconstrua: `F1` → `Dev Containers: Rebuild Container`

**Porta já em uso:**
- Altere a porta em `docker-compose.yaml` e `devcontainer.json`

**Dependências não encontradas:**
```bash
cd apps/go-app
go mod download
go mod tidy
```

## 📝 Notas

- O container permanece em execução para desenvolvimento
- As alterações no código são refletidas imediatamente (hot reload)
- O PostgreSQL é inicializado automaticamente com o schema
- O banco de dados persiste em um volume Docker (`postgres_data`)
