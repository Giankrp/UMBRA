# ADR-0005 — Materiales: sets CC0 de texturas compartidos por nombre de material

**Estado:** Aceptada (2026-10-31)

## Contexto

El punto abierto "material procedural vs texturas según presupuesto de rendimiento"
de [3D-ASSETS.md](../3D-ASSETS.md) se resolvía con una prueba de carga real. El pipeline
llegó a la prueba con: swap de materiales por nombre (el `.glb` viaja con nombres kebab-case;
el formato glTF no puede transportar nodos de Blender), UVs métricas (1 unidad UV = 1 m,
enmienda de [ADR-0004](./0004-script-generated-assets.md) registrada en [ADR-0003](./0003-asset-conventions.md))
y tinte por instancia como multiplicador de color.

Prueba medida (escenario: habitación 4 × 4 m — 5 GLB, 3 mapas 1K, física confirmada en el
navegador real por el usuario):

- Transferencia total: **0,42 MB** (17,3 KB de GLB + 402 KB de JPEG).
- Memoria de GPU: ~16 MB (3 × 1024² RGBA + mipmaps).
- Coste por frame: ~10 draw calls, ~180 triángulos + líneas de rejilla.
- Veredicto del usuario: órbita fluida, sin tirones.

Durante la integración se destapó además que el primer set elegido
(`concrete_floor_worn_001`) tiene un albedo de contraste casi plano (desviación de brillo
del 1,6%): el pipeline era correcto y el material aplicado, pero el set era demasiado
sutil — la elección de sets con más presencia es decisión de arte, no de código.

## Decisión

**Texturas CC0 (Poly Haven / ambientCG) compartidas por nombre de material.** El visor
mantiene un mapa `materialesPorNombre` (nombre del material dentro del GLB → fábrica de
`MeshStandardMaterial` con albedo + normal + roughness); cada malla recibe SU instancia
(el tinte por instancia lo exige), pero las imágenes se cargan una vez por set y comparten
referencias. Los materiales sin set (`test-material`) conservan su material plano del GLB;
`steel-frame` ya tiene set propio. El fallo de carga se degrada en superficie — aviso
visible en la barra — sin escena rota ([FRONTEND.md](../FRONTEND.md)).

Los sets viven en `web/public/textures/<nombre-material>/{albedo,normal,roughness}.jpg`
(1K JPEG de momento). La escala es la métrica de [ADR-0003](./0003-asset-conventions.md):
1 UV = 1 m → la textura tesela cada metro.

### Actualización 2026-11 — catálogo ampliado y deterioro visual

El catálogo creció sin cambiar el patrón (todo CC0, por nombre):

| Set | Origen | Uso |
|---|---|---|
| `concrete-rough` | Poly Haven `concrete_layers_02` | suelos, muros, plintos (encofrado, juntas y desconchones) |
| `steel-frame` | ambientCG `Metal029` | marcos de puerta y acero estructural oscuro |
| `safety-yellow` | ambientCG `PaintedMetal001` | guardas y chapa amarilla desgastada |
| `steel-rough` | Poly Haven `rusty_metal` | **solo acentos oxidados**: escape, fuga reventada |
| `metal-plate` | ambientCG Metal009 | acero estructural: carcasas, bridas, bastidores, depósitos |
| `painted-steel` | ambientCG PaintedMetal012 | chapa pintada desgastada (desconchones + óxido) |
| `painted-clean` | ambientCG Metal016 | chapa pintada entera (pintura fresca) |

Reglas de aplicación adquiridas:

- **El esmalte del GLB tiñe la chapa**: `baseColorFactor` del material se conserva como
  color del `MeshStandardMaterial` nuevo (convertido lineal→sRGB para conservar el
  verde/azul/gris autorado); el resto de sets usan su albedo tal cual.
- **Deterioro visual**: `painted-steel` mezcla en el fragment shader los albedos
  `painted-clean` ↔ `painted-steel` con
  `factor = clamp(0.6·deterioro + 0.4·(edad/100) + 0.3·humedad media, 0, 1)`.
  El deterioro y la edad salen del config del plano; la humedad media se actualiza en
  vivo desde `GET /api/world` mediante un uniforme compartido, sin recrear materiales.
  Al regenerar, los materiales se recomponen con el nuevo factor.
- **AO por vértices**: los assets exportan `COLOR_0` (horneado en Cycles); el visor
  conserva `vertexColors` al sustituir materiales, incluidos los texturizados.
- **Excepción deliberada al patrón por carpetas**: los calcos (`decal-label`) van
  **embebidos en el GLB** como atlas PNG generado en Blender, porque son contenido
  propio de cada máquina (número de serie, avisos) y no un set material compartido.


## Alternativas evaluadas

- **Horneado procedural en bpy** (nodos → imágenes hornadas): viable pero con pipeline
  propio adicional; sin ventaja a este presupuesto (0,42 MB). Revisitar solo si el
  presupuesto crece ~100× (≈40 MB de texturas por escenario).
- **Materiales únicos por instancia** (imágenes duplicadas por pieza): multiplicaría
  transferencia y VRAM; el tinte por instancia cubre la variación sin duplicar imágenes.
- **Detalle embebido en el GLB**: imposible de facto — glTF no transporta nodos, solo
  imágenes de textura.

## Consecuencias

- La variación visual entre piezas se produce por **tinte** (números que en la Fase 3
  sorteará el PRNG del generador según deterioro/edad) y por **sets de material** — no por
  más imágenes.
- El catálogo de materiales crece por carpetas: añadir un material al motor del visor =
  descargar un set CC0 y nombrar la carpeta como el material del GLB.
- Límite de reevaluación: presupuesto de texturas por escenario ≈ 100× el actual
  (≈40 MB) o tirones en hardware objetivo — entonces KTX2/texturas comprimidas u horneado
  procedural ([3D-ASSETS.md](../3D-ASSETS.md)).
- El contraste y la escala "visual" del hormigón son decisión de arte (elegir otro set CC0
  o ajustar el factor de repetición en ADR-0003), nunca motivo de cambiar el pipeline.
