"""Utilidades compartidas de autoría, exportación y verificación de assets.

Contrato normativo: docs/decisions/0003-asset-conventions.md (ADR-0003) —
1 unidad = 1 m, `.glb` en Y-Up, pivotes consistentes, nombres kebab-case.
Autoría: docs/decisions/0007-blend-fuente-de-verdad-assets.md (ADR-0007) —
el `.blend` es la fuente de verdad; el `.glb` se exporta con `export_glb.py`
y se comprueba contra `asset-contracts.json`. Los antiguos `gen_*.py` viven
en `legacy/` como referencia histórica y no forman parte del flujo.
"""
import json
import math
import os
import sys

import bmesh
import bpy
import mathutils

TOL = 1e-4


def fallo(mensaje):
    """Aborta el proceso con código de salida 1."""
    print(f"FALLO: {mensaje}")
    raise SystemExit(1)


def args_headless():
    """Argumentos del generador: todo lo que sigue a `--` en la línea de órdenes."""
    return sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []


def import_de_la_libreria():
    """Bloque estándar para importar esta librería desde un script vecino."""
    try:
        aqui = os.path.dirname(os.path.abspath(__file__))
    except NameError:  # __file__ puede faltar según cómo Blender ejecute el script
        aqui = os.getcwd()
    if aqui not in sys.path:
        sys.path.insert(0, aqui)


def escena_nueva():
    """Escena vacía en unidades métricas (1 unidad = 1 m, ADR-0003)."""
    bpy.ops.wm.read_factory_settings(use_empty=True)
    escena = bpy.context.scene
    escena.unit_settings.system = "METRIC"
    escena.unit_settings.scale_length = 1.0
    return escena


def srgb_a_linear(hex_srgb):
    """#RRGGBB (sRGB) → RGB lineal (el espacio que espera `base_color`)."""
    rgb = [int(hex_srgb[i:i + 2], 16) / 255.0 for i in (0, 2, 4)]
    return [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in rgb]


def material_pbr(nombre, hex_srgb, rugosidad=0.9, metalico=0.0, emision_hex=None, emision_fuerza=1.0):
    """Material PBR (Principled BSDF → mapeo directo a factores glTF, ADR-0003).

    `emision_hex` (opcional) activa Emission Color/Strength — permitido solo
    para pantallas e indicadores (ADR-0003: sin luces embebidas en assets).
    """
    material = bpy.data.materials.new(nombre)
    bsdf = material.node_tree.nodes["Principled BSDF"]
    bsdf.inputs["Base Color"].default_value = (*srgb_a_linear(hex_srgb), 1.0)
    bsdf.inputs["Roughness"].default_value = rugosidad
    bsdf.inputs["Metallic"].default_value = metalico
    # Color de viewport: los renders de verificación en Workbench (modo
    # MATERIAL) leen esto, no el Base Color del BSDF — sin él todo se ve gris.
    material.diffuse_color = (*srgb_a_linear(hex_srgb), 1.0)
    if emision_hex is not None:
        bsdf.inputs["Emission Color"].default_value = (*srgb_a_linear(emision_hex), 1.0)
        bsdf.inputs["Emission Strength"].default_value = emision_fuerza
    return material


