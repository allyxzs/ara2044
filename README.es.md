# ARA 2044 · Diseñador de Humano en el Circuito

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**La autonomía pasa por una puerta humana.**

Un agente ARA local-first. Se ejecuta solo en tu máquina, con cero dependencias y sin red externa.

## Qué hace

Decide dónde los humanos deben aprobar, intervenir y auditar acciones autónomas: riesgo, reversibilidad, registro de auditoría y confianza del modelo definen la fuerza de la puerta.

## Cómo funciona la puntuación

Cada elemento recibe 0–100 como media ponderada de sus cuatro métricas (las invertidas cuentan como `100 − valor`). Bandas: ≥80 excelente, ≥65 bueno, ≥50 atención, por debajo crítico. Toda métrica con valor efectivo bajo 40 se marca.

Riesgo 35% (inv.), Reversibilidad 25%, Registro de auditoría 20%, Confianza 20%.

## Demo (determinista, sin conexión)

`./bin/ara2044 demo` — fixed fictional data, same output every run:

| Acciones autónomas | Riesgo | Reversibilidad | Registro de auditoría | Confianza | Score | Band |
|---|---|---|---|---|---|---|
| Send Email | 42 | 35 | 90 | 88 | **64.7** | Atención |
| Publish Release | 58 | 48 | 94 | 81 | **61.7** | Atención |
| Refund Payment | 71 | 62 | 97 | 76 | **60.3** | Atención |
| Delete Records | 89 | 12 | 85 | 69 | **37.7** | Crítico |
| Schedule Meeting | 24 | 92 | 78 | 93 | **83.8** | Excelente |
| Change Prices | 66 | 71 | 89 | 74 | **62.3** | Atención |

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacidad

El servidor escucha solo en `127.0.0.1`. Sin cuenta, sin telemetría, sin CDN, sin solicitudes externas: tus entradas nunca salen de esta máquina.

## Límites honestos

Límites honestos: las puntuaciones reflejan solo tus entradas. Esta herramienta no impone aprobaciones en sistemas reales y no reemplaza la revisión legal, de seguridad o de cumplimiento; las acciones de la demo son ficticias.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
