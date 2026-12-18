# ara1912 · Beans and Legumes Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Molho, pressão e tempero para feijões e leguminosas.**

## O que faz

Planeja água e tempo de molho, minutos de pressão (ajustados pela altitude), água de cozimento, sal, rendimento cozido e porções para feijão preto, carioca, grão-de-bico, lentilha, soja e ervilha partida.

## Demo (determinística, offline)

```bash
./bin/ara1912 demo
./bin/ara1912 beans exemplo/beans.json
```

```json
{
  "legume": "black_beans",
  "dry_g": 500,
  "soak_water_ml": 1500,
  "cook_water_ml": 1500,
  "pressure_min": 25,
  "salt_g": 5,
  "cooked_g": 1200,
  "servings": 10,
  "warnings": [
    "discard_soak"
  ]
}
```

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1912 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1912 serve        # http://127.0.0.1:19120
./bin/ara1912 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1912","porta":19120}` |
| `GET /api/demo` | deterministic demo result |
| `POST /api/beans` | main calculation, JSON body like `exemplo/beans.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Tempos supõem panela de pressão comum em pressão total; siga o manual da sua panela, nunca encha demais e libere a pressão com segurança. Descarte a água do molho e cozinhe bem as leguminosas. Não substitui autoridade de segurança alimentar.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
