"""Librería compartida de los generadores de assets de UMBRA (Blender headless).

Contrato normativo: docs/decisions/0003-asset-conventions.md (ADR-0003) —
1 unidad = 1 m, `.glb` en Y-Up, pivotes consistentes, nombres kebab-case.
Estrategia de autoría: docs/decisions/0004-script-generated-assets.md (ADR-0004).

Flujo por asset: cada `gen_*.py` construye su escena, guarda el `.blend` y
llama a `exportar()` + `verificar()`; `export_glb.py` reutiliza esta librería
para `.blend` editados a mano en la GUI.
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
    """Aborta el generador con código de salida 1."""
    print(f"FALLO: {mensaje}")
    raise SystemExit(1)


def args_headless():
    """Argumentos del generador: todo lo que sigue a `--` en la línea de órdenes."""
    return sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []


def import_de_la_libreria():
    """Bloque estándar para importar esta librería desde un `gen_*.py` vecino."""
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
    pmin, pmax = mathutils.Vector(pmin), mathutils.Vector(pmax)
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
    UVs coherentes: lateral θ·radio (plano perpendicular al eje) y distancia
    axial desde la base; tapa eje Z: proyección plana XY (como `caja`).
    """
    if eje == "z":
        centro = (base[0], base[1], base[2] + alto / 2)
        rotacion = None
    elif eje == "y":
        centro = (base[0], base[1] + alto / 2, base[2])
        rotacion = mathutils.Euler((math.pi / 2, 0, 0))
    elif eje == "x":
        centro = (base[0] + alto / 2, base[1], base[2])
        rotacion = mathutils.Euler((0, math.pi / 2, 0))
    else:
        al.fallo(f"cilindro: eje desconocido {eje!r} (usa 'x', 'y' o 'z')")

    creado = bmesh.ops.create_cone(
        bm, cap_ends=True, cap_tris=False, segments=segmentos,
        radius1=radio, radius2=radio, depth=alto,
        matrix=mathutils.Matrix.LocRotScale(centro, rotacion, (1, 1, 1)),
        calc_uvs=True,
    )
    capa_uv = bm.loops.layers.uv.verify()
    for vertice in creado["verts"]:
        for cara in vertice.link_faces:
            cara.material_index = indice_material
            for bucle in cara.loops:
                co = bucle.vert.co
                if eje == "z" and abs(cara.normal.z) > 0.7:
                    bucle[capa_uv].uv = (co.x, co.y)  # tapa: plano XY
                elif eje == "z":
                    angulo = math.atan2(co.y - base[1], co.x - base[0])
                    bucle[capa_uv].uv = (angulo * radio, co.z - base[2])
                elif eje == "y":
                    angulo = math.atan2(co.z - base[2], co.x - base[0])
                    bucle[capa_uv].uv = (angulo * radio, co.y - base[1])
                else:  # eje x
                    angulo = math.atan2(co.z - base[2], co.y - base[1])
                    bucle[capa_uv].uv = (angulo * radio, co.x - base[0])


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
    datos = bpy.data.meshes.new(nombre)
    bm.to_mesh(datos)
    bm.free()
    for material in materiales:
        datos.materials.append(material)
    pieza = bpy.data.objects.new(nombre, datos)
    bpy.context.scene.collection.objects.link(pieza)
    return pieza


def guardar_blend(ruta):
    bpy.ops.wm.save_as_mainfile(filepath=os.path.abspath(ruta))
    print(f"OK: .blend guardado en {ruta}")


def exportar(ruta_glb):
    """Exporta la escena actual a `.glb` en Y-Up (vía canónica, ADR-0003)."""
    bpy.ops.export_scene.gltf(
        filepath=os.path.abspath(ruta_glb),
        export_format="GLB",
        export_yup=True,  # explícito: el .glb se entrega en Y-Up (ADR-0003)
    )
    print(f"OK: .glb exportado en {ruta_glb}")


def verificar(ruta_glb, dims=None, objetos=None, materiales=None, z_min=None, z_max=None):
    """Re-importa el `.glb` en una escena vacía y comprueba los invariantes de ADR-0003.

    `dims` son las medidas (x, y, z) esperadas en metros en espacio Z-Up de
    Blender; `objetos` y `materiales`, los nombres exactos kebab-case; y
    `z_min`/`z_max` la cota del pivote (base en 0 para lo que apoya en el
    suelo; cara superior en 0 para suelos). Lo no pasado no se comprueba,
    salvo la escala == 1, que siempre se verifica.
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

    # TEXCOORD_0 en TODAS las primitivas: sin UVs el material texturizado del
    # visor muestrearía un único texel (superficie plana aunque todo lo demás
    # pase) — verificación de ADR-0003 sobre el JSON interno del GLB.
    with open(os.path.abspath(ruta_glb), "rb") as fichero:
        bytes_glb = fichero.read()
    longitud_json = int.from_bytes(bytes_glb[12:16], "little")
    json_gltf = json.loads(bytes_glb[20:20 + longitud_json])
    for indice_malla, malla in enumerate(json_gltf.get("meshes", [])):
        for indice_primitiva, primitiva in enumerate(malla.get("primitives", [])):
            if "TEXCOORD_0" not in primitiva.get("attributes", {}):
                fallo(
                    f"{ruta_glb}: primitiva {indice_malla}.{indice_primitiva} "
                    "sin TEXCOORD_0 (UVs métricas ausentes)"
                )

    print(f"OK: verificación superada — {ruta_glb}: bbox {bbox} m, {cotas}")
