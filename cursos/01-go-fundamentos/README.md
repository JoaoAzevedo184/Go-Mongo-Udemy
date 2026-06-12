# Curso 01 — Go a fundo

Curso de 150+ aulas cobrindo a linguagem em profundidade, fechando com uma **rede social** que aplica tudo na prática (CLI + API). Inclui também noções de HTML/CSS/JS e bancos relacionais.

## Objetivos
- Dominar fundamentos da linguagem em profundidade
- Go para front-end e back-end
- Concorrência prática (goroutines, channels, select)
- Aplicação de linha de comando
- API robusta e escalável com boas práticas

## Exercícios

| Pasta | Tema |
|-------|------|
| 01-sintaxe-tipos | variáveis, constantes, tipos, conversões |
| 02-controle-fluxo | if, switch, for, defer |
| 03-funcoes | múltiplos retornos, variádicas, closures |
| 04-structs-metodos | structs, embedding, receivers ponteiro/valor |
| 05-interfaces | interfaces, type switch, polimorfismo |
| 06-erros | wrapping, errors.Is/As, panic/recover |
| 07-goroutines-channels | concorrência, sync, WaitGroup, mutex |
| 08-cli-app | aplicação CLI com flags/subcomandos |
| 09-rest-api | API REST com net/http |

Cada pasta tem seu `main.go` e um `README.md` com o enunciado.

## Projeto: Rede Social

`projeto-rede-social/` — usuários, posts, seguidores e feed. Versão CLI primeiro, depois exposta como API. Aplica structs, interfaces, concorrência (feed assíncrono) e camadas (handler → service → repo em memória).

```bash
cd projeto-rede-social
go run ./cmd/api      # sobe a API
go run ./cmd/cli      # versão linha de comando
```
