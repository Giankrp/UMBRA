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

- **Fases:** 1 ✅ · 2 ✅ · 3 ✅ · 4 ✅ **cerrada 2026-11-06** · 5 ✅ **cerrada 2026-11-12** (agua/pilotos reales, panel de sistemas con acciones e historial, corriente y fugas, capa de cámaras planta/sala/entidad, pausa/paso del reloj; verificado por HTTP y en navegador headless) · siguiente: **Fase 6 — pulido y publicación** (agua↔deterioro, colocación de tubería/luz, optimización de assets, demo y documentación de arranque).

- `engine/`: servidor HTTP operativo con multiplexor propio — `GET /api/health` y `POST /api/world/generate` (límite JSON estricto + validación/normalización + plano **derivado**: grafo de anexión multi-habitación con un tabique y una puerta por conexión, tamaños y tintes por PRNG sobre la convención de retícula, auto-validación de invariantes con 500 si se viola alguno; docs/API.md) en `internal/api`; `internal/generator` aporta `Config`/`Normalizar`, PRNG sembrado (`math/rand/v2`, `Version = "v6"`), `GenerarPlano` y `validar` (29 tests entre ambos paquetes, `httptest` incluido — incl. entidades nunca frente a huecos, fuga estructural en toda sala de bombeo por reserva de celda, ley de reparto con pase de reparación de tipos, y variedad garantizada entre semillas). **`internal/world`** porta el estado autoritativo del mundo (MVP en memoria: salas con nivel de agua, máquinas con estado apagada/encendida/rota, tiempo simulado, historial de acontecimientos; construido desde plano validado, rechaza planos rotos), **`internal/simulation`** sus reglas **v0.1** (fuga localizada — solo las salas con entidad `fuga` acumulan; bombeo condicionado a corriente — red global: ≥1 generador encendido, expuesta en la vista como `corriente`; acciones restringidas a bomba/generador; tick acotado; acontecimientos solo en transición — docs/SIMULATION.md) y **`internal/events`** el tipo + historial FIFO acotado; `api` expone `GET /api/world`, `POST /api/world/tick` y `POST /api/entities/{id}/action`, todo serializado por el mutex del handler (probado `-race`; 61 tests). **Visor (Fase 5 cerrada)**: agua real por sala + pilotos + sondeo de mundo; panel de sistemas (acciones, historial, errores) con lazo único; chip de red y fugas; **capa de cámaras** `planta`/`sala`/`entidad` (conserva la vista al regenerar) y **pausa/paso** del reloj (ver [FRONTEND.md](./FRONTEND.md)).
- `web/`: scaffold oficial + dependencias instaladas (`three`, `@types/three`, `oxlint`, `oxfmt`); visor que **ensambla el plano del motor** (`POST /api/world/generate`) con módulos GLB del catálogo y fallback a primitivas por módulo; texturas CC0 compartidas por nombre de material + tinte por instancia ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); control de semilla con dado 🎲, nº de salas, deterioro y edad (factor visual combinado); **entidades con GLB real y placeholder de respaldo**; modo construir 🎬 con ritmo ajustable; **reflejo del estado del mundo (Fase 5 paso 1)**: volumen de agua translúcido por sala escalado por `nivelAgua`, pilotos emissivos según `estado` y reloj `t+N s`, con sondeo tick+GET cada 2 s y degradación si el motor cae; **panel de sistemas (paso 2)**: `WorldPanel.vue` (agua por sala, encender/apagar por máquina con estado de carga y errores canónicos del motor, historial de acontecimientos) alimentado por `composables/useMundoCompartido.ts` — un único lazo de sondeo compartido con el visor; indicador de salud del motor y degradación visible (texturas, plano); reenvío same-origin 1:1 vía `routeRules` de Nitro (`/api/**` → `127.0.0.1:8080`); lint y formateo cableados.
- `assets/`: catálogo por generadores paramétricos `gen_*.py` (fuente de verdad, [ADR-0004](./decisions/0004-script-generated-assets.md)): `test-cube`, `floor`, `wall-straight`, `wall-door`, `corner-outer` y **maquinaria `generador`, `bomba`, `cuadro-electrico`, `deposito`** — rediseño industrial con piezas funcionales (alternador horizontal, radiador con aletas, voluta con descarga en cuello de ganso, cabezal abombado con boca de acceso, junta de puerta con bisagras, pilotos con emisión permitida) — todos con verificación automática de [ADR-0003](./decisions/0003-asset-conventions.md) — incluida la exigencia de `TEXCOORD_0` (UVs métricas). `asset_lib` gana `cilindro(eje)` y `esfera()` además de `caja()`, y `material_pbr` admite emisión solo para indicadores. Sets CC0 por nombre de material en `web/public/textures/<material>/` ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)): `concrete-rough`, `steel-rough` (óxido como acento: escape y fuga), `metal-plate` (acero cepillado) y `painted-steel`/`painted-clean` (chapa pintada desgastada/entera, mezcladas por deterioro en el visor). Conjunto exigible completo: `fuga` (tubería reventada), `tuberia-recta`, `tuberia-codo` y `luz` (difusor emisivo). Acabados de `asset_lib`: chaflán + sombreado suave, AO horneado en `COLOR_0`, `tubo_curvo` (mangueras/cables) y calcos embebidos. Colocación automática implementada en v6: una luz por sala y tubería contextual solo en salas con bomba/generador (esquina más cercana a la máquina; bajante → codo vertical → tramo, sin ramales muertos), con invariantes probados por barrido.
- **Fase 2 cerrada (2026-10-31)**: habitación completa visible e inspeccionable en el navegador con materiales aplicados; prueba de carga registrada en [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md) (0,42 MB transferidos, ~10 draw calls, sin tirones según el usuario).
