"""Genera la entidad `bomba` (ADR-0003): 0,8 × 0,6 × 1,0 m — versión industrial.
Base, motor horizontal en X, voluta, acople, aspiración con brida y descarga
en cuello de ganso que remata a 1,0 m. Pivote: centro de la base.
Uso headless:
    blender --background --python assets/blender/gen_bomba.py -- <salida.blend> <salida.glb>
"""
import os
import sys

import bmesh

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

args = al.args_headless()
if len(args) != 2:
    al.fallo("se esperan dos argumentos: <salida.blend> <salida.glb>")
blend, glb = args

al.escena_nueva()
hormigon = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)
acero = al.material_pbr("steel-rough", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "3a464c", rugosidad=0.65, metalico=0.0)

bm = bmesh.new()
al.caja(bm, (-0.4, -0.3, 0.0), (0.4, 0.3, 0.1), 0)                  # base
al.cilindro(bm, (-0.32, 0.0, 0.26), 0.16, 0.25, 2, eje="x")        # motor horizontal
al.cilindro(bm, (-0.05, 0.0, 0.32), 0.22, 0.2, 1, eje="x")         # voluta
al.caja(bm, (-0.1, -0.06, 0.15), (-0.05, 0.06, 0.4), 1)            # acople

# Aspiración vertical con brida.
al.cilindro(bm, (-0.15, 0.0, 0.26), 0.06, 0.15, 1)
al.cilindro(bm, (-0.15, 0.0, 0.41), 0.1, 0.03, 1)

# Descarga en cuello de ganso: sube 0,55, sale en Y y remata vertical a 1,0 m.
al.cilindro(bm, (0.1, 0.0, 0.32), 0.07, 0.55, 1)                   # subida
al.cilindro(bm, (0.1, -0.15, 0.87), 0.07, 0.15, 1, eje="y")        # codo frontal
al.cilindro(bm, (0.1, 0.0, 0.87), 0.07, 0.13, 1)                   # remate a 1,0 m

# Bridas de la descarga.
al.cilindro(bm, (0.1, 0.0, 0.32), 0.1, 0.03, 1)
al.cilindro(bm, (0.1, 0.0, 0.87), 0.1, 0.03, 1)

# Tornillos de la base.
for x in (-0.32, 0.32):
    for y in (-0.22, 0.22):
        al.caja(bm, (x - 0.03, y - 0.03, 0.1), (x + 0.03, y + 0.03, 0.13), 1)

al.objeto("bomba", bm, [hormigon, acero, pintado])
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.8, 0.6, 1.0),
    objetos={"bomba"},
    materiales={"concrete-rough", "steel-rough", "painted-steel"},
    z_min=0.0,
    z_max=1.0,
)
