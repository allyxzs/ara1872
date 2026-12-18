# ARA 1872 · Winter Driving Planner

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1872 Winter Driving Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1872 logo" width="96" align="left">

**Profundidad de nieve, agarre y luz diurna — planifique la carretera blanca antes de que ella lo planifique a usted.**

Evalúe un viaje de invierno según temperatura, profundidad de nieve, agarre de neumáticos, nivel de combustible y horas de luz; compare rutas ficticias y estime distancia de frenado en nieve y un techo de velocidad prudente. Todo funciona en su máquina: sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar).

<br clear="left">

![La página panel oscura premium.](assets/print.png)

## Qué hace

- Puntuación 0-100 con nivel (excelente / bueno / atención / arriesgado), puntos por componente, recomendaciones para componentes débiles y dos cifras clave derivadas.
- Página trilingüe — interfaz completa en inglés (predeterminado), portugués y español, selector EN/PT/ES visible, preferencia guardada en `localStorage`, diseño móvil seguro en los tres.
- UI: snowy road tracks (accent `#e2e8f0`), dark glass dashboard, big numbers, pills — its own layout, no shared skeleton.

- **Temperatura del aire** (`tempC`, °C, -40-25, 20 pts) — Evite arranques en frío intenso bajo −12 °C.
- **Nieve en la calzada** (`snowDepthCm`, cm, 0-80, 25 pts) — Espere las máquinas quitanieves sobre 25 cm.
- **Agarre de neumáticos** (`tireGripPct`, %, 0-100, 25 pts) — Use neumáticos de invierno para agarre sobre 90%.
- **Nivel de combustible** (`fuelPct`, %, 0-100, 15 pts) — Mantenga el tanque sobre la mitad en invierno.
- **Luz diurna disponible** (`daylightHours`, h, 0-24, 15 pts) — Haga el tramo con nieve de día.

![Puntuaciones de la demo, generadas por el propio agente (comando `grafico`, determinista byte a byte).](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1872 demo
ARA 1872 Winter Driving Planner — demo (fictional data, 2026-12-18)
Items: 6 · Average: 64.29/100 · Best: Alpine Switchbacks (87.28) · Worst: Plain Blizzard Run (24.56)
Bands: excellent 1 · good 2 · watch 1 · risky 2
  Pine Pass Route — 82.98 good
  Lake Ice Road — 60.9 watch
  Coastal Snow Belt — 45.68 risky
  Alpine Switchbacks — 87.28 excellent
  Plain Blizzard Run — 24.56 risky
  Valley Commute — 84.31 good
Recommendations for worst: snowDepthCm, tireGripPct, fuelPct, daylightHours
```

Analice sus propios valores desde un archivo JSON (vea `exemplo/entrada.json`):

```console
./bin/ara1872 assess exemplo/entrada.json
```

## Cómo ejecutar

```console
./bin/ara1872 serve
```

Luego abra http://127.0.0.1:18720 — Go, standard library only, zero dependencies.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1872","porta":18720}`
- `GET /api/demo` → fictional demo items, scores and summary (deterministic, offline).
- `POST /api/assess` → JSON with the fields above; returns score, band, components, recommendations and derived numbers. Invalid values return `400` with an error code.

## Pruebas

```console
make check
```

## Privacidad

Todo funciona en su máquina: sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar). The server binds only to `127.0.0.1:18720`.

## Límites honestos

El clima y los cierres viales cambian rápido — siga servicios oficiales de estado vial y meteorología, lleve cadenas donde se exija y nunca deje que una puntuación pase por encima de alertas locales.

## Licencia

MIT — vea [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
