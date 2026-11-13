# ADR-0007 — Autoría de assets: `.blend` como fuente de verdad

**Estado:** Aceptada (2026-11-13). Sustituye a [ADR-0004](./0004-script-generated-assets.md).

## Contexto

El catálogo se construyó con generadores paramétricos `gen_*.py` (ADR-0004):
la fuente era el script y el `.blend`/`.glb`, artefactos regenerables. En la
Fase 6 el modelo de trabajo cambió: los assets se editan en Blender desde una
herramienta externa vía MCP (geometría, materiales y acabados), y esas
ediciones no se reproducen desde los scripts.

Mantener los generadores activos es peligroso: `just assets-build` reconstruía
desde cero y sobrescribía el trabajo editado. Además, los 14 GLB reexportados
perdieron `COLOR_0` (AO horneado) y los `.blend` quedaron sin capa de color:
un pipeline que solo reexporta no conserva el acabado.

## Decisión

- La **fuente de verdad es el `.blend`** de `assets/blender/<nombre>.blend`,
  editado en Blender (GUI o MCP). El `.glb` es un artefacto exportado, nunca
  la fuente.
- Los `gen_*.py` **salen del flujo activo** y se archivan en
  `assets/blender/legacy/` como referencia histórica. No se ejecutan ni se
  mantienen sincronizados con los modelos.
- La vía canónica de entrega es `just assets-export [nombre|all]`: abre el
  `.blend`, exporta con `assets/blender/export_glb.py`, valida contra
  `assets/blender/asset-contracts.json` y copia a `web/public/models/`.
- El contrato JSON declara, por asset, bbox en metros (Z-up), pivote
  `z_min`/`z_max`, objetos, materiales y atributos obligatorios
  (`TEXCOORD_0` y `COLOR_0`). `just assets-verify [nombre|all]` repite la
  comprobación sobre los `.glb` sin exportar.
- El AO se hornea en `COLOR_0` con `assets/blender/bake_ao.py` (o
  `just assets-bake-ao`) cuando una edición externa lo pierde;
  `export_glb.py` solo exporta el atributo de color activo.
- Las convenciones de [ADR-0003](./0003-asset-conventions.md) no cambian:
  solo cambia la fuente de autoría y el flujo de entrega. `asset_lib.py`
  queda como utilidad de exportación/verificación y horneado.

## Alternativas evaluadas

- **Mantener los generadores como fuente** (ADR-0004): rechazado. Ya no
  reproducen los modelos actuales y `assets-build` sobrescribiría las
  ediciones.
- **Borrar los generadores**: rechazado como primer paso. Se pierde la
  referencia de convenciones y geometría sin ganancia inmediata; el
  archivado evita ejecutarlos por accidente.
- **Exportar sin contrato**: rechazado. Sin bbox/pivote/materiales/atributos,
  una edición externa puede romper ADR-0003 en silencio (ya pasó con
  `COLOR_0`).

## Consecuencias

- Los diffs de assets son binarios (`.blend`/`.glb`); la revisión fina se hace
  en Blender y con `assets-verify`.
- Editar un asset exige Blender; el repo ya no reconstruye el catálogo solo
  con Python.
- Cualquier cambio intencional de dimensión, pivote o materiales debe
  actualizar `asset-contracts.json` en el mismo cambio.
- `bake_ao.py` aplica los modificadores de geometría antes de hornear; los
  `.blend` quedan con la malla final y conservan el sombreado suave como
  modificador de nodos.
- Los scripts históricos quedan como documentación, no como pipeline.
