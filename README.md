# Cartão de visitas na web

Meu primeiro servidor em Go: uma página sobre mim e uma pequena API em JSON.
É o projeto da Fase 1 do meu plano de estudos de backend.

## Rotas

| Rota | O que devolve |
|---|---|
| `GET /` | A página HTML sobre mim |
| `GET /api/sobre` | Um JSON com meu nome, cargo e o que estou estudando |
| `GET /api/saude` | `{"status": "ok"}`, para saber se o servidor está no ar |
| Qualquer outra | 404 |

## Como rodar

Precisa do Go 1.22 ou mais novo.

```bash
go run .
```

O servidor sobe na porta 8080. Para usar outra porta:

```bash
PORTA=3000 go run .
```

## Como testar

```bash
curl -i localhost:8080/api/saude
curl -i localhost:8080/api/sobre
```