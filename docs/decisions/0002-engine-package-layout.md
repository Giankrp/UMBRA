# ADR-0002 — Layout del motor: entidades dentro de `world/`

**Estado:** Aceptada (2026-10-27)

## Contexto

La propuesta inicial de repositorio separaba `internal/entities/` de `internal/world/`. Una entidad necesita conocer su habitación (una bomba pertenece a una sala); si `Entity` guardara un puntero a `Room` mientras `world` mantiene `[]Entity`, aparece un ciclo de importación — prohibido por Go y síntoma de límites mal puestos.

## Decisión

- **Sin paquete `entities/`:** los tipos de entidad viven en `internal/world/` junto al estado del mundo (habitaciones + entidades).
- Reglas permanentes del motor: `api → simulation → world`, con `events` como paquete de tipos consumido por los tres; **`world` nunca importa `simulation`**.
- Las entidades referencian habitaciones (y cualquier cosa) **por ID, no por punteros** — el estado serializa directo al contrato de `GET /api/world`.
- `entities/` se extraerá como paquete independiente mediante ADR si `world/` crece de verdad. La generación se materializó en `internal/generator` con [ADR-0006](./0006-generacion-en-motor.md); la dirección `world → generator` es solo para el tipo `Plano`.

## Alternativas evaluadas

- **A — mantener `entities/` separado** (propuesta de la spec v1.0): borde más explícito y viable bajo la regla solo-ID, pero un paquete casi vacío en el MVP y riesgo de ciclo accidental si alguien añade un puntero sin querer.
- **B — fusionar en `world/`** (elegida): estado cohesivo, ciclos imposibles, y extraer después es un cambio trivial si el package engorda.

## Consecuencias

- La simulación (Fase 4) se puede testear sin abrir visor ni servidor: `world` no depende de `api` ni de HTTP.
- `GET /api/world` serializa el mismo modelo de estado — sin mapeo duplicado entre motor y API.
- Extraer `entities/` en el futuro solo mueve structs; sin cambios en `simulation` ni `api`.
