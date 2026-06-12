# Curso 02 — Aplicação web Go ponta a ponta

Do zero ao deploy: aplicação de anotações estilo **Google Keep** com `net/http`, Postgres, migrations, Docker, HTTPS via Caddy + Let's Encrypt, e CI/CD com GitHub Actions, rodando numa VPS com domínio próprio.

## Objetivos
- `net/http` e o novo roteador do Go 1.22
- Templates HTML, cookies e gerenciamento de sessão
- Geração de chaves seguras e armazenamento correto de senhas
- Cadastro e autenticação de usuários
- Persistência em PostgreSQL + migrations
- Envio de email com domínio próprio
- Captcha contra bots
- Containers Docker (app + banco)
- Caddy como reverse proxy com HTTPS automático
- Esteira CI/CD com GitHub Actions

## Exercícios

| Pasta | Tema |
|-------|------|
| 01-net-http | servidor, handlers, ResponseWriter/Request |
| 02-roteamento-1.22 | mux novo: `GET /path/{id}` |
| 03-templates-html | layouts, partials, dados dinâmicos |
| 04-cookies-sessao | cookies seguros, store de sessão |
| 05-hash-senhas | chaves seguras, bcrypt/argon2 |
| 06-auth-usuarios | fluxo de cadastro + login |
| 07-postgres | conexão, pool, queries parametrizadas |
| 08-migrations | versionamento de schema |
| 09-envio-email | SMTP com domínio próprio |
| 10-captcha | captcha na página de cadastro |

## Projeto: Keep Clone

`projeto-keepclone/` — a aplicação completa do curso.

## Infra

`infra/`
- `docker/` — Dockerfile + docker-compose (app + Postgres)
- `caddy/` — Caddyfile com HTTPS automático
- `ci-cd/` — workflows do GitHub Actions

> No **projeto integrador** essa mesma aplicação é reescrita trocando Postgres por MongoDB.
