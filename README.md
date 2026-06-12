# go-mongo-fullstack-lab

Monorepo de estudos combinando três cursos da Udemy: dois de **Go** (fundamentos + web/deploy) e um de **MongoDB/Mongoose**. Cada curso tem trilha própria de exercícios e projetos; ao final há um **projeto integrador** que une Go + MongoDB numa aplicação web completa, conteinerizada e com CI/CD.

## Estrutura

```
go-mongo-fullstack-lab/
├── cursos/
│   ├── 01-go-fundamentos/      # Go a fundo + projeto rede social (CLI + API)
│   ├── 02-go-web-deploy/       # net/http, Postgres, Docker, Caddy, CI/CD (Keep clone)
│   └── 03-mongodb-mongoose/    # NoSQL, CRUD, Aggregation, Node/Express/Vue
├── integrador/                 # Notes App: Go + MongoDB + Docker + Caddy + GH Actions
└── docs/                       # Roadmap, decisões de arquitetura, anotações gerais
```

## Mapa dos cursos

| # | Curso | Stack | Projeto final |
|---|-------|-------|---------------|
| 01 | Go completo (150+ aulas) | Go puro, concorrência, CLI, API | Rede social |
| 02 | Aplicação web Go ponta a ponta | net/http 1.22, Postgres, migrations, Docker, Caddy, CI/CD | Clone do Google Keep |
| 03 | MongoDB do básico ao avançado | MongoDB, Mongoose, Node, Express, Vue, Handlebars | Dois CRUDs completos |

## Projeto integrador

**Notes App** — aplicação de anotações estilo Keep escrita em **Go**, usando **MongoDB** como persistência (no lugar do Postgres do curso 02), provando que você consegue trocar a camada de dados. Reúne: net/http 1.22, autenticação com sessão/cookies, hash de senha, templates HTML, envio de email, Docker, Caddy + HTTPS e pipeline CI/CD. Veja `integrador/README.md`.

## Como usar

1. Trabalhe um curso por vez, em ordem.
2. Cada exercício é uma pasta isolada — rode `go run .` ou siga o README local.
3. Marque progresso em `docs/ROADMAP.md`.
4. Só comece o integrador depois de fechar os três projetos finais.

## Pré-requisitos de ambiente

- Go 1.22+
- Docker + Docker Compose
- Node.js 18+ (apenas curso 03)
- MongoDB (local ou container)
- Conta no GitHub (Actions)
