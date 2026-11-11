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

# Carcasa y capuchones extremos.
al.caja(bm, (-0.58, -0.07, 0.0), (0.58, 0.07, 0.12), PINTADO)
for sx in (-1, 1):
    al.caja(bm, (sx * 0.58, -0.09, -0.02), (sx * 0.6, 0.09, 0.12), ACERO)

# Reflectores laterales (alas que bajan del cuerpo).
for sy in (-1, 1):
    al.caja(bm, (-0.58, sy * 0.07 - 0.01, -0.04), (0.58, sy * 0.07 + 0.01, 0.06), ACERO)

# Difusor inferior con emisión permitida (luminaria, no luz embebida).
al.caja(bm, (-0.56, -0.055, -0.04), (0.56, 0.055, -0.02), DIFUSOR)

# 2 vástagos de suspensión con platones de techo.
for x in (-0.4, 0.4):
    al.cilindro(bm, (x, 0.0, 0.12), 0.008, 0.21, ACERO)
    al.cilindro(bm, (x, 0.0, 0.33), 0.05, 0.02, ACERO)                # platón

# Abrazaderas de cable en la base de cada vástago.
for x in (-0.4, 0.4):
    al.caja(bm, (x - 0.025, -0.02, 0.115), (x + 0.025, 0.02, 0.135), PINTADO)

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
