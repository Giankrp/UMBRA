"""Genera el módulo `tuberia-codo` (ADR-0003): codo 90° en planta, Ø 0,12 m.
Dos ramas de 0,3 m: entrada por X− (punto de unión: centro de brida en
x = −0,3) y salida por Y− (brida en y = −0,3), cuerpo del codo en el origen.
Pivote: centro del codo (y = z = 0), conecta con `tuberia-recta` por bridas.
Uso headless:
    blender --background --python assets/blender/gen_tuberia-codo.py -- <salida.blend> <salida.glb>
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
pintado = al.material_pbr("painted-steel", "6f9aaa", rugosidad=0.55, metalico=0.0)  # azul abrazadera

ACERO, PINTADO = 0, 1

bm = bmesh.new()

# Ramas del codo y cuerpo central.
al.cilindro(bm, (-0.3, 0.0, 0.0), 0.06, 0.3, ACERO, eje="x", segmentos=32)
al.cilindro(bm, (-0.27, 0.0, 0.0), 0.064, 0.008, ACERO, eje="x", segmentos=32)
al.cilindro(bm, (0.0, -0.3, 0.0), 0.06, 0.3, ACERO, eje="y", segmentos=32)
al.cilindro(bm, (0.0, 0.0, -0.02), 0.075, 0.04, ACERO, segmentos=32)       # cuerpo codo

# Bridas de unión con 4 pernos cada una.
al.cilindro(bm, (-0.3, 0.0, 0.0), 0.09, 0.03, ACERO, eje="x", segmentos=32)
for y, z in ((-0.065, 0.0), (0.065, 0.0), (0.0, -0.065), (0.0, 0.065)):
    al.cilindro(bm, (-0.27, y, z), 0.012, 0.02, ACERO, segmentos=8, eje="x")
al.cilindro(bm, (0.0, -0.3, 0.0), 0.09, 0.03, ACERO, eje="y")
for x, z in ((-0.065, 0.0), (0.065, 0.0), (0.0, -0.065), (0.0, 0.065)):
    al.cilindro(bm, (x, -0.27, z), 0.012, 0.02, ACERO, segmentos=8, eje="y")

# Abrazadera de sujeción junto al codo.
al.cilindro(bm, (-0.15, 0.0, 0.0), 0.07, 0.04, PINTADO, eje="x", segmentos=32)
al.caja(bm, (-0.15, -0.02, -0.11), (-0.11, 0.02, -0.06), PINTADO)
al.caja(bm, (-0.15, -0.02, -0.12), (-0.11, 0.02, -0.1), ACERO)

pieza = al.objeto("tuberia-codo", bm, [acero, pintado])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    objetos={"tuberia-codo"},
    materiales={"metal-plate", "painted-steel"},
)
