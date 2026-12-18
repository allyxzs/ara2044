# ARA 2044 · Human in the Loop Designer

[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Autonomy passes through a human gate.**

A local-first ARA agent. It runs only on your machine, with zero dependencies and no external network.

## What it does

Decide where humans must approve, override and audit autonomous actions: risk, reversibility, audit trail and model confidence set the gate strength.

## How scoring works

Each item is scored 0–100 as a weighted mean of its four metrics (inverted metrics count as `100 − value`). Bands: ≥80 excellent, ≥65 good, ≥50 watch, below that critical. Any metric whose effective value is under 40 is flagged.

Risk 35% (inv.), Reversibility 25%, Audit trail 20%, Confidence 20%.

## Demo (deterministic, offline)

`./bin/ara2044 demo` — fixed fictional data, same output every run:

| Autonomous actions | Risk | Reversibility | Audit trail | Confidence | Score | Band |
|---|---|---|---|---|---|---|
| Send Email | 42 | 35 | 90 | 88 | **64.7** | Watch |
| Publish Release | 58 | 48 | 94 | 81 | **61.7** | Watch |
| Refund Payment | 71 | 62 | 97 | 76 | **60.3** | Watch |
| Delete Records | 89 | 12 | 85 | 69 | **37.7** | Critical |
| Schedule Meeting | 24 | 92 | 78 | 93 | **83.8** | Excellent |
| Change Prices | 66 | 71 | 89 | 74 | **62.3** | Watch |

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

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

## Tests

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacy

The server binds only to `127.0.0.1`. No account, no telemetry, no CDN, no external requests: your inputs never leave this machine.

## Honest limits

Honest limits: gate scores reflect your inputs only. This tool does not enforce approvals in real systems and does not replace legal, safety or compliance review; demo actions are fictional.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
