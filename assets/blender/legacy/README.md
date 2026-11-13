# Generadores retirados (histórico)

ADR-0007: el `.blend` es la fuente de verdad y el `.glb` se exporta con
`assets/blender/export_glb.py`. Estos `gen_*.py` ya **no** forman parte del
flujo: se conservan como referencia de las convenciones y de la geometría
original.

No los ejecutes contra `assets/blender/*.blend`: construyen el asset desde
cero y sobrescribirían las ediciones actuales de Blender/MCP. Si necesitas
recuperar uno, copia antes el `.blend` y ajusta el `sys.path` para encontrar
`../asset_lib.py` (los scripts asumen que viven junto a la librería).