def caja(bm, pmin, pmax, indice_material=0):
    """Añade a `bm` un ortoedro entre las esquinas `pmin` y `pmax` (metros).

    Los ortoedros deben tocarse a tope, sin solapar volúmenes ni dejar
    caras coplanares con la misma normal (provocarían z-fighting). UVs
    métricas: 1 unidad UV = 1 m — el visor tesela la textura CC0 a escala
    física real en cualquier módulo (conención: ADR-0003).
    """
    a, b = mathutils.Vector(pmin), mathutils.Vector(pmax)
    pmin = mathutils.Vector((min(a.x, b.x), min(a.y, b.y), min(a.z, b.z)))
    pmax = mathutils.Vector((max(a.x, b.x), max(a.y, b.y), max(a.z, b.z)))
    matriz = mathutils.Matrix.LocRotScale((pmin + pmax) / 2, None, pmax - pmin)
    creada = bmesh.ops.create_cube(bm, size=1.0, matrix=matriz, calc_uvs=True)
    capa_uv = bm.loops.layers.uv.verify()  # fallaba en silencio sin esto:
    # GLB sin TEXCOORD_0 → el visor muestreaba un único texel (superficie plana)
    for vertice in creada["verts"]:
        for cara in vertice.link_faces:
            cara.material_index = indice_material
            normal = cara.normal
            for bucle in cara.loops:
                co = bucle.vert.co
                if abs(normal.x) >= abs(normal.y) and abs(normal.x) >= abs(normal.z):
                    bucle[capa_uv].uv = (co.z, co.y)
                elif abs(normal.y) >= abs(normal.z):
                    bucle[capa_uv].uv = (co.x, co.z)
                else:
                    bucle[capa_uv].uv = (co.x, co.y)


def cilindro(bm, base, radio, alto, indice_material=0, segmentos=24, eje="z"):
    """Cilindro de eje `eje` ("x"|"y"|"z") desde `base` hasta base+eje·alto.
    `base` = centro de la cara inferior EN EL SENTIDO del eje (metros).
    Incluye anillos axiales intermedios para que el AO horneado quede
    localizado en las uniones, UVs laterales continuas (sin salto atan2 en ±π)
    y proyección plana métrica en ambas tapas para cualquier eje.
    """
    if eje == "z":
        u_vec = mathutils.Vector((1, 0, 0))
        v_vec = mathutils.Vector((0, 1, 0))
        w_vec = mathutils.Vector((0, 0, 1))
    elif eje == "y":
        u_vec = mathutils.Vector((0, 0, 1))
        v_vec = mathutils.Vector((1, 0, 0))
        w_vec = mathutils.Vector((0, 1, 0))
    elif eje == "x":
        u_vec = mathutils.Vector((0, 1, 0))
        v_vec = mathutils.Vector((0, 0, 1))
        w_vec = mathutils.Vector((1, 0, 0))
    else:
        fallo(f"cilindro: eje desconocido {eje!r} (usa 'x', 'y' o 'z')")

    base_vec = mathutils.Vector(base)
    tramos = max(1, min(16, int(round(alto / 0.12))))
    capa_uv = bm.loops.layers.uv.verify()

    anillos = []
    for k in range(tramos + 1):
        h = alto * k / tramos
        centro_anillo = base_vec + w_vec * h
        anillo = []
        for s in range(segmentos):
            a = math.tau * s / segmentos
            pos = centro_anillo + u_vec * (radio * math.cos(a)) + v_vec * (radio * math.sin(a))
            anillo.append(bm.verts.new(pos))
        anillos.append((anillo, h))

    for k in range(tramos):
        (a0, h0), (a1, h1) = anillos[k], anillos[k + 1]
        for s in range(segmentos):
            s1 = (s + 1) % segmentos
            cara = bm.faces.new((a0[s], a0[s1], a1[s1], a1[s]))
            cara.material_index = indice_material
            u0 = (math.tau * s / segmentos) * radio
            u1 = (math.tau * (s + 1) / segmentos) * radio
            for bucle, coord in zip(cara.loops, ((u0, h0), (u1, h0), (u1, h1), (u0, h1))):
                bucle[capa_uv].uv = coord

    for verts_tapa in (list(reversed(anillos[0][0])), anillos[-1][0]):
        tapa = bm.faces.new(verts_tapa)
        tapa.material_index = indice_material
        for bucle in tapa.loops:
            co = bucle.vert.co
            bucle[capa_uv].uv = (co.dot(u_vec), co.dot(v_vec))


