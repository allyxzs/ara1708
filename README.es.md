<p align="center"><img src="assets/demo.gif" alt="ARA 1708 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1708 logo" width="120"></p>

# ARA 1708 — Cuaderno de Bike Fit

**Medidas de bike fit, control de la altura del sillín y ajustes de comodidad — registrados solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1708/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1708 registra configuraciones de bike fit (altura y retroceso del sillín, alcance, stack, biela, ángulo de rodilla y comodidad) y puntúa cada una: altura del sillín contra la estimación LeMond por la entrepierna, ángulo de rodilla contra la ventana común de 25–35° y tu nota de comodidad — con sugerencias concretas de ajuste y ranking de la mejor configuración.

- Nota 0–100 de la configuración por altura del sillín, ángulo de rodilla y comodidad
- Estimación LeMond de la altura del sillín por la entrepierna, con la diferencia en mm
- Interfaz ángulos del cuadro, trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1708](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1708 demo
./bin/ara1708 analyze exemplo/medidas.json
./bin/ara1708 grafico assets/grafico.svg
./bin/ara1708 serve   # http://127.0.0.1:17080
make check
```

## Demo determinista

```text
ARA 1708 — Bike Fit Notebook (demo, 2026-12-18)
- Road A       score  97.8  saddle 742 mm (target 741.7, delta +0.3)  knee 32 deg  comfort 9/10  [knee_ok keep_setup log_comfort]
- Gravel C     score  93.8  saddle 738 mm (target 741.7, delta -3.7)  knee 30 deg  comfort 8/10  [knee_ok keep_setup log_comfort]
- Road B low   score  56.7  saddle 712 mm (target 741.7, delta -29.7)  knee 42 deg  comfort 6/10  [raise_saddle knee_too_bent shorten_reach log_comfort]
best Road A · mean score 82.8 · 3 setups
```

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Entrada: `{"measurements":[{"name":"Road A","inseam_mm":840,"saddle_height_mm":742,"saddle_setback_mm":62,"reach_mm":385,"stack_mm":565,"crank_mm":172.5,"knee_angle_deg":32,"comfort":9}]}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1708","porta":17080}` |
| GET | `/api/demo` | configuraciones de la demo determinista puntuadas |
| POST | `/api/analyze` | puntúa configuraciones `{"measurements":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Cuaderno de medidas con controles de regla práctica (fórmula de LeMond, ventana común de rodilla). No sustituye un bike fit profesional ni la orientación médica/fisioterapéutica; cambia una cosa cada vez, en pasos pequeños, y detente si sientes dolor.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
