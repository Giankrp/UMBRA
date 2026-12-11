# UMBRA

**Generador procedural y simulador ambiental de instalaciones industriales abandonadas, en el navegador.**

UMBRA construye una instalación industrial a partir de una semilla, la ensambla en 3D y simula su estado físico y ambiental —agua, fugas, bombeo, corriente y humedad— con un motor Go que es la única fuente de verdad. El visor Nuxt/Three.js no reimplementa reglas: representa el estado que recibe por HTTP.

![Vista general del visor](docs/assets/umbra-hero.webp)

## Estado

MVP completo (Fases 1–6 cerradas).

- **Generación determinista**: misma semilla + misma versión → mismo plano; los invariantes se validan antes de servir la escena. El plano incluye `deterioroInicial` y `danios` por sala, generados por el PRNG.
- **Simulación autoritativa**: Go decide fugas, agua, bombeo, corriente, humedad, averías por desgaste (`v0.3`) y reinicio sin regenerar; el frontend solo refleja el estado.
- **Visor 3D**: Nuxt + Three.js, cámara órbita/planta/sala/entidad, modo construir, agua y pilotos en vivo, controles de semilla/salas/deterioro/edad/humedad/agua y panel de sistemas con desgaste y chips de daños.
- **Assets optimizados**: kit modular exportado desde Blender (5,98 MB entre los 15 `.glb`), texturas CC0 compartidas (3,15 MB en total) y AO horneado en `COLOR_0`.
- **Documentación y despliegue**: visión, contratos, ADRs y convenciones en [`docs/`](docs/); arranque reproducible con `just demo` o `Dockerfile`.

Limitaciones: un mundo activo en memoria por instancia, sin autenticación ni persistencia; no es un motor de juego, un CAD ni un simulador de fluidos exacto. La demo pública aún no está desplegada.

## Arquitectura

```mermaid
flowchart LR
  A[Semilla + configuración] --> B[Generador Go]
  B --> C[Plano validado]
  C --> D[Mundo Go<br/>world + simulation]
  D -->|HTTP JSON| E[Nuxt + Vue + Three.js]
  F[Blender .blend] -->|export_glb + assets-verify| G[GLB + texturas CC0]
  G --> E
```

- `engine/`: Go. Generación procedural, estado del mundo, reglas de simulación, eventos y API HTTP.
- `web/`: Nuxt + Vue + Three.js. Ensamblaje del plano, cámara, materiales, agua y panel de sistemas.
- `assets/`: fuentes `.blend` (fuente de verdad) y GLB exportados; el pipeline verifica escala, pivote y AO.
- `docs/`: visión, arquitectura, contratos, generación, simulación, frontend y ADRs.

## Demo

| Vista de planta | Inundación y humedad |
|---|---|
| ![Vista de planta](docs/assets/umbra-plan.webp) | ![Inundación](docs/assets/umbra-flood.webp) |

El vídeo de presentación se publicará aquí cuando tenga URL pública. Mientras tanto, el quick start de abajo levanta la app completa.

## Quick start

### Requisitos

- **Go 1.27+** (la versión exacta está en `engine/go.mod`).
- **Node.js 24** y **pnpm 12** (`web/package.json` declara `engines`).
- **`just` 1.59+**.
- **Blender 5.2** solo para tocar assets (opcional para el resto).
- Para `just check`: **`gofumpt` v0.12.0** y **`golangci-lint` v2.15.0**.

Instalación de las herramientas Go de calidad:

```bash
go install mvdan.cc/gofumpt@v0.12.0
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
# asegúrate de que $(go env GOPATH)/bin está en PATH
```

### Arranque

```bash
git clone https://github.com/Giankrp/umbra.git
cd umbra
just web-install
```

En dos terminales:

```bash
# terminal 1 — motor Go en 127.0.0.1:8080
just engine-dev

# terminal 2 — Nuxt en localhost:3000
just web-dev
```