def esfera(bm, centro, radios, indice_material=0, segmentos=16, anillos=8):
    """Elipsoide centrada en `centro` con radios por eje — p. ej. cabezal
    abombado (r, r, r·0.35). UVs por normal dominante (misma proyección que
    `caja`: TEXCOORD_0 garantizado).
    """
    creado = bmesh.ops.create_uvsphere(
        bm, u_segments=segmentos, v_segments=anillos, radius=1.0,
        matrix=mathutils.Matrix.LocRotScale(centro, None, radios), calc_uvs=True,
    )
    capa_uv = bm.loops.layers.uv.verify()
    for vertice in creado["verts"]:
        for cara in vertice.link_faces:
            cara.material_index = indice_material
            normal = cara.normal
            for bucle in cara.loops:
                co = bucle.vert.co
                if abs(normal.x) >= abs(normal.y) and abs(normal.x) >= abs(normal.z):
                    bucle[capa_uv].uv = (co.z, co.y)
                elif abs(normal.y) >= abs(normal.z):
                    bucle[capa_uv].uv = (co.x, co.z)
                else:
                    bucle[capa_uv].uv = (co.x, co.y)


def objeto(nombre, bm, materiales):
    """Convierte el bmesh en un objeto enlazado a la escena, con matrices limpias."""
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    datos = bpy.data.meshes.new(nombre)
    bm.to_mesh(datos)
    bm.free()
    for material in materiales:
        datos.materials.append(material)
    pieza = bpy.data.objects.new(nombre, datos)
    bpy.context.scene.collection.objects.link(pieza)
    return pieza


def acabar(pieza, ancho=0.008, limite=40.0, suave=35.0):
    """Acabado anti-juguete: chaflán pequeño en aristas + sombreado suave por
    ángulo. Un ortoedro con aristas a 90° exactos y cilindros facetados lee
    como plástico de juguete; el chaflán (donde quepa — `clamp_overlap` protege
    pernos y láminas finas) da la línea de luz de las aristas metálicas, y la
    sombra suave redondea los cilindros sin tocar las caras planas (el límite
    de ángulo deja las esquinas de 90° nítidas). Se APLICA al mallado antes de
    exportar: el .glb va sin modificadores, y el glTF exportador escribe los
    normales partida (custom split normals) que Three.js lee directamente.
    """
    vista = bpy.context.view_layer
    for o in vista.objects:
        o.select_set(o == pieza)
    vista.objects.active = pieza
    bisel = pieza.modifiers.new("acabado", "BEVEL")
    bisel.width = ancho
    bisel.segments = 1  # chaflán vivo (1 sección): la mitad de vértices que la
    # opción redondeada — con textura óxida encima la diferencia es invisible.
    bisel.limit_method = "ANGLE"
    bisel.angle_limit = math.radians(limite)
    bisel.use_clamp_overlap = True
    bisel.harden_normals = False
    bpy.ops.object.modifier_apply(modifier=bisel.name)
    bpy.ops.object.shade_auto_smooth(angle=math.radians(suave))


def hornear_ao(pieza, muestras=48, piso_ao=0.25):
    """Hornea oclusión ambiental (Cycles) en un atributo de esquina `AO`.

    Hornear en `CORNER` evita que las tapas ocultas o en contacto a tope
    contaminen de negro las caras laterales exteriores que comparten vértice,
    y `piso_ao` preserva luz ambiental mínima en grietas profundas. Se exporta
    como COLOR_0 (glTF) y el visor lo multiplica sobre la base.
    """
    escena = bpy.context.scene
    escena.render.engine = "CYCLES"
    escena.cycles.samples = muestras
    escena.cycles.device = "CPU"
    vista = bpy.context.view_layer
    for o in vista.objects:
        o.select_set(o == pieza)
    vista.objects.active = pieza
    malla = pieza.data
    attr = malla.color_attributes.new(name="AO", type="FLOAT_COLOR", domain="CORNER")
    malla.color_attributes.active_color = attr
    escena.render.bake.target = "VERTEX_COLORS"
    bpy.ops.object.bake(type="AO", target="VERTEX_COLORS", use_clear=True)
    rango = 1.0 - piso_ao
    for item in attr.data:
        r, g, b, a = item.color
        item.color = (
            piso_ao + rango * max(0.0, min(1.0, r)),
            piso_ao + rango * max(0.0, min(1.0, g)),
            piso_ao + rango * max(0.0, min(1.0, b)),
            a,
        )
    print(f"OK: AO horneado en {pieza.name} ({len(malla.vertices)} vértices)")


