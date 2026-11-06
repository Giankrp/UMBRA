# DEVELOPMENT — ejecución local y automatización

## Propósito y alcance

Cómo arrancar, comprobar y construir UMBRA en la máquina de desarrollo. Herramientas base: [ARCHITECTURE.md](./ARCHITECTURE.md) (lista canónica). Los comandos de alto nivel son recetas `just` en la raíz del repo; el detalle vive en el propio `justfile`.

## Requisitos

- Go del sistema, con versión ≥ la línea `go` de `engine/go.mod` (sync tras actualizar el sistema: `go mod edit -go=$(go env GOVERSION | sed 's/^go//')`) · pnpm 12 · node 24 · `just` · Blender 5.2 (solo para assets, opcional para el código).
- Las dependencias del frontend ya están instaladas (`three@0.186.1` + `@types/three` incluidas); en una máquina nueva corre una sola vez `just web-install`.

## Recetas

| Receta | Efecto |
|---|---|
| `just engine-fmt` | `gofmt -w .` sobre `engine/` |
| `just engine-lint` | formato verificado + `go vet ./...` |
| `just engine-test` | `go test ./...` |
| `just engine-build` | binario en `engine/bin/umbra` |
| `just engine-dev` | `go run` del motor — servidor HTTP con `GET /api/health` en `127.0.0.1:8080` |
| `just web-install` | `pnpm install` (una sola vez) |
| `just web-dev` | servidor de desarrollo Nuxt |
| `just web-build` | build de producción |
| `just web-lint` | `oxlint` sobre `web/app` + `nuxt.config.ts` |
| `just web-fmt` | formateo `oxfmt` (escribe) |
| `just web-fmt-check` | verificación de formato sin escribir |
| `just assets-build [nombre]` | genera los assets con Blender headless (o uno: p. ej. `just assets-build test-cube`): construye el `.blend`, exporta y verifica el `.glb` (ADR-0003) y lo copia a `web/public/models/` |
| `just check` | motor (fmt+vet+test) y web (lint+formato) en una sola orden |

## Convenciones

- Antes de declarar terminada una unidad de trabajo: `just check` (regla de [AGENTS.md](../AGENTS.md) §7) — motor con `gofmt`+`go vet`+`go test`, web con `oxlint` + `oxfmt --check`.
- Frontend (configs en `web/`): `.oxlintrc.json` activa `correctness`, `suspicious` y `perf` como-errors y `style` como-warnings, con un allow-list curado (12 reglas de estilo que chocan con el código 3D: `no-magic-numbers`, `id-length`, formato de hex, etc.); `.oxfmtrc.json` fija `singleQuote: false` — el formateador es la única fuente del estilo de comillas (dobles). Los lints se acotan a `app` + `nuxt.config.ts` para no escanear artefactos de build.
- `oxfmt` formatea por defecto al escribir (`--write`); el script `fmt:check` no escribe. Los comandos se acotan a `app` + `nuxt.config.ts` para no escanear artefactos de build (`.output`).

## Estado real (documento vivo)

- `engine/`: servidor HTTP operativo con multiplexor propio — `GET /api/health` y `POST /api/world/generate` (límite JSON estricto + validación/normalización + plano **derivado**: tamaño y tintes por PRNG sobre la convención de retícula; aún de una sola habitación — docs/API.md) en `internal/api`; `internal/generator` aporta `Config`/`Normalizar`, PRNG sembrado (`math/rand/v2`, `Version = "v0"`) y `GenerarPlano` (22 tests entre ambos paquetes, `httptest` incluido). Pendiente: multi-habitación (grafo/conexiones), `world`/`simulation`/`events`.
- `web/`: scaffold oficial + dependencias instaladas (`three`, `@types/three`, `oxlint`, `oxfmt`); visor que ensambla la **habitación completa de 4 × 4 m** con módulos GLB del catálogo (`floor`, `wall-straight` ×2, `wall-door`, `corner-outer` ×2 + `test-cube` de referencia) y fallback a primitivas equivalentes, aplicando la convención de ensamblaje sobre retícula ([PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)); **materiales CC0 compartidos por nombre de material + tinte por instancia + UVs métricas** ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); indicador de salud del motor (`GET /api/health`) con degradación clara; reenvío same-origin 1:1 vía `routeRules` de Nitro al motor (`/api/**` → `127.0.0.1:8080`, misma regla en dev y prod); lint y formateo cableados en scripts y en `just`.
- `assets/`: catálogo por generadores paramétricos `gen_*.py` (fuente de verdad, [ADR-0004](./decisions/0004-script-generated-assets.md)): `test-cube`, `floor`, `wall-straight`, `wall-door`, `corner-outer`, todos con verificación automática de [ADR-0003](./decisions/0003-asset-conventions.md) — que ahora exige **TEXCOORD_0** (UVs métricas); sets de texturas CC0 en `web/public/textures/<material>/` ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); `asset_lib.py` fija además `diffuse_color` para que los renders de verificación en Workbench distingan materiales. Pendiente: generador, bomba, tubería, luz y material oxidado del conjunto exigible.
- **Fase 2 cerrada (2026-10-31)**: habitación completa visible e inspeccionable en el navegador con materiales aplicados; prueba de carga registrada en [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md) (0,42 MB transferidos, ~10 draw calls, sin tirones según el usuario).
