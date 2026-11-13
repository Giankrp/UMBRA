# ADR-0004 — Autoría de assets: generadores paramétricos por script

**Estado:** Sustituida por [ADR-0007](./0007-blend-fuente-de-verdad-assets.md) (2026-11-13).

> **Nota histórica:** el pipeline descrito aquí quedó retirado. Desde ADR-0007
> el `.blend` es la fuente de verdad y los `gen_*.py` están archivados en
> `assets/blender/legacy/`.

## Contexto

El catálogo MVP exige ~10 assets modulares ([3D-ASSETS.md](../3D-ASSETS.md)) y sus variantes (p. ej., puertas de uso industrial, de laboratorio o de servicio). Modelarlos a mano en la GUI de Blender no escala con el tiempo disponible, y la autotación por agente solo opera Blender headless vía `bpy`. Además, la reproducibilidad ([AGENTS.md](../../AGENTS.md) §9) y la revisión como texto favorecen código fuente sobre binarios.

## Decisión

- La **fuente de verdad** de cada asset es su generador `assets/blender/gen_<nombre>.py` (Python/bpy, headless). El `.blend` y el `.glb` son artefactos regenerables.
- Los generadores son **paramétricos, con presets/variantes** (dimensiones, materiales, estilo) y **materiales compartidos**, en vez de archivos duplicados por variante.
- Cada generador guarda el `.blend`, exporta el `.glb` (`export_yup=True`) y corre la verificación automática de [ADR-0003](./0003-asset-conventions.md) (escala 1, bbox en metros, pivote, nombres); falla con código de salida 1 si algo incumple.
- `just assets-build [nombre]` automatiza el flujo completo y entrega los `.glb` a `web/public/models/`.
- `export_glb.py` queda como vía genérica para exportar `.blend` editados a mano en la GUI.
- Un asset retocado a mano en la GUI deja de regenerarse: se retira o excluye su `gen_*.py` (el `.blend` pasa a ser la fuente de ese asset).

## Alternativas evaluadas

- **Modelado manual en GUI:** máxima calidad artística, pero no escala con el tiempo disponible y no es reproducible como texto. Se mantiene como pulido puntual de piezas concretas.
- **Servicios text→3D (Meshy, Tripo, etc.):** rápidos para piezas "hero", pero con topología sucia, coste/licencias y pivotes/escala no conformes con ADR-0003. Rechazada para el MVP.
- **Librerías CC0 (Kenney, Quaternius, Poly Haven):** calidad desigual y dimensiones modulares no conformes (múltiplos de 4 m); obligan a retrabajo de pivotes, escala y nombres. Rechazada como base del catálogo.

## Consecuencias

- Estilo resultante: **low-poly estilizado y coherente**; el acabado lo aportan los materiales (hormigón, óxido), no la densidad geométrica.
- Las variantes salen de parámetros, no de duplicar modelos: el catálogo crece barato y las piezas comparten contrato.
- Los `gen_*.py` se revisan como código (diffs, lints del repo) igual que el resto.
