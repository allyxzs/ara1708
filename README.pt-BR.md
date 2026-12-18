<p align="center"><img src="assets/demo.gif" alt="ARA 1708 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1708 logo" width="120"></p>

# ARA 1708 — Caderno de Bike Fit

**Medidas de bike fit, conferência da altura do selim e ajustes de conforto — registrados só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1708/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1708 registra configurações de bike fit (altura e recuo do selim, alcance, stack, pedivela, ângulo do joelho e conforto) e pontua cada uma: altura do selim contra a estimativa LeMond pelo entrepernas, ângulo do joelho contra a janela comum de 25–35° e sua nota de conforto — com sugestões concretas de ajuste e ranking da melhor configuração.

- Nota 0–100 da configuração por altura do selim, ângulo do joelho e conforto
- Estimativa LeMond da altura do selim pelo entrepernas, com a diferença em mm
- Interface ângulos do quadro, trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1708](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1708 demo
./bin/ara1708 analyze exemplo/medidas.json
./bin/ara1708 grafico assets/grafico.svg
./bin/ara1708 serve   # http://127.0.0.1:17080
make check
```

## Demo determinística

```text
ARA 1708 — Bike Fit Notebook (demo, 2026-12-18)
- Road A       score  97.8  saddle 742 mm (target 741.7, delta +0.3)  knee 32 deg  comfort 9/10  [knee_ok keep_setup log_comfort]
- Gravel C     score  93.8  saddle 738 mm (target 741.7, delta -3.7)  knee 30 deg  comfort 8/10  [knee_ok keep_setup log_comfort]
- Road B low   score  56.7  saddle 712 mm (target 741.7, delta -29.7)  knee 42 deg  comfort 6/10  [raise_saddle knee_too_bent shorten_reach log_comfort]
best Road A · mean score 82.8 · 3 setups
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Entrada: `{"measurements":[{"name":"Road A","inseam_mm":840,"saddle_height_mm":742,"saddle_setback_mm":62,"reach_mm":385,"stack_mm":565,"crank_mm":172.5,"knee_angle_deg":32,"comfort":9}]}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1708","porta":17080}` |
| GET | `/api/demo` | configurações da demo determinística pontuadas |
| POST | `/api/analyze` | pontua configurações `{"measurements":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Caderno de medidas com conferências de regra prática (fórmula de LeMond, janela comum do joelho). Não substitui bike fit profissional nem orientação médica/fisioterapêutica; mude uma coisa de cada vez, em passos pequenos, e pare se sentir dor.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
