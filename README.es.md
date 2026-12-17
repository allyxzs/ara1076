<p align="center"><img src="assets/demo.gif" alt="ARA 1076 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1076 logo" width="120"></p>

# ARA 1076 — Guía de Puentes

**Decisiones de cruce y mantenimiento preventivo por tipo de puente — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1076/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1076 orienta decisiones prácticas sobre puentes: desde el tipo de puente (colgante, arco, viga, atirantado, celosía), señales de alerta observadas, modo de cruce y clima, calcula una puntuación de riesgo y una decisión cruzar / cautela / evitar, además de listas de mantenimiento preventivo e intervalos por tipo.

- Guía de cruce en tres pasos con decisión grande y barra de riesgo
- Píldoras de tipo cambian la lista de mantenimiento preventivo
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1076](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1076 demo
./bin/ara1076 guide exemplo/guia.json
./bin/ara1076 grafico assets/grafico.svg
./bin/ara1076 serve   # http://127.0.0.1:10760
make check
```

## Demo determinista

```text
ARA 1076 — Bridge Guide (demo, 2026-12-17)
- type cable-stayed · signs [cracked_asphalt rust_stains] · risk 40/100 · decision caution
- suspension    preventive maintenance every  6 months: [cables towers deck paint]
- arch          preventive maintenance every 12 months: [arch_ribs masonry scour vegetation]
- beam          preventive maintenance every 12 months: [beams bearings2 guardrails lighting]
- cable-stayed  preventive maintenance every  6 months: [cables towers dampers deck]
- truss         preventive maintenance every  6 months: [truss_nodes bolts corrosion walkway]
```

## Ejemplo de entrada

See [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1076","porta":10760}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/guide` | orientación para `{"bridge_type":...,"signs":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Orientación práctica general desde las señales que reportas. **No** sustituye la inspección estructural, la señalización oficial ni al organismo responsable, y sus pesos son ilustrativos. Ante la duda, no cruces y reporta las señales que viste.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
