# Curso 03 — MongoDB do básico ao avançado (c/ Mongoose e projetos)

NoSQL orientado a documentos, da teoria ao Aggregation framework, com Node, Express, Handlebars, Vue.js e Mongoose. 20+ exercícios divididos em fixação e desafios, mais dois projetos completos.

## Objetivos
- MongoDB do básico ao avançado
- CRUD completo
- Tipos de dados e relacionamentos (1:1, 1:N, N:N)
- Queries em arrays e documents, operadores diversos
- Índices
- Aggregation framework
- Mongoose
- Aplicações com Node + Express + (MongoDB nativo | Mongoose)

## Exercícios

`exercicios/01-fixacao/` — consolidar cada conceito (CRUD, operadores, índices).
`exercicios/02-desafios/` — problemas mais difíceis (aggregation, relacionamentos, modelagem).

Sugestão de cobertura mínima:
- CRUD em collection única
- find com filtros, projeção, sort, limit
- update operators (`$set`, `$inc`, `$push`, `$pull`)
- queries em arrays e subdocumentos
- relacionamentos por referência e embedding
- índices simples e compostos
- pipelines de aggregation (`$match`, `$group`, `$lookup`, `$project`)

## Projetos

### projeto-node-handlebars
Driver nativo do Node para MongoDB + Express + Handlebars. CRUD server-side renderizado.

```bash
cd projeto-node-handlebars
npm install
npm run dev
```

### projeto-vue-mongoose
MongoDB + Express + Vue.js + Mongoose. Modelagem com Mongoose, API REST no back e SPA no front.

```bash
cd projeto-vue-mongoose
npm install        # back
npm run dev        # API
# front em pasta própria, ver README local
```

> O conhecimento de modelagem e aggregation daqui alimenta o **integrador**, que persiste em MongoDB a partir do Go.
