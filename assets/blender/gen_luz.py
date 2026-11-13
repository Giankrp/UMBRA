"""Genera el módulo `luz` (ADR-0003): luminaria industrial 1,2 × 0,18 × 0,39 m.
Carcasa con dos capuchones, reflectores laterales, difusor con emisión
permitida (indicador luminoso), 2 vástagos de suspensión con platones de
techo y 2 tornillos de carcasa. Pivote: cara superior del difusor en z = 0,
platones en z = 0,35 (módulo pensado para techo; el visor lo cuelga).
Uso headless:
    blender --background --python assets/blender/gen_luz.py -- <salida.blend> <salida.glb>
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
pintado = al.material_pbr("painted-steel", "c3c8cb", rugosidad=0.45, metalico=0.0)  # aluminio anodizado
difusor = al.material_pbr("pilot-white", "e8ecee", rugosidad=0.35,
                          emision_hex="e8ecee", emision_fuerza=1.0)

ACERO, PINTADO, DIFUSOR = 0, 1, 2

bm = bmesh.new()

# Carcasa y capuchones extremos a tope (sin solapar con alas ni difusor).
al.caja(bm, (-0.58, -0.07, 0.02), (0.58, 0.07, 0.12), PINTADO)
for x0, x1 in ((-0.60, -0.58), (0.58, 0.60)):
    al.caja(bm, (x0, -0.09, -0.02), (x1, 0.09, 0.12), ACERO)

# Reflectores laterales (alas que bajan del cuerpo, y ∈ [-0,09, -0,07] y [0,07, 0,09]).
for y0, y1 in ((-0.09, -0.07), (0.07, 0.09)):
    al.caja(bm, (-0.58, y0, -0.04), (0.58, y1, 0.08), ACERO)

# Difusor inferior en contacto directo con la carcasa (z ∈ [-0,04, 0,02]).
al.caja(bm, (-0.58, -0.06, -0.04), (0.58, 0.06, 0.02), DIFUSOR)

# 2 vástagos de suspensión con abrazaderas de base y platones de techo (z_max = 0,35 m).
for x in (-0.4, 0.4):
    al.caja(bm, (x - 0.025, -0.025, 0.12), (x + 0.025, 0.025, 0.14), PINTADO)
    al.cilindro(bm, (x, 0.0, 0.14), 0.009, 0.19, ACERO, segmentos=16)
    al.cilindro(bm, (x, 0.0, 0.33), 0.05, 0.02, ACERO, segmentos=24)

# Tornillos de la carcasa en los extremos.
for x in (-0.55, 0.55):
    al.cilindro(bm, (x, 0.0, 0.12), 0.01, 0.015, ACERO, segmentos=8)

pieza = al.objeto("luz", bm, [acero, pintado, difusor])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(1.2, 0.18, 0.39),
    objetos={"luz"},
    materiales={"metal-plate", "painted-steel", "pilot-white"},
    z_min=-0.04,
    z_max=0.35,
)