def tubo_curvo(bm, puntos, radio, indice_material=0, segmentos=10, por_tramo=8):
    """Tubo siguiendo una Catmull-Rom por `puntos` (mangueras, cables, codos).

    Sin esto, toda manguera o codo era un cilindro recto: la catenaria y los
    codos suaves son de las señales de realismo más baratas que existen. UVs
    métricas (ángulo·radio, longitud de arco) como el resto de la librería.
    """
    pts = [mathutils.Vector(p) for p in puntos]
    if len(pts) < 2:
        fallo("tubo_curvo: se necesitan al menos 2 puntos")
    # Muestreo Catmull-Rom con extremos duplicados (curva pasa por los puntos).
    muestras = []
    for i in range(len(pts) - 1):
        p0 = pts[i - 1] if i > 0 else pts[i]
        p1, p2 = pts[i], pts[i + 1]
        p3 = pts[i + 2] if i + 2 < len(pts) else pts[i + 1]
        for k in range(por_tramo):
            t = k / por_tramo
            t2, t3 = t * t, t * t * t
            p = 0.5 * (
                2 * p1
                + (-p0 + p2) * t
                + (2 * p0 - 5 * p1 + 4 * p2 - p3) * t2
                + (-p0 + 3 * p1 - 3 * p2 + p3) * t3
            )
            muestras.append(p)
    muestras.append(pts[-1])

    capa_uv = bm.loops.layers.uv.verify()
    anillos = []
    arco = 0.0
    for idx, p in enumerate(muestras):
        anterior = muestras[max(0, idx - 1)]
        siguiente = muestras[min(len(muestras) - 1, idx + 1)]
        tangente = (siguiente - anterior)
        if tangente.length < 1e-8:
            tangente = mathutils.Vector((0, 0, 1))
        tangente.normalize()
        # Base perpendicular estable (evita giros bruscos en curvas planas).
        ref = mathutils.Vector((0, 0, 1)) if abs(tangente.z) < 0.9 else mathutils.Vector((0, 1, 0))
        u = tangente.cross(ref).normalized()
        v = tangente.cross(u).normalized()
        if idx > 0:
            arco += (p - muestras[idx - 1]).length
        anillo = []
        for s in range(segmentos):
            a = math.tau * s / segmentos
            pos = p + u * (radio * math.cos(a)) + v * (radio * math.sin(a))
            anillo.append(bm.verts.new(pos))
        anillos.append((anillo, arco))

    for i in range(len(anillos) - 1):
        (a0, arco0), (a1, arco1) = anillos[i], anillos[i + 1]
        for s in range(segmentos):
            s1 = (s + 1) % segmentos
            cara = bm.faces.new((a0[s], a0[s1], a1[s1], a1[s]))
            cara.material_index = indice_material
            uv = [
                (a * radio, arco0) for a in (math.tau * s / segmentos, math.tau * s1 / segmentos)
            ]
            for bucle, coord in zip(cara.loops, (uv[0], uv[1], (uv[1][0], arco1), (uv[0][0], arco1))):
                bucle[capa_uv].uv = coord
    # Tapas con normales hacia fuera en ambos extremos.
    for verts_tapa in (list(reversed(anillos[0][0])), anillos[-1][0]):
        cara = bm.faces.new(verts_tapa)
        cara.material_index = indice_material
        for bucle in cara.loops:
            bucle[capa_uv].uv = (bucle.vert.co.x, bucle.vert.co.y)


