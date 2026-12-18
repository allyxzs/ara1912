# ara1912 · Beans and Legumes Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Remojo, olla a presión y sazón para frijoles y legumbres.**

## Qué hace

Planifica agua y tiempo de remojo, minutos a presión (ajustados por altitud), agua de cocción, sal, rendimiento cocido y porciones para frijol negro, carioca, garbanzos, lentejas, soja y guisantes partidos.

## Demo (determinista, sin conexión)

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

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1912 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1912 serve        # http://127.0.0.1:19120
./bin/ara1912 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1912","porta":19120}` |
| `GET /api/demo` | deterministic demo result |
| `POST /api/beans` | main calculation, JSON body like `exemplo/beans.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, validación, determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Los tiempos suponen una olla a presión común a plena presión; sigue el manual de tu olla, no la llenes de más y libera la presión con seguridad. Descarta el agua de remojo y cocina bien las legumbres. No sustituye a una autoridad de seguridad alimentaria.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
