# DEVELOPMENT — ejecución local y automatización

## Propósito y alcance

Cómo arrancar, comprobar y construir UMBRA en la máquina de desarrollo. Herramientas base: [ARCHITECTURE.md](./ARCHITECTURE.md) (lista canónica). Los comandos de alto nivel son recetas `just` en la raíz del repo; el detalle vive en el propio `justfile`.

## Requisitos

- Go del sistema, con versión ≥ la línea `go` de `engine/go.mod` (sync tras actualizar el sistema: `go mod edit -go=$(go env GOVERSION | sed 's/^go//')`) · pnpm 12 · node 24 · `just` 1.59+ · `gofumpt` v0.12.0 y `golangci-lint` v2.15.0 para `just check` · Blender 5.2 (solo para assets, opcional para el código).
- Node y pnpm están declarados en `web/package.json` (`engines`); la CI usa pnpm 12.9.0.
- Las dependencias del frontend ya están instaladas (`three@0.186.1` + `@types/three` incluidas); en una máquina nueva corre una sola vez `just web-install`.

## Recetas

| Receta | Efecto |
|---|---|
| `just engine-fmt` | `gofmt -w .` sobre `engine/` |
| `just engine-lint` | formato verificado (`gofumpt`) + `go vet ./...` + `golangci-lint` |
| `just engine-test` | `go test ./...` |
| `just engine-build` | binario en `engine/bin/umbra` |
| `just engine-dev` | `go run` del motor — servidor HTTP con `GET /api/health` en `127.0.0.1:8080` |
| `just web-install` | `pnpm install` (una sola vez) |
| `just web-dev` | servidor de desarrollo Nuxt |
| `just web-build` | build de producción |
| `just web-lint` | `oxlint` sobre `web/app` + `nuxt.config.ts` |
| `just web-fmt` | formateo `oxfmt` (escribe) |
| `just web-fmt-check` | verificación de formato sin escribir |
| `just assets-export [nombre]` | exporta el `.blend` a `.glb`, lo valida contra `asset-contracts.json` (ADR-0003/ADR-0007) y lo copia a `web/public/models/` (sin nombre: todos) |
| `just assets-verify [nombre]` | re-importa los `.glb` y comprueba escala, bbox, pivote, objetos, materiales, UVs y AO (`COLOR_0`) |
| `just assets-bake-ao [nombre]` | re-hornea el AO en `COLOR_0` de los `.blend` editados en Blender/MCP y guarda el `.blend` |
| `just check` | motor (fmt+lint+vet+test) y web (lint+formato) en una sola orden |
| `just demo` | compila producción (`engine-build` + `web-build`) y levanta ambos en `http://localhost:3000` |

## Convenciones

- Antes de declarar terminada una unidad de trabajo: `just check` (regla de [AGENTS.md](../AGENTS.md) §7) — motor con `gofmt`+`go vet`+`go test`, web con `oxlint` + `oxfmt --check`.
- Go moderno (toolchain 1.27): usar `errors.AsType` en lugar de `errors.As` y `slices.Sort` en lugar de `sort.Strings` en código nuevo.

## Logs

- **Motor:** `charm.land/log/v2` v2.0.1 (`UMBRA_LOG_LEVEL=debug|info|warn|error`, por defecto `info`: `UMBRA_LOG_LEVEL=debug just engine-dev`). Logs de arranque/apagado y acceso HTTP con `component`, `method`, `path`, `status` y `duration`; los 4xx son `warn` y los 5xx `error`. Nunca se registran cuerpos ni secretos.
- **Visor:** `consola` 3.4.2 con tag `umbra`; se usan `debug` para trazas de arranque, `warn` para degradaciones (texturas/IBL/red) y `error` para fallos de carga del plano. La UI sigue mostrando el mensaje canónico del motor.
- Frontend (configs en `web/`): `.oxlintrc.json` activa `correctness`, `suspicious` y `perf` como-errors y `style` como-warnings, con un allow-list curado (12 reglas de estilo que chocan con el código 3D: `no-magic-numbers`, `id-length`, formato de hex, etc.); `.oxfmtrc.json` fija `singleQuote: false` — el formateador es la única fuente del estilo de comillas (dobles). Los lints se acotan a `app` + `nuxt.config.ts` para no escanear artefactos de build.
- `oxfmt` formatea por defecto al escribir (`--write`); el script `fmt:check` no escribe. Los comandos se acotan a `app` + `nuxt.config.ts` para no escanear artefactos de build (`.output`).

## Estado real (documento vivo)

- **Fases:** 1 ✅ · 2 ✅ · 3 ✅ · 4 ✅ **cerrada 2026-11-06** · 5 ✅ **cerrada 2026-11-12** · 6 ✅ **código, assets y empaquetado de producción completos** (agua↔deterioro visual, luz/tubería contextual v7, capa de cámaras, averías por desgaste v0.3, reinicio sin regenerar, controles completos del MVP, optimización de GLB de 8,18 → 5,98 MB y texturas de 10,40 → 3,15 MB, `Dockerfile` multi-stage y `just demo`; solo resta publicar la URL de la demo/vídeo).

