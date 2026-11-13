"""Re-hornea el AO de un `.blend` editado fuera del antiguo pipeline.

ADR-0007: el `.blend` es la fuente de verdad. Las ediciones externas (GUI,
MCP) pueden perder el atributo de color `AO`; este script lo reconstruye y
lo deja activo para que `exportar()` lo escriba como `COLOR_0`.

Uso headless (guarda el `.blend` en su sitio):
    blender --background assets/blender/<nombre>.blend --python assets/blender/bake_ao.py

Aplica los modificadores de geometría (Bevel, WeightedNormal) para hornear
sobre la malla final; conserva los modificadores de nodos (sombreado suave),
que no alteran la geometría. Después de hornear, exporta con `export_glb.py`.
"""
import os
import sys

import bpy

try:
    aqui = os.path.dirname(os.path.abspath(__file__))
except NameError:
    aqui = os.getcwd()
sys.path.insert(0, aqui)

import asset_lib as al

if not bpy.data.filepath:
    al.fallo("no hay .blend abierto: pásalo a Blender como fichero principal")

mallas = [obj for obj in bpy.data.objects if obj.type == "MESH"]
if not mallas:
    al.fallo(f"{bpy.data.filepath}: no hay mallas")

if bpy.context.object is not None and bpy.context.object.mode != "OBJECT":
    bpy.ops.object.mode_set(mode="OBJECT")

for obj in mallas:
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj

    for modificador in list(obj.modifiers):
        if modificador.type == "NODES":
            print(f"AVISO: se conserva el modificador de nodos {modificador.name!r}")
            continue
        bpy.ops.object.modifier_apply(modifier=modificador.name)

    for atributo in list(obj.data.color_attributes):
        if atributo.name == "AO" or atributo.name.startswith("AO."):
            obj.data.color_attributes.remove(atributo)

    bpy.context.scene.render.bake.use_selected_to_active = False
    al.hornear_ao(obj)
    print(f"OK: {obj.name} → color activo {obj.data.color_attributes.active_color_name!r}")

bpy.ops.wm.save_mainfile()
print(f"OK: AO horneado y .blend guardado en {bpy.data.filepath}")
