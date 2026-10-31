# ADR-0003 — Convenciones de assets: unidad, ejes, pivotes y dimensiones

**Estado:** Aceptada (2026-10-27) — defaults ratificados por el usuario

## Contexto

El catálogo modular (Blender → `.glb` → Three.js) es consumido por tres lados: la autoría en Blender (Z-arriba, unidades métricas), el formato glTF (adimensional, Y-arriba) y la escena Three.js (1 unidad = 1 m implícito: cámara, luces, sombras, fog). Sin contrato escrito, cada pieza llega con escala/pivote/ejes arbitrarios y el coste se paga en el generador (offsets mágicos por pieza) o tarde (re-exportar todo el catálogo).

## Decisión

**Unidad:** 1 unidad = 1 metro; cualquier asset se autoriza a escala real en los system métricos de Blender.

**Ejes:** autoría natural en Blender (+Z arriba); el `.glb` se entrega en **Y-Up**. La vía canónica de exportación es **headless por script** (`bpy.ops.export_scene.gltf` con `export_format='GLB'` y `export_yup=True` explícito) — la casilla manual del GUI no depende de memoria humana. Exportar a mano desde el GUI es **fallback permitido**, pero el `.glb` resultante debe pasar el mismo verificador automático que la ruta por script.

**Pivotes (origin de cada `.glb`), por tipo:**

| Módulo | Pivote |
|---|---|
| suelo | centro de su cara superior (y=0 = nivel de suelo) |
| pared / pared con puerta/ventana | centro de su cara inferior (apoya en el suelo) |
| poste de esquina | centro de su base (apoya en el suelo) |
| tubería / conducto | inicio del eje, en el primer punto de unión |
| maquinaria | centro de su base (apoya en el suelo) |

**UVs (enmienda tras el test real del 2026-10-27):** toda primitiva exporta
`TEXCOORD_0` con **proyección métrica** — 1 unidad UV = 1 m sobre las
coordenadas del módulo, ejes elegidos por normal dominante (muros: largo×alto;
suelos: planta). El visor tesela con `RepeatWrapping`, así el hormigón CC0 se
aplica a **escala física real y coherente entre módulos**. La verificación
automática rechaza cualquier `.glb` sin UVs (sin ellas el navegador muestrearía
un único texel y las superficies se verían planas).

**Nombres:** `kebab-case` estables entre versiones (`test-cube`, `wall-straight`, `wall-door`); materiales igual (`concrete-rough`); los nombres viajan dentro del `.glb` y habilitan el mapeo entidad↔modelo y el scan por script.

**Dimensiones base del catálogo (MVP):**

- Módulo de pared: **4,0 m (largo) × 4,0 m (alto) × 0,2 m (grosor)**.
- Poste de esquina exterior (`corner-outer`): **0,2 × 0,2 × 4,0 m** — cierra el vértice exterior de la habitación; regla de ensamblaje: [PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md).
- Habitaciones: dimensiones en **múltiplos de 4 m** (alineado con el paso 3 del pipeline de [PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md)).
- Hueco de puerta en la pared con puerta: **1,2 m × 2,2 m** (centrado); ventanas: definición posterior.
- Tubería nominal: **Ø 0,25 m**.
- `test-cube` (primer asset de verificación): **1 × 1 × 1 m**.

**Transforms:** antes de exportar, escala y rotación aplicadas (matrices limpias; el scan asent escala == 1).

**Materiales:** PBR (Principled BSDF, mapeo directo a factores glTF); conjunto pequeño compartido; sin luces embebidas en assets (las luces viven en Three.js, [FRONTEND.md](../FRONTEND.md)); emissive solo para pantallas/indicadores.

**Verificación obligatoria para todo `.glb`** (la convención se cumple pero se **comprueba**): scan programático (escala 1, pivote por tipo, patrón de nombre, bounding box = metros esperados) + render headless que se inspecciona. Un modelo no está integrado hasta pasar el flujo de [3D-ASSETS.md](../3D-ASSETS.md).

## Alternativas evaluadas

- **Export GUI manual como única vía:** depende de la disciplina recordada por asset; ejes/escala rotos se descubren tarde. Rechazada como canónica (queda como fallback verificado).
- **1 unidad = 1 cm (estilo modelado de detalle):** rompe las suposiciones métricas de Three.js y obliga a hacks de escala por importación. Rechazada.
- **Pivote al centro geométrico en todo:** el generador necesitaría matemática de offsets por tipo de pieza. Rechazada para suelos/paredes/maquinaria.

## Consecuencias

- Colocación en el generador: solo posición + rotación yaw — cero offsets ni escalas por pieza.
- La convención se vuelve test: `bounding_box(test-cube) == 1 m` corre dentro del flujo de integración (Fase 2).
- Las dimensiones base son estables entre versiones del catálogo; cambiarlas exige revisar todos los assets y regenerar escenas (por eso se deciden al inicio, no a mitad de camino).