- `engine/`: servidor HTTP operativo con multiplexor propio — `GET /api/health`, `POST /api/world/generate` (semilla obligatoria, límite JSON estricto, validación/normalización y plano derivado con auto-validación de invariantes), `GET /api/world`, `POST /api/world/tick`, `POST /api/world/reset` y `POST /api/entities/{id}/action`. `internal/generator` aporta `Config`/`Normalizar`, PRNG sembrado (`math/rand/v2`, `Version = "v7"`), `GenerarPlano` y `validar`; garantiza al menos un generador, una bomba y una fuga por plano, y genera `deterioroInicial`/`danios` por sala. `internal/world` porta el estado autoritativo (salas con agua/humedad/deterioroInicial/danios, máquinas apagadas/encendidas/rotas con desgaste, `fuga` activa al nacer, tiempo simulado e historial), `internal/simulation` las reglas **v0.3** (fuga localizada, bombeo con corriente, humedad, desgaste/averías, tick acotado y eventos de transición) y `internal/events` el historial FIFO. `api` serializa lecturas, ticks, resets, acciones y la sustitución final del mundo con su mutex; la generación se computa fuera. Suite del motor: **72 tests** (`go test ./...`). Visor (Fase 5 cerrada): agua real por sala + pilotos + sondeo de mundo; panel de sistemas con acciones, reinicio, chips de daños, historial y errores canónicos; chip de red y fugas; cámaras `planta`/`sala`/`entidad` y pausa/paso del reloj (ver [FRONTEND.md](./FRONTEND.md)).
- `web/`: scaffold oficial + dependencias instaladas (`three`, `@types/three`, `consola`, `oxlint`, `oxfmt`); visor que **ensambla el plano del motor** (`POST /api/world/generate`) con módulos GLB del catálogo y fallback a primitivas por módulo; texturas CC0 compartidas por nombre de material + tinte por instancia ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); controles de semilla con dado 🎲, nº de salas, deterioro, edad, humedad e inundación inicial; **entidades con GLB real y placeholder de respaldo**; modo construir 🎬 con ritmo ajustable; **reflejo del estado del mundo (Fase 5 paso 1)**: volumen de agua translúcido por sala escalado por `nivelAgua`, pilotos emissivos según `estado` y reloj `t+N s`, con tick cada 2 s (la respuesta ya es la vista), acciones/reset que aplican su respuesta, GET solo al arrancar y degradación si el motor cae; **panel de sistemas (paso 2)**: `WorldPanel.vue` (agua/humedad/deterioroInicial/daños por sala, encender/apagar/desgaste por máquina con estado de carga, reinicio sin regenerar, errores canónicos del motor por `message` e historial de acontecimientos) alimentado por `composables/useMundoCompartido.ts` — un único lazo de sondeo compartido con el visor; indicador de salud del motor y degradación visible (texturas, plano); reenvío same-origin 1:1 vía `routeRules` de Nitro (`/api/**` → `127.0.0.1:8080`); lint y formateo cableados.
- `assets/`: modelos fuente `.blend` en `assets/blender/` (**fuente de verdad**, [ADR-0007](./decisions/0007-blend-fuente-de-verdad-assets.md)), exportados `.glb` en `assets/models/` y `web/public/models/` (optimizados de 8,18 a 5,98 MB eliminando micro-biseles de 0,1 mm y divisiones coplanares sin alterar siluetas ni contratos); contratos en `assets/blender/asset-contracts.json`. Los antiguos generadores `gen_*.py` están en `assets/blender/legacy/` (histórico, no se ejecutan). Catálogo: `test-cube`, `floor`, `wall-straight`, `wall-door`, `corner-outer`, `generador`, `bomba`, `cuadro-electrico`, `deposito`, `fuga`, `tuberia-recta`, `tuberia-codo`, `tuberia-codo-vertical`, `tuberia-vertical` y `luz`. Sets CC0 por nombre de material en `web/public/textures/<material>/` ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md), optimizados a JPEG Q85 progresivo de 10,40 a 3,15 MB): `concrete-rough`, `steel-frame`, `safety-yellow`, `steel-rough` (óxido como acento: escape y fuga), `metal-plate` y `painted-steel`/`painted-clean` (chapa pintada desgastada/entera, mezcladas por deterioro en el visor). El AO se hornea en `COLOR_0`; el export y `assets-verify` lo exigen. Colocación automática v7: una luz por sala y tubería contextual solo en salas con bomba/generador (esquina más cercana a la máquina; bajante → codo vertical → tramo, sin ramales muertos), con invariantes probados por barrido.
- **Fase 2 cerrada (2026-10-31)**: habitación completa visible e inspeccionable en el navegador con materiales aplicados; prueba de carga registrada en [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md) (0,42 MB transferidos, ~10 draw calls, sin tirones según el usuario).
