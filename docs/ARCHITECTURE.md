# ARCHITECTURE — UMBRA

## Propósito y alcance

Componentes, responsabilidades, límites, tecnologías y flujo de datos. Todo cambio de límites de sistema, contratos entre subsistemas o dependencias relevantes parte de este documento. Decisiones duraderas aceptadas: [decisions/](./decisions/README.md).

## Principio arquitectónico

**El motor decide qué sucede; el frontend decide cómo se representa.** Si una bomba falla, Go actualiza el estado; el frontend recibe el nuevo estado y actualiza modelo, indicador y agua mostrada. El backend no conoce Three.js y el frontend nunca reimplementa las reglas de simulación ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)). La escena renderizada es una representación del mundo, nunca su fuente de verdad.

## Componentes (responsabilidades canónicas)

| Componente | Hace | No hace |
|---|---|---|
| **Motor Go** | Estado del mundo, reglas de simulación, entidades, transiciones, acontecimientos, API HTTP | Render/UI; no depende de código frontend |
| **TypeScript** | Ensamblaje visual del plano recibido del motor ([ADR-0006](./decisions/0006-generacion-en-motor.md)), orquestación del visor, comunicación con la API | Reglas de simulación; generación del plano |
| **Vue/Nuxt** | Páginas, componentes UI, controles, ciclo de vida en cliente | Lógica 3D (Three.js vive en cliente) |
| **Three.js** | Escena, cámara, iluminación, materiales, actualización visual del estado | Decidir qué sucede en el mundo |
| **Blender** | Autoría de assets modulares ([3D-ASSETS.md](./3D-ASSETS.md)) | Todo lo demás en la aplicación |

Límites duros: Three.js solo se inicializa en cliente (Nuxt puede renderizar en servidor); la generación procedural vive en el motor ([ADR-0006](./decisions/0006-generacion-en-motor.md)).

## Tecnologías (lista canónica)

- Backend: Go (`net/http`, JSON, `testing`; biblioteca estándar siempre que baste) y `charm.land/log/v2` v2.0.1 para logs estructurados.
- Frontend: Nuxt, Vue, TypeScript; **pnpm** como gestor de paquetes (exclusivo); Three.js + `GLTFLoader` + `OrbitControls`; `consola` 3.4.2 para logs del visor.
- Assets: Blender → `.glb` con materiales compatibles glTF (convenciones y destinos de ficheros: [3D-ASSETS.md](./3D-ASSETS.md)).
- Herramientas: git/GitHub; Go con `gofmt`, `go vet`, `go test`; frontend con `oxlint` (linting) y `oxfmt` (formateo).
- Persistencia: **ninguna** en el MVP (un único mundo activo en memoria). SQLite solo si aparece una necesidad funcional real ([PROJECT.md](./PROJECT.md) — no-objetivos).

Sin dependencias nuevas sin justificación ([AGENTS.md](../AGENTS.md) §3, §11).

## Flujo de datos

**Generación** (creación/regeneración): config validada + semilla → generador del plano → edificio estructurado (habitaciones, conexiones, ensamblaje, objetos y deterioro inicial por sala) → escena Three.js. Pipeline y validaciones: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md). El motor genera el plano y lo devuelve como JSON; el frontend solo lo ensambla ([ADR-0006](./decisions/0006-generacion-en-motor.md)).

**Simulación** (bucle): petición de tick o acción sobre entidad → Go valida y avanza Δt → nuevo estado + acontecimientos → el frontend los refleja (agua, humedad, desgaste/averías, indicadores y materiales) sin recalcular reglas. Contrato: [API.md](./API.md); reglas del motor: [SIMULATION.md](./SIMULATION.md).

Regla transversal: la simulación es **independiente del framerate y de la cámara**; medidas de rendimiento visual en [FRONTEND.md](./FRONTEND.md).

## Decisiones abiertas (no resolver por silencio)

1. **Ubicación de la generación:** ✅ resuelta 2026-10-31 — generación en el motor: [ADR-0006](./decisions/0006-generacion-en-motor.md).
2. **WebSockets vs polling** de actualizaciones frecuentes — no en el MVP sin necesidad demostrada.
3. **Persistencia de mundos** (guardar/cargar, snapshots → SQLite).
4. **Exportación a formatos adicionales.**
5. **ECS más general** si el modelo de entidades queda corto.

Estas decisiones no bloquean el prototipo funcional ([ROADMAP.md](./ROADMAP.md)); se resuelven cuando la necesidad sea demostrada y se documentan en `decisions/`.

## Organización actual del repositorio

`docs/` documentación (comandos de ejecución: [DEVELOPMENT.md](./DEVELOPMENT.md)) · `assets/` fuentes y modelos (`blender/`, `models/`) · `engine/` Go (`cmd/umbra`, `internal/{generator,world,simulation,events,api}`) · `web/` Nuxt (`app/`, `public/models/`) · `justfile` recetas de desarrollo (`just --list`). Sin crear paquetes vacíos "para completar el árbol": cada directorio aparece cuando tenga contenido real.

Motor Go ([ADR-0002](./decisions/0002-engine-package-layout.md)): estado en `world` (habitaciones **y entidades**), reglas en `simulation`, acontecimientos en `events`, HTTP en `api`. Dirección de dependencias: `api → simulation → world`; `api → generator`; `world → generator` solo para el tipo `Plano`; `world` nunca importa `simulation`; las entidades referencian por ID, no por punteros. Sin paquetes `entities/` ni `entities` derivados en el arranque: se crearán con ADR si el estado del código lo justifica (`generator/` nace con [ADR-0006](./decisions/0006-generacion-en-motor.md) como primer paso de la Fase 3).
