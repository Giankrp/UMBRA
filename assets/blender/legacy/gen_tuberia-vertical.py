"""Genera el módulo `tuberia-vertical` (ADR-0003): tramo vertical de 2,6 m,
Ø 0,12 m, con bridas empernadas en ambos extremos y dos anillos de unión.
Pivote: centro del tramo (y = z = 0) — convención de tubería (ADR-0003):
el módulo se coloca con su centro a media altura; los extremos quedan a ±1,3.
Uso headless:
    blender --background --python assets/blender/gen_tuberia-vertical.py -- <salida.blend> <salida.glb>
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
acero = al.material_pbr("metal-plate", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "2f5d78", rugosidad=0.55, metalico=0.0)

ACERO, PINTADO = 0, 1

bm = bmesh.new()

# Tramo vertical (de z=0 a 2,6) y bridas en ambos extremos.
al.cilindro(bm, (0.0, 0.0, 0.0), 0.06, 2.6, PINTADO, segmentos=32)
for z in (0.0, 2.57):
    al.cilindro(bm, (0.0, 0.0, z), 0.09, 0.03, ACERO, segmentos=32)

# Dos anillos de unión intermedios (pintados) para lectura industrial.
for z in (0.8, 1.8):
    al.cilindro(bm, (0.0, 0.0, z), 0.07, 0.04, PINTADO, segmentos=32)

# Centrar el pivote en el módulo (los extremos quedan a ±1,3 m).
bmesh.ops.translate(bm, verts=bm.verts, vec=(0.0, 0.0, -1.3))

pieza = al.objeto("tuberia-vertical", bm, [acero, pintado])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.18, 0.18, 2.6),
    objetos={"tuberia-vertical"},
    materiales={"metal-plate", "painted-steel"},
    z_min=-1.3,
    z_max=1.3,
)
