# ADR-0003 — Convenciones de assets: unidad, ejes, pivotes y dimensiones

**Estado:** Aceptada (2026-10-27) — defaults ratificados por el usuario

## Contexto

El catálogo modular (Blender → `.glb` → Three.js) es consumido por tres lados: la autoría en Blender (Z-arriba, unidades métricas), el formato glTF (adimensional, Y-arriba) y la escena Three.js (1 unidad = 1 m implícito: cámara, luces, sombras, fog). Sin contrato escrito, cada pieza llega con escala/pivote/ejes arbitrarios y el coste se paga en el generador (offsets mágicos por pieza) o tarde (re-exportar todo el catálogo).

## Decisión

**Unidad:** 1 unidad = 1 metro; cualquier asset se autoriza a escala real en los system métricos de Blender.

**Ejes:** autoría natural en Blender (+Z arriba); el `.glb` se entrega en **Y-Up**. La edición del `.blend` puede ser GUI/MCP, pero la vía canónica de exportación es **headless por script** (`assets/blender/export_glb.py`, con `export_format='GLB'` y `export_yup=True` explícito) — la casilla manual del GUI no depende de memoria humana. Exportar a mano desde el GUI es **fallback permitido**, pero el `.glb` resultante debe pasar el mismo verificador automático (`assets-verify`).

**Pivotes (origin de cada `.glb`), por tipo:**

| Módulo | Pivote |
|---|---|
| suelo | centro de su cara superior (y=0 = nivel de suelo) |
| pared / pared con puerta/ventana | centro de su cara inferior (apoya en el suelo) |
| poste de esquina | centro de su base (apoya en el suelo) |
| tubería / conducto | centro del tramo; `tuberia-codo` centrado y `tuberia-codo-vertical` con el pivote en la esquina de ejes (el ramal vertical baja 0,3 m) |
| maquinaria | centro de su base (apoya en el suelo) |

**UVs (enmienda tras el test real del 2026-10-27):** toda primitiva exporta
`TEXCOORD_0` con **proyección métrica** — 1 unidad UV = 1 m sobre las
coordenadas del módulo, ejes elegidos por normal dominante (muros: largo×alto;
suelos: planta). El visor tesela con `RepeatWrapping`, así el hormigón CC0 se
aplica a **escala física real y coherente entre módulos**. La verificación
automática rechaza cualquier `.glb` sin UVs (sin ellas el navegador muestrearía
un único texel y las superficies se verían planas).

**Nombres:** `kebab-case` estables entre versiones (`test-cube`, `wall-straight`, `wall-door`); materiales igual (`concrete-rough`); los nombres viajan dentro del `.glb` y habilitan el mapeo entidad↔modelo y el verificador de assets.

**Dimensiones base del catálogo (MVP):**

- Módulo de pared: **4,0 m (largo) × 4,0 m (alto) × 0,2 m (grosor)**.
- Poste de esquina exterior (`corner-outer`): **0,2 × 0,2 × 4,0 m** — cierra el vértice exterior de la habitación; regla de ensamblaje: [PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md).
- Habitaciones: dimensiones en **múltiplos de 4 m** (alineado con el paso 3 del pipeline de [PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md)).
- Hueco de puerta en la pared con puerta: **1,2 m × 2,2 m** (centrado); ventanas: definición posterior.
- Tubería nominal: **Ø 0,12 m** (brida Ø 0,18 m, compatible con las bocas de `bomba` y `fuga`; `tuberia-recta` de 2,0 × 0,18 × 0,21 m y `tuberia-codo` de 0,39 × 0,39 × 0,21 m).
- `test-cube` (primer asset de verificación): **1 × 1 × 1 m**.
- **Maquinaria (primera tanda, v0)** — huellas todas ≤ 2 m para caber centradas en una celda de 4 m y dejar paso alrededor; pivote en el centro de la base (tabla de arriba, "maquinaria"):
  - `generador`: **2,0 (x) × 1,6 (y) × 1,2 (z alto) m** — cuerpo sobre bancada.
  - `bomba`: **0,8 × 0,6 × 1,0 m** — motor + cuerpo de bomba en línea.
  - `cuadro-electrico`: **0,8 × 0,3 × 1,4 m** — adossable a muro (v0 se coloca centrado en celda; el adosado con orientación a la pared llega con conexiones).
  - `deposito`: **cilindro Ø 0,6 × 1,6 m** — primer módulo NO ortoedro del catálogo: `asset_lib` gana `cilindro()` (eje Z, segmento 24 caras; la verificación de bbox sigue siendo la misma: Ø = ancho de bbox).

**Transforms:** antes de exportar, escala y rotación aplicadas (matrices limpias; el scan asent escala == 1).

**Materiales:** PBR (Principled BSDF, mapeo directo a factores glTF); conjunto pequeño compartido; sin luces embebidas en assets (las luces viven en Three.js, [FRONTEND.md](../FRONTEND.md)); emissive solo para pantallas/indicadores. Nombres v0 del catálogo: `concrete-rough` (hormigón), `steel-frame` (marco de puerta), `steel-rough` (carcasa de maquinaria), `painted-steel` (detalles pintados — plano hasta que exista set); los sets CC0 se resuelven por nombre en el visor ([ADR-0005](./0005-materiales-cc0-por-nombre.md)).

**Verificación obligatoria para todo `.glb`** (la convención se cumple pero se **comprueba**): scan programático (escala 1, pivote por tipo, patrón de nombre, bounding box = metros esperados) + render headless que se inspecciona. Un modelo no está integrado hasta pasar el flujo de [3D-ASSETS.md](../3D-ASSETS.md).

## Alternativas evaluadas

- **Export GUI manual como única vía:** depende de la disciplina recordada por asset; ejes/escala rotos se descubren tarde. Rechazada como canónica (queda como fallback verificado).
- **1 unidad = 1 cm (estilo modelado de detalle):** rompe las suposiciones métricas de Three.js y obliga a hacks de escala por importación. Rechazada.
- **Pivote al centro geométrico en todo:** el generador necesitaría matemática de offsets por tipo de pieza. Rechazada para suelos/paredes/maquinaria.

## Consecuencias

- Colocación en el generador: solo posición + rotación yaw — cero offsets ni escalas por pieza.
- La convención se vuelve test: `bounding_box(test-cube) == 1 m` corre en `just assets-verify` (y ya corría en el flujo de integración de la Fase 2).
- Las dimensiones base son estables entre versiones del catálogo; cambiarlas exige revisar todos los assets y regenerar escenas (por eso se deciden al inicio, no a mitad de camino).