Abre <http://localhost:3000>. El visor reenvía `/api/**` al motor en `127.0.0.1:8080`; no hay `.env` ni base de datos.

Para levantar la demo de producción en un solo comando (o con Docker):

```bash
just demo
# o bien:
docker build -t umbra . && docker run --rm -p 3000:3000 umbra
```

Comprobación rápida:

```bash
curl http://127.0.0.1:8080/api/health
# {"status":"ok"}
```

### Checks

```bash
just check        # gofumpt + go vet + golangci-lint + tests + oxlint + oxfmt
just web-build    # build de producción de Nuxt
```

Comandos individuales en [`docs/DEVELOPMENT.md`](docs/DEVELOPMENT.md).

### Assets (opcional)

```bash
just assets-verify all   # valida los GLB contra asset-contracts.json
just assets-export all   # .blend → .glb + copia a web/public/models
just assets-bake-ao all  # re-hornea AO tras editar un .blend
```

Los `.blend` son la fuente de verdad; los `gen_*.py` antiguos están archivados en `assets/blender/legacy/` y no se ejecutan. Ver [ADR-0007](docs/decisions/0007-blend-fuente-de-verdad-assets.md).

## Estructura

```text
engine/   motor Go (api, generator, world, simulation, events)
web/      Nuxt + Vue + Three.js (visor y panel)
assets/   .blend, GLB, contratos y pipeline de exportación
docs/     documentación canónica y ADRs
justfile  recetas de desarrollo
```

## Documentación

- [PROJECT.md](docs/PROJECT.md) — visión, alcance y criterios del MVP.
- [ARCHITECTURE.md](docs/ARCHITECTURE.md) — límites y responsabilidades.
- [PROCEDURAL-GENERATION.md](docs/PROCEDURAL-GENERATION.md) — grafo, semilla, retícula y validación.
- [SIMULATION.md](docs/SIMULATION.md) — estado, reglas, ticks y eventos.
- [API.md](docs/API.md) — contrato HTTP.
- [FRONTEND.md](docs/FRONTEND.md) — visor, cámaras, materiales y sincronización.
- [3D-ASSETS.md](docs/3D-ASSETS.md) — Blender, GLB y convenciones.
- [ROADMAP.md](docs/ROADMAP.md) — fases y siguientes pasos.
- [DEVELOPMENT.md](docs/DEVELOPMENT.md) — comandos y automatización.
- [decisions/](docs/decisions/README.md) — ADRs.

## Contribuir

Lee [CONTRIBUTING.md](CONTRIBUTING.md) y [AGENTS.md](AGENTS.md) antes de abrir un PR. Los cambios de arquitectura o de contrato requieren un ADR. Se aceptan contribuciones en español o inglés.

- [Código de conducta](CODE_OF_CONDUCT.md)
- [Política de seguridad](SECURITY.md)

## Licencia

MIT — ver [LICENSE](LICENSE). Las texturas son CC0 de Poly Haven y ambientCG; el resto del código y los assets propios se distribuyen bajo la misma licencia.

## Créditos

- Three.js, Nuxt, Vue y Go.
- Blender para la autoría de assets.
- Poly Haven y ambientCG por las texturas CC0.
- La comunidad de UMBRA por el feedback y las pruebas.

## English quick start

UMBRA is a procedural generator and environmental simulator for abandoned industrial facilities. The Go engine is the source of truth; Nuxt + Three.js only renders it.

Requirements: Go 1.27+, Node.js 24, pnpm 12, `just` 1.59+, and `gofumpt`/`golangci-lint` for checks.

```bash
git clone https://github.com/Giankrp/umbra.git
cd umbra
just web-install
# terminal 1
just engine-dev
# terminal 2
just web-dev
# open http://localhost:3000
```

Checks: `just check && just web-build`. Full setup and commands: [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md). Contributions in English are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md).
