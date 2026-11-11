"""Genera el módulo `tuberia-recta` (ADR-0003): tramo de 2,0 m en X, Ø 0,12 m.
Bridas empernadas en ambos extremos (puntos de unión: centros de brida en
x = −1,0 y x = +1,0, eje Y = 0, eje Z = 0) y dos abrazaderas con orejeta.
Pivote: centro del tramo (y = z = 0, módulo pensado para muro/techo).
Uso headless:
    blender --background --python assets/blender/gen_tuberia-recta.py -- <salida.blend> <salida.glb>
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

# Tramo principal y bridas de unión con 4 pernos cada una.
al.cilindro(bm, (-1.0, 0.0, 0.0), 0.06, 2.0, ACERO, eje="x", segmentos=32)
for x in (-0.965, 0.965):                                             # cordones de soldadura
    al.cilindro(bm, (x, 0.0, 0.0), 0.064, 0.008, ACERO, eje="x", segmentos=32)
for x in (-1.0, 0.97):
    al.cilindro(bm, (x, 0.0, 0.0), 0.09, 0.03, ACERO, eje="x", segmentos=32)
    for y, z in ((-0.065, 0.0), (0.065, 0.0), (0.0, -0.065), (0.0, 0.065)):
        al.cilindro(bm, (x + 0.03, y, z), 0.012, 0.02, ACERO, segmentos=8, eje="x")

# Abrazaderas con orejeta de anclaje a muro.
for x in (-0.5, 0.5):
    al.cilindro(bm, (x, 0.0, 0.0), 0.07, 0.04, PINTADO, eje="x", segmentos=32)
    al.caja(bm, (x, -0.02, -0.11), (x + 0.04, 0.02, -0.06), PINTADO)
    al.caja(bm, (x, -0.02, -0.12), (x + 0.04, 0.02, -0.1), ACERO)

pieza = al.objeto("tuberia-recta", bm, [acero, pintado])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    objetos={"tuberia-recta"},
    materiales={"metal-plate", "painted-steel"},
)
