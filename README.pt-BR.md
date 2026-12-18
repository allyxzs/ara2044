# ARA 2044 · Designer de Humano no Circuito

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**A autonomia passa por um portão humano.**

Um agente ARA local-first. Roda só na sua máquina, com zero dependências e sem rede externa.

## O que faz

Decida onde humanos precisam aprovar, intervir e auditar ações autônomas: risco, reversibilidade, trilha de auditoria e confiança do modelo definem a força do portão.

## Como funciona a pontuação

Cada item recebe 0–100 como média ponderada das quatro métricas (métricas invertidas contam como `100 − valor`). Faixas: ≥80 excelente, ≥65 bom, ≥50 atenção, abaixo disso crítico. Qualquer métrica com valor efetivo abaixo de 40 é sinalizada.

Risco 35% (inv.), Reversibilidade 25%, Trilha de auditoria 20%, Confiança 20%.

## Demo (determinística, offline)

`./bin/ara2044 demo` — fixed fictional data, same output every run:

| Ações autônomas | Risco | Reversibilidade | Trilha de auditoria | Confiança | Score | Band |
|---|---|---|---|---|---|---|
| Send Email | 42 | 35 | 90 | 88 | **64.7** | Atenção |
| Publish Release | 58 | 48 | 94 | 81 | **61.7** | Atenção |
| Refund Payment | 71 | 62 | 97 | 76 | **60.3** | Atenção |
| Delete Records | 89 | 12 | 85 | 69 | **37.7** | Crítico |
| Schedule Meeting | 24 | 92 | 78 | 93 | **83.8** | Excelente |
| Change Prices | 66 | 71 | 89 | 74 | **62.3** | Atenção |

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara2044 demo
./bin/ara2044 gate exemplo/items.json
./bin/ara2044 grafico assets/grafico.svg
./bin/ara2044 serve          # http://127.0.0.1:20440
./bin/ara2044 --version
```

The web interface is trilingual (EN/PT/ES) with a visible selector; English is
the default and your choice is saved in `localStorage`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2044","porta":20440}`
- `GET /api/demo` → scored demo items as JSON
- `POST /api/gate` with `{"items":[{"name":"…", …metrics 0–100}]}` → scored result

## Testes

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacidade

O servidor escuta só em `127.0.0.1`. Sem conta, sem telemetria, sem CDN, sem requisições externas: suas entradas nunca saem desta máquina.

## Limites honestos

Limites honestos: as pontuações refletem só suas entradas. Esta ferramenta não impõe aprovações em sistemas reais e não substitui revisão jurídica, de segurança ou de conformidade; as ações da demo são fictícias.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
