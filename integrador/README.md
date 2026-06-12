# Integrador — Notes App (Go + MongoDB)

Aplicação de anotações estilo Google Keep escrita em **Go**, persistindo em **MongoDB**. É a síntese dos três cursos: a aplicação web e o deploy vêm do curso 02, a fluência em Go do curso 01, e a modelagem + aggregation do curso 03 — com a sacada de **trocar o Postgres por MongoDB**.

## O que ele exercita de cada curso

| Curso | Aplicado aqui |
|-------|---------------|
| 01 Go a fundo | structs, interfaces, concorrência, camadas, graceful shutdown |
| 02 Go web/deploy | net/http 1.22, sessão/cookies, hash de senha, templates, email, Docker, Caddy+HTTPS, CI/CD |
| 03 MongoDB | modelagem de documentos, índices, Aggregation framework (`LabelStats`) |

## Arquitetura

```
cmd/notesapp        -> entrypoint (main)
internal/config     -> configuração via env
internal/models     -> User, Note (bson tags)
internal/repository -> Mongo: CRUD + índices + aggregation
internal/handlers   -> rotas (mux 1.22)
internal/...        -> session, mailer, middleware, services (a preencher)
web/                -> templates e estáticos
deploy/             -> docker, caddy, github-actions
```

## Rodando local

```bash
cd integrador
go mod download
docker compose -f deploy/docker/docker-compose.yml up --build
# ou sem docker, com um Mongo local:
MONGO_URI=mongodb://localhost:27017 go run ./cmd/notesapp
curl localhost:8080/healthz
```

## Roteiro de implementação (ordem sugerida)

1. **Auth**: cadastro/login, hash de senha (bcrypt), sessão por cookie.
2. **Verificação por email**: token + envio com domínio próprio.
3. **CRUD de notas**: criar, listar, editar, arquivar, labels.
4. **Captcha** no cadastro.
5. **Aggregation**: tela de estatísticas por label (`LabelStats` já pronto).
6. **Templates HTML** no lugar do JSON dos handlers stub.
7. **Docker + Caddy**: subir com HTTPS num domínio.
8. **CI/CD**: testes no PR, deploy no merge para `main`.

## Notas de migração Postgres -> MongoDB

- Sem migrations de schema; em vez disso, **índices** criados na inicialização (`ensureIndexes`).
- Relacionamentos por referência (`user_id`) — comparáveis a FKs.
- Labels como array no documento → consultas com `$unwind`/`$group`.
- `primitive.ObjectID` no lugar de `serial`/`uuid`.
