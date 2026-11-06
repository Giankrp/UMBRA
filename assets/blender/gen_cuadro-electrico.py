"""Genera la entidad `cuadro-electrico` (ADR-0003): 0,8 × 0,3 × 1,4 m — versión industrial.
Gabinete, puerta con junta y bisagras, cierre, 3 pilotos (rojo/ámbar/verde),
ventilaciones inferiores y escuadras de fijación a muro.
Pivote: centro de la base (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_cuadro-electrico.py -- <salida.blend> <salida.glb>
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
acero = al.material_pbr("steel-rough", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "3a464c", rugosidad=0.65, metalico=0.0)
rojo = al.material_pbr("pilot-red", "a03028", rugosidad=0.5, emision_hex="a03028", emision_fuerza=1.2)
ambar = al.material_pbr("pilot-amber", "a06a28", rugosidad=0.5, emision_hex="a06a28", emision_fuerza=1.2)
verde = al.material_pbr("pilot-green", "2f8a4a", rugosidad=0.5, emision_hex="2f8a4a", emision_fuerza=1.2)

bm = bmesh.new()
al.caja(bm, (-0.4, -0.15, 0.0), (0.4, 0.12, 1.4), 0)      # gabinete
al.caja(bm, (-0.37, 0.12, 0.05), (0.37, 0.145, 1.35), 1)  # puerta
al.caja(bm, (0.355, 0.13, 0.05), (0.37, 0.15, 1.35), 0)   # junta de puerta
for z in (0.3, 1.0):                                       # bisagras
    al.caja(bm, (-0.37, 0.13, z), (-0.345, 0.15, z + 0.1), 0)
al.caja(bm, (0.30, 0.145, 0.6), (0.34, 0.15, 0.72), 0)    # cierre/tirador

# Tres pilotos con emisión permitida (indicadores, ADR-0003).
for x, mat in ((-0.3, 2), (-0.12, 3), (0.06, 4)):
    al.caja(bm, (x, 0.135, 1.15), (x + 0.05, 0.15, 1.20), mat)

# Ventilaciones inferiores y escuadras de fijación.
for z in (0.3, 0.36, 0.42):
    al.caja(bm, (-0.25, 0.13, z), (0.25, 0.145, z + 0.02), 0)
for z in (0.2, 1.2):
    for sx in (-1, 1):
        al.caja(bm, (sx * 0.35 - 0.025, -0.15, z), (sx * 0.35 + 0.025, -0.13, z + 0.08), 0)

al.objeto("cuadro-electrico", bm, [acero, pintado, rojo, ambar, verde])
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.8, 0.3, 1.4),
    objetos={"cuadro-electrico"},
    materiales={"steel-rough", "painted-steel", "pilot-red", "pilot-amber", "pilot-green"},
    z_min=0.0,
    z_max=1.4,
)
