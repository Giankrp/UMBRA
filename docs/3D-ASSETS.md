# 3D-ASSETS — Blender → GLB

## Propósito y alcance

Filosofía de modelado, convenciones técnicas, conjunto mínimo de assets y flujo de integración. Catálogo completo de piezas y su selección por generador: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md). Carga en el visor y fallbacks: [FRONTEND.md](./FRONTEND.md).

## Filosofía de modelado

Assets **modulares y reutilizables** (no habitaciones completas únicas), materiales compartidos y geometría razonablemente ligera. Primera versión: primitivas temporales mientras no existan modelos ([FRONTEND.md](./FRONTEND.md)).

## Convenciones técnicas

- Contrato normativo de unidad, ejes, pivotes, nombres y dimensiones base: **[ADR-0003](./decisions/0003-asset-conventions.md)** (1 unidad = 1 m; exportación GLB Y-Up por script, GUI solo como fallback verificado; pared 4×4×0,2 m; puerta 1,2×2,2 m).
- Nombres descriptivos de objetos y materiales; pivotes colocados de forma consistente (p. ej., en la base o en el punto de unión).
- Sin geometría innecesariamente densa; reutilizar materiales en vez de duplicarlos.
- Compatibilidad entre piezas: las paredes comparten dimensiones base y las tuberías se conectan mediante **puntos de unión definidos**; cada módulo documenta su dimensión y puntos de conexión.
- Ficheros fuente `.blend` en `assets/blender/`; exportados `.glb` en `assets/models/` y entregados a la web en `web/public/models/`. Durante la Fase 2 el kit arquitectónico vive plano en `assets/models/` (como los assets de verificación); las subcarpetas por categoría (`architecture/`, `machinery/`, …) se adoptarán cuando el catálogo crezca.

## Primer conjunto exigible (MVP)

1. Suelo — ✅ construido y verificado (ADR-0003)
2. Pared — ✅ construida y verificada
3. Pared con puerta — ✅ construida y verificada
4. Esquina — ✅ construida y verificada (`corner-outer`)
5. Generador — ✅ construido y verificado (2,0 × 1,6 × 1,2 m, pivote en base, UVs; culata redonda, mangueras curvas, escape oxidado, calco de serie)
6. Bomba — ✅ construida y verificada (0,8 × 0,6 × 1,0 m, cuerpo cilíndrico; aletas, guarda, manómetro, cable curvo, calco de tensión)
7. Tubería — ✅ construida y verificada: `tuberia-recta` (2,0 m en X, Ø 0,12 m, bridas empernadas en x = ±1,0 y abrazaderas) y `tuberia-codo` (codo 90° en planta, ramas 0,3 m, uniones en x = −0,3 / y = −0,3); cordones de soldadura en las uniones
8. Luz — ✅ construida y verificada: luminaria 1,2 × 0,18 × 0,39 m, carcasa de aluminio, difusor `pilot-white` emisivo, 2 vástagos con platones a z = 0,35 (pivote de módulo en el difusor)
9. Material de hormigón — ✅ set CC0 por nombre de material ([ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md))
10. Materiales metálicos y pintados — ✅ sets CC0 por nombre: `metal-plate` (acero estructural), `painted-steel` / `painted-clean` (chapa pintada desgastada/entera, mezcladas por deterioro) y `steel-rough` (óxido como acento: escape y fuga)

Además de las cuatro máquinas, el catálogo incluye la entidad **`fuga`** (0,5 × 0,5 × 1,1 m): tramo de tubería reventado con bandeja de goteo, brida, abrazaderas y chapa desgarrada — es la que riega las salas en la simulación.

Las manchas, escombros y variantes avanzadas de deterioro se añaden después (catálogo completo: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

## Flujo de trabajo por asset

1. Modelar en Blender → 2. exportar a `.glb` → 3. importar en el visor → 4. verificar escala, orientación y materiales → 5. integrar en el catálogo de módulos → 6. probar su colocación automática → 7. revisar el rendimiento.

Generación y verificación headless (vía canónica, [ADR-0003](./decisions/0003-asset-conventions.md) y [ADR-0004](./decisions/0004-script-generated-assets.md)): cada `assets/blender/gen_*.py` construye el `.blend`, exporta el `.glb` y verifica los invariantes (escala 1, bbox, pivote, nombres); `just assets-build [nombre]` automatiza el flujo completo. Para `.blend` editados a mano en la GUI: `assets/blender/export_glb.py`.

Acabados comunes (en `asset_lib`): `acabar()` aplica chaflán de aristas + sombreado suave por ángulo (el "anti-juguete"); `hornear_ao()` hornea oclusión ambiental en `COLOR_0`; `tubo_curvo()` genera mangueras/cables con catenaria (Catmull-Rom); `placa_calco()` monta calcos desde el atlas embebido (`decal-label`). Las verificaciones siguen siendo las mismas (bbox/UVs/materiales) — el acabado no altera la envolvente del contrato.

Colocación automática (generador v6): una `luz` por sala colgada a 3,6 m y tubería contextual SOLO en salas con bomba o generador, en la esquina más cercana a la máquina: `tuberia-vertical` (bajante 2,6 m) → `tuberia-codo-vertical` (giro vertical→horizontal con bridas conectadas) → `tuberia-recta` de 2 m. Sin ramales muertos; nunca en pasillos. El visor carga estos módulos por nombre y tiene primitivas de respaldo.

**Regla dura:** un modelo no se considera integrado hasta que se haya probado dentro de la aplicación real ([AGENTS.md](../AGENTS.md) §10).

## Puntos abiertos

- Ninguno por ahora. El punto "procedural vs texturas" se cerró con la prueba de carga
  real — ver [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md).
