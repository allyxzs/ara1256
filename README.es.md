<p align="center"><img src="assets/demo.gif" alt="ARA 1256 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1256 logo" width="120"></p>

# ARA 1256 — Consultor de Flujo de Caja

**Encuentra dónde se fuga la caja — cuellos de botella diagnosticados y ordenados, localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1256/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1256 diagnostica cuellos de botella y sugiere mejoras en el flujo de caja (familia ARA 12xx — Trabajo, Negocios y Producción). Diseño: cian / diagnóstico de fugas de caja.

- Interfaz trilingüe EN (predeterminado) / PT / ES con selector y preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código
- Solo biblioteca estándar, cero dependencias

## Interfaz

![ARA 1256](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Go, standard library only.

```bash
./bin/ara1256 demo
./bin/ara1256 diagnose exemplo/metricas.json
./bin/ara1256 grafico assets/grafico.svg
./bin/ara1256 serve   # http://127.0.0.1:12560
make check
```

## Demo determinista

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

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1256","porta":12560}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/diagnose` | ejecuta el análisis principal sobre el JSON de entrada |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina.

## Límites honestos

Es un organizador local de los números que proporcionas. **No** sustituye a un contador, asesor financiero ni registros oficiales, y sus indicadores son ilustrativos, no asesoramiento financiero. Confirma las decisiones con un profesional cualificado.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
