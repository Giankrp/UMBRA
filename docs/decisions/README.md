# Decisiones arquitectónicas (ADR)

## Propósito y alcance

Registro de decisiones técnicas duraderas de UMBRA: límites de arquitectura, dependencias relevantes, contratos del mundo/API, algoritmos de generación. Decisiones menores de implementación no requieren ADR ([AGENTS.md](../../AGENTS.md) §11).

## Formato

Un fichero por decisión: `NNNN-titulo-kebab-case.md`, con secciones **Contexto**, **Decisión**, **Alternativas evaluadas**, **Consecuencias**, y estado: `Propuesta` / `Aceptada` / `Sustituida por NNNN-…`.

Decisiones registradas:

- [ADR-0001 — Go porta la simulación autoritativa](./0001-go-authoritative-simulation.md) — Aceptada.
- [ADR-0002 — Layout del motor: entidades dentro de `world/`](./0002-engine-package-layout.md) — Aceptada.
- [ADR-0003 — Convenciones de assets: unidad, ejes, pivotes y dimensiones](./0003-asset-conventions.md) — Aceptada.
- [ADR-0004 — Autoría de assets: generadores paramétricos por script](./0004-script-generated-assets.md) — Sustituida por ADR-0007.
- [ADR-0005 — Materiales: sets CC0 compartidos por nombre de material](./0005-materiales-cc0-por-nombre.md) — Aceptada.
- [ADR-0006 — La generación procedural vive en el motor (Go)](./0006-generacion-en-motor.md) — Aceptada.
- [ADR-0007 — Autoría de assets: `.blend` como fuente de verdad](./0007-blend-fuente-de-verdad-assets.md) — Aceptada.

## Reglas

1. Una decisión aceptada aquí es canónica; los demás documentos enlazan, no duplican.
2. Al aceptar o revertir una decisión, actualizar en el mismo cambio cualquier documento afectado ([AGENTS.md](../../AGENTS.md) reglas documentales).
3. Las decisiones abiertas aún sin resolver aparecen listadas en [ARCHITECTURE.md](../ARCHITECTURE.md), no aquí.