def material_decal(nombre, ruta_png="calcos.png"):
    """Material de calco: atlas PNG empaquetado en el .blend (el .glb lo embebe).

    Los calcos (avisos, números de serie, tensión) son texto impreso: se
    aplican como mapa de color sin PBR propio — su superficie es pintura.
    Resuelve rutas relativas al directorio de `asset_lib.py` (`assets/blender/`).
    """
    candidata = ruta_png
    if not os.path.isabs(candidata) or not os.path.exists(candidata):
        aqui = os.path.dirname(os.path.abspath(__file__))
        candidata = os.path.join(aqui, os.path.basename(ruta_png))
    img = bpy.data.images.load(os.path.abspath(candidata))
    img.pack()
    material = bpy.data.materials.new(nombre)
    nt = material.node_tree
    bsdf = nt.nodes["Principled BSDF"]
    bsdf.inputs["Roughness"].default_value = 0.8
    bsdf.inputs["Metallic"].default_value = 0.0
    nodo = nt.nodes.new("ShaderNodeTexImage")
    nodo.image = img
    nt.links.new(nodo.outputs["Color"], bsdf.inputs["Base Color"])
    return material


def placa_calco(bm, pmin, pmax, celda, indice_material=0, celdas=(2, 2)):
    """Placa fina con las UVs apuntando a una celda del atlas de calcos.

    `celda` = (columna, fila) desde la esquina inferior izquierda del atlas.
    Cada cara se mapea a la celda COMPLETA (u/v 0–1 de la celda según la
    posición del vértice en la cara), invirtiendo `u` según el signo de la
    normal exterior para que el texto nunca quede en espejo.
    """
    a, b = mathutils.Vector(pmin), mathutils.Vector(pmax)
    pmin = mathutils.Vector((min(a.x, b.x), min(a.y, b.y), min(a.z, b.z)))
    pmax = mathutils.Vector((max(a.x, b.x), max(a.y, b.y), max(a.z, b.z)))
    tam = pmax - pmin
    u0 = celda[0] / celdas[0]
    v0 = celda[1] / celdas[1]
    du, dv = 1 / celdas[0], 1 / celdas[1]
    creada = bmesh.ops.create_cube(
        bm, size=1.0,
        matrix=mathutils.Matrix.LocRotScale((pmin + pmax) / 2, None, tam),
        calc_uvs=True,
    )
    bm.normal_update()  # normales listas para decidir la proyección por cara
    capa_uv = bm.loops.layers.uv.verify()
    for vertice in creada["verts"]:
        for cara in vertice.link_faces:
            cara.material_index = indice_material
            normal = cara.normal
            for bucle in cara.loops:
                co = bucle.vert.co
                if abs(normal.y) >= abs(normal.x) and abs(normal.y) >= abs(normal.z):
                    u = (co.x - pmin.x) / max(tam.x, 1e-6)
                    if normal.y > 0:
                        u = 1.0 - u
                    v = (co.z - pmin.z) / max(tam.z, 1e-6)
                elif abs(normal.z) >= abs(normal.x):
                    u = (co.x - pmin.x) / max(tam.x, 1e-6)
                    if normal.z < 0:
                        u = 1.0 - u
                    v = (co.y - pmin.y) / max(tam.y, 1e-6)
                else:
                    u = (co.y - pmin.y) / max(tam.y, 1e-6)
                    if normal.x < 0:
                        u = 1.0 - u
                    v = (co.z - pmin.z) / max(tam.z, 1e-6)
                bucle[capa_uv].uv = (u0 + u * du, v0 + v * dv)


def guardar_blend(ruta):
    bpy.ops.wm.save_as_mainfile(filepath=os.path.abspath(ruta))
    print(f"OK: .blend guardado en {ruta}")


def exportar(ruta_glb):
    """Exporta la escena actual a `.glb` en Y-Up (vía canónica, ADR-0003).

    Incluye `COLOR_0` (AO horneado) cuando la malla tiene el atributo activo.
    """
    argumentos = dict(
        filepath=os.path.abspath(ruta_glb),
        export_format="GLB",
        export_yup=True,
    )
    try:
        bpy.ops.export_scene.gltf(**argumentos, export_vertex_color="ACTIVE")
    except TypeError:
        bpy.ops.export_scene.gltf(**argumentos)
    print(f"OK: .glb exportado en {ruta_glb}")


