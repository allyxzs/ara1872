# ARA 1872 · Winter Driving Planner

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1872 Winter Driving Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1872 logo" width="96" align="left">

**Profundidade da neve, aderência e luz do dia — planeje a estrada branca antes que ela planeje você.**

Avalie uma viagem de inverno a partir de temperatura, profundidade da neve, aderência dos pneus, nível de combustível e horas de luz; compare rotas fictícias e estime distância de parada na neve e um teto de velocidade prudente. Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão).

<br clear="left">

![A página dashboard escura premium.](assets/print.png)

## O que faz

- Pontuação 0-100 com faixa (excelente / bom / atenção / arriscado), pontos por componente, recomendações para componentes fracos e dois números-chave derivados.
- Página trilíngue — interface completa em inglês (padrão), português e espanhol, seletor EN/PT/ES visível, preferência salva em `localStorage`, layout mobile seguro nos três.
- UI: snowy road tracks (accent `#e2e8f0`), dark glass dashboard, big numbers, pills — its own layout, no shared skeleton.

- **Temperatura do ar** (`tempC`, °C, -40-25, 20 pts) — Evite partidas em frio intenso abaixo de −12 °C.
- **Neve na pista** (`snowDepthCm`, cm, 0-80, 25 pts) — Espere as máquinas limpa-neve acima de 25 cm.
- **Aderência dos pneus** (`tireGripPct`, %, 0-100, 25 pts) — Use pneus de inverno para aderência acima de 90%.
- **Nível de combustível** (`fuelPct`, %, 0-100, 15 pts) — Mantenha o tanque acima da metade no inverno.
- **Luz do dia disponível** (`daylightHours`, h, 0-24, 15 pts) — Faça o trecho com neve durante o dia.

![Pontuações da demo, geradas pelo próprio agente (comando `grafico`, determinístico byte a byte).](assets/grafico.svg)

## Exemplo real (demo determinística)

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

Analise seus próprios valores a partir de um arquivo JSON (veja `exemplo/entrada.json`):

```console
./bin/ara1872 assess exemplo/entrada.json
```

## Como rodar

```console
./bin/ara1872 serve
```

Depois abra http://127.0.0.1:18720 — Go, standard library only, zero dependencies.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1872","porta":18720}`
- `GET /api/demo` → fictional demo items, scores and summary (deterministic, offline).
- `POST /api/assess` → JSON with the fields above; returns score, band, components, recommendations and derived numbers. Invalid values return `400` with an error code.

## Testes

```console
make check
```

## Privacidade

Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão). The server binds only to `127.0.0.1:18720`.

## Limites honestos

Clima e interdições mudam rápido — siga serviços oficiais de condições da via e meteorologia, leve correntes onde exigido e nunca deixe uma pontuação passar por cima de alertas locais.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
