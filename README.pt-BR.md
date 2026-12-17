<p align="center"><img src="assets/demo.gif" alt="ARA 1076 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1076 logo" width="120"></p>

# ARA 1076 — Guia de Pontes

**Decisões de travessia e manutenção preventiva por tipo de ponte — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1076/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1076 orienta decisões práticas sobre pontes: a partir do tipo de ponte (suspensa, arco, viga, estaiada, treliça), sinais de alerta observados, modo de travessia e clima, calcula uma pontuação de risco e uma decisão atravessar / cautela / evitar, além de listas de manutenção preventiva e intervalos por tipo.

- Guia de travessia em três passos com decisão grande e barra de risco
- Pílulas de tipo trocam a lista de manutenção preventiva
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1076](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1076 demo
./bin/ara1076 guide exemplo/guia.json
./bin/ara1076 grafico assets/grafico.svg
./bin/ara1076 serve   # http://127.0.0.1:10760
make check
```

## Demo determinística

```text
ARA 1076 — Bridge Guide (demo, 2026-12-17)
- type cable-stayed · signs [cracked_asphalt rust_stains] · risk 40/100 · decision caution
- suspension    preventive maintenance every  6 months: [cables towers deck paint]
- arch          preventive maintenance every 12 months: [arch_ribs masonry scour vegetation]
- beam          preventive maintenance every 12 months: [beams bearings2 guardrails lighting]
- cable-stayed  preventive maintenance every  6 months: [cables towers dampers deck]
- truss         preventive maintenance every  6 months: [truss_nodes bolts corrosion walkway]
```

## Exemplo de entrada

See [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1076","porta":10760}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/guide` | orientação para `{"bridge_type":...,"signs":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Orientação prática geral a partir dos sinais que você relata. **Não** substitui inspeção estrutural, sinalização oficial nem o órgão responsável, e seus pesos são ilustrativos. Na dúvida, não atravesse e relate os sinais que viu.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
