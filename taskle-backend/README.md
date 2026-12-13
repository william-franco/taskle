# Taskle Backend

API REST em Go que espelha o `TaskleBackend` (.NET). Gerenciamento de tarefas com autenticação JWT e sincronização offline (last-write-wins).

Projeto irmão do [`TaskleBackend`](../TaskleBackend) (.NET), mantido sem alterações. Mesmos endpoints, contrato JSON em camelCase, JWT (HS256) com refresh token, senhas com bcrypt, SQLite e Swagger.

## Stack

| Item | Tecnologia |
|------|------------|
| Linguagem | Go 1.26 |
| Roteamento | Chi v5 + `go-chi/cors` |
| Banco | SQLite (`modernc.org/sqlite`, sem CGO) |
| Auth | `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt` |
| Swagger | `swaggo/swag` v1.16.4 + `http-swagger/v2` (somente com `APP_ENV=development`) |
| Logs | `log/slog` (`LOG_FORMAT=json` ou `text`) |

## Executar

```bash
go run ./cmd/api                  # http://localhost:8080
APP_ENV=development PORT=8093 go run ./cmd/api
```

Com Docker/Kiri: `docker compose up -d` (porta `8093`).

## Configuração (variáveis de ambiente)

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta HTTP |
| `APP_ENV` | vazio | `development` libera Swagger e CORS para qualquer origem |
| `CORS_ALLOWED_ORIGINS` | vazio | Origens permitidas fora de `development` (separadas por vírgula) |
| `LOG_FORMAT` | `text` | `json` para logs estruturados |
| `DATABASE_PATH` | `taskle.db` | Arquivo SQLite (criado automaticamente, com migração e seed) |
| `JWT_KEY` | valor de desenvolvimento | **Troque em produção** |
| `JWT_ISSUER` / `JWT_AUDIENCE` | nome do projeto | Emissor e audiência do token |
| `JWT_EXPIRES_MINUTES` | `60` | Validade do access token |
| `JWT_REFRESH_EXPIRES_DAYS` | `7` | Validade do refresh token |

## Endpoints

Erros seguem `{"message": "..."}`. Rotas sob `/api/v1` exigem `Authorization: Bearer <token>`, exceto as de autenticação e as indicadas como públicas.

| Método | Rota | Descrição |
|--------|------|-----------|
| `POST` | `/api/v1/auth/register` | Cadastro; retorna tokens e usuário |
| `POST` | `/api/v1/auth/login` | Login |
| `POST` | `/api/v1/auth/refresh` | Rotaciona o refresh token |
| `POST` | `/api/v1/auth/logout` | Revoga o refresh token |
| `GET` | `/api/v1/auth/me` | Perfil do usuário autenticado |
| `GET` | `/api/v1/tasks` | Lista tarefas do usuário |
| `POST` | `/api/v1/tasks` | Cria tarefa |
| `GET` | `/api/v1/tasks/{id}` | Detalhe da tarefa |
| `PUT` | `/api/v1/tasks/{id}` | Atualiza tarefa (ignora alterações antigas via clientUpdatedAt) |
| `DELETE` | `/api/v1/tasks/{id}` | Remove tarefa |

## Testes

```bash
make test          # go test ./... -race -count=1
make swagger       # regenera docs/ (exige swag instalado)
make smoke         # smoke E2E com o servidor rodando (BASE_URL)
```

Os testes E2E sobem o roteador completo com SQLite em memória via `httptest`.

## Estrutura

```
cmd/api/              # main: config, banco, migração, servidor
internal/config/      # variáveis de ambiente
internal/database/    # conexão SQLite e schema
internal/model/       # entidades e DTOs JSON
internal/auth/        # JWT, refresh token e bcrypt
internal/store/       # consultas SQL
internal/handler/     # handlers HTTP (com anotações Swagger)
internal/middleware/  # CORS, log de acesso e autenticação
internal/router/      # rotas e testes E2E
docs/                 # Swagger gerado
```

## Diferenças em relação ao .NET

- Migrações EF Core foram traduzidas para SQL (`CREATE TABLE IF NOT EXISTS`); o arquivo SQLite não é compartilhado com o projeto .NET.
- Datas são gravadas como texto ISO UTC de largura fixa; preços como `REAL`.
- Docker usa imagem `distroless` com `/data` gravável para o banco.
