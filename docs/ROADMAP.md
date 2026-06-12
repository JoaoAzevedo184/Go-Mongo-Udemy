# Roadmap de estudos

Marque `[x]` ao concluir. Sugestão de ordem: 01 → 02 → 03 → integrador.

## Curso 01 — Go a fundo (rede social)

### Exercícios
- [ ] 01-sintaxe-tipos — variáveis, constantes, tipos, zero values
- [ ] 02-controle-fluxo — if/switch/for, defer
- [ ] 03-funcoes — múltiplos retornos, variádicas, closures
- [ ] 04-structs-metodos — structs, embedding, receivers
- [ ] 05-interfaces — interfaces, type assertion, type switch
- [ ] 06-erros — error wrapping, errors.Is/As, panic/recover
- [ ] 07-goroutines-channels — concorrência, select, sync, WaitGroup
- [ ] 08-cli-app — aplicação de linha de comando
- [ ] 09-rest-api — API robusta e escalável

### Projeto
- [ ] Rede social: cadastro, posts, seguidores, feed (CLI + API)

## Curso 02 — Go web ponta a ponta (clone do Keep)

### Exercícios
- [ ] 01-net-http — servidor, handlers, ResponseWriter
- [ ] 02-roteamento-1.22 — novo mux com métodos e path params
- [ ] 03-templates-html — html/template, layouts, partials
- [ ] 04-cookies-sessao — cookies, gerenciamento de sessão
- [ ] 05-hash-senhas — geração de chaves seguras, bcrypt
- [ ] 06-auth-usuarios — cadastro e login
- [ ] 07-postgres — conexão, pool, queries
- [ ] 08-migrations — controle de schema
- [ ] 09-envio-email — envio de email com Go via domínio próprio
- [ ] 10-captcha — captcha em página de cadastro

### Infra
- [ ] Docker (app + Postgres em containers)
- [ ] Caddy como reverse proxy + Let's Encrypt (HTTPS)
- [ ] Domínio público personalizado
- [ ] CI/CD com GitHub Actions

### Projeto
- [ ] Clone do Google Keep implantado em VPS com HTTPS

## Curso 03 — MongoDB + Mongoose

### Teoria/exercícios
- [ ] Gerenciamento de bancos e collections
- [ ] CRUD completo
- [ ] Tipos de dados
- [ ] Relacionamentos: One-to-One, One-to-Many, Many-to-Many
- [ ] Queries em arrays e documents
- [ ] Índices
- [ ] Aggregation framework
- [ ] Operadores de query diversos
- [ ] 01-fixacao (10+ exercícios)
- [ ] 02-desafios (10+ exercícios)

### Projetos
- [ ] Projeto driver nativo: Node + Express + MongoDB + Handlebars
- [ ] Projeto Mongoose: Node + Express + Vue + Mongoose (CRUD completo, API + front)

## Integrador — Notes App (Go + MongoDB)

- [ ] Modelagem de dados no Mongo (users, notes)
- [ ] net/http 1.22 + roteamento
- [ ] Auth com sessão/cookies + hash de senha
- [ ] Templates HTML
- [ ] Envio de email (verificação de conta)
- [ ] Aggregation para estatísticas/labels
- [ ] Dockerfile + docker-compose (app + Mongo)
- [ ] Caddy + HTTPS
- [ ] Pipeline CI/CD
- [ ] Deploy em VPS
