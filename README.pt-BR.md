<p align="center"><img src="assets/demo.gif" alt="ARA 1256 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1256 logo" width="120"></p>

# ARA 1256 — Consultor de Fluxo de Caixa

**Encontre onde o caixa vaza — gargalos diagnosticados e ordenados, localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1256/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1256 diagnostica gargalos e sugere melhorias em fluxo de caixa (família ARA 12xx — Trabalho, Negócios & Produção). Layout: ciano / diagnóstico de vazamentos de caixa.

- Interface trilíngue EN (padrão) / PT / ES com seletor e preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código
- Só biblioteca padrão, zero dependências

## Interface

![ARA 1256](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Go, standard library only.

```bash
./bin/ara1256 demo
./bin/ara1256 diagnose exemplo/metricas.json
./bin/ara1256 grafico assets/grafico.svg
./bin/ara1256 serve   # http://127.0.0.1:12560
make check
```

## Demo determinística

```text
ARA 1256 - Cash Flow Consultant (demo, 2026-12-17)
health score 49.9 · cash gap 59 days · cash tied up 236000 · margin 20.0%
leaks ranked:
- leak_gap 236000 — shorten the cash conversion cycle
- leak_receivables 88000 — invoice earlier and offer early-payment terms
- leak_late 21600 — automate reminders before due dates
- leak_concentration 20400 — diversify the client base
- leak_fixed 10560 — turn fixed costs into variable ones
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1256","porta":12560}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/diagnose` | executa a análise principal sobre o JSON de entrada |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina.

## Limites honestos

É um organizador local dos números que você fornece. **Não** substitui contador, consultor financeiro nem registros oficiais, e seus indicadores são ilustrativos, não recomendação financeira. Confirme decisões com um profissional qualificado.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