def verificar(
    ruta_glb,
    dims=None,
    objetos=None,
    materiales=None,
    z_min=None,
    z_max=None,
    atributos=("TEXCOORD_0",),
):
    """Re-importa el `.glb` en una escena vacía y comprueba los invariantes de ADR-0003.

    `dims` son las medidas (x, y, z) esperadas en metros en espacio Z-Up de
    Blender; `objetos` y `materiales`, los nombres exactos kebab-case; y
    `z_min`/`z_max` la cota del pivote (base en 0 para lo que apoya en el
    suelo; cara superior en 0 para suelos). `atributos` son los atributos
    glTF que deben existir en todas las primitivas (TEXCOORD_0 siempre; los
    assets de escena exigen además COLOR_0 para el AO horneado). Lo no pasado
    no se comprueba, salvo la escala == 1, que siempre se verifica.
    """
    bpy.ops.wm.read_factory_settings(use_empty=True)
    bpy.ops.import_scene.gltf(filepath=os.path.abspath(ruta_glb))
    escena = bpy.context.scene

    mallas = [o for o in escena.objects if o.type == "MESH"]
    if not mallas:
        fallo(f"{ruta_glb}: el .glb no contiene mallas")
    for pieza in mallas:
        if any(abs(s - 1.0) > TOL for s in pieza.scale):
            fallo(f"{ruta_glb}: escala != 1 en {pieza.name}: {tuple(pieza.scale)}")

    esquinas = [o.matrix_world @ mathutils.Vector(c) for o in mallas for c in o.bound_box]
    mins = [min(e[i] for e in esquinas) for i in range(3)]
    maxs = [max(e[i] for e in esquinas) for i in range(3)]
    medidas = [b - a for a, b in zip(mins, maxs)]
    if dims is not None and any(abs(d - e) > TOL for d, e in zip(medidas, dims)):
        obtenidas = "×".join(f"{d:.4f}" for d in medidas)
        esperadas = "×".join(str(d) for d in dims)
        fallo(f"{ruta_glb}: bbox {obtenidas} m, esperaba {esperadas} m")
    if z_min is not None and abs(mins[2] - z_min) > TOL:
        fallo(f"{ruta_glb}: pivote — z_min = {mins[2]}, esperaba {z_min}")
    if z_max is not None and abs(maxs[2] - z_max) > TOL:
        fallo(f"{ruta_glb}: pivote — z_max = {maxs[2]}, esperaba {z_max}")
    if objetos is not None and {o.name for o in escena.objects} != set(objetos):
        fallo(f"{ruta_glb}: objetos {[o.name for o in escena.objects]}, esperaba {sorted(objetos)}")
    if materiales is not None:
        presentes = {m.name for m in bpy.data.materials}
        faltan = set(materiales) - presentes
        if faltan:
            fallo(f"{ruta_glb}: faltan materiales {sorted(faltan)}; hay {sorted(presentes)}")

    cotas = f"z ∈ [{mins[2]:.4f}, {maxs[2]:.4f}]"
    bbox = "×".join(f"{d:.4f}" for d in medidas)

    # Atributos obligatorios en TODAS las primitivas: sin TEXCOORD_0 el
    # material texturizado muestrea un único texel; sin COLOR_0 se pierde el
    # AO horneado — verificación de ADR-0003 sobre el JSON interno del GLB.
    with open(os.path.abspath(ruta_glb), "rb") as fichero:
        bytes_glb = fichero.read()
    longitud_json = int.from_bytes(bytes_glb[12:16], "little")
    json_gltf = json.loads(bytes_glb[20:20 + longitud_json])
    for indice_malla, malla in enumerate(json_gltf.get("meshes", [])):
        for indice_primitiva, primitiva in enumerate(malla.get("primitives", [])):
            for atributo in atributos:
                if atributo not in primitiva.get("attributes", {}):
                    fallo(
                        f"{ruta_glb}: primitiva {indice_malla}.{indice_primitiva} "
                        f"sin {atributo}"
                    )

    print(f"OK: verificación superada — {ruta_glb}: bbox {bbox} m, {cotas}")
