"""Genera la entidad `fuga` (ADR-0003): 0,5 × 0,5 × 1,1 m — tramo reventado.
Colecta en bandeja de goteo, montante vertical con brida de base, dos
abrazaderas, codo superior y boca rota con 3 púas de chapa desgarrada —
la rotura que riega su sala en la simulación (fuga estructural/decorativa).
Pivote: centro de la base de la bandeja (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_fuga.py -- <salida.blend> <salida.glb>
"""
import math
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
pintado = al.material_pbr("painted-steel", "7c685a", rugosidad=0.55, metalico=0.0)  # marrón óxido
agua = al.material_pbr("panel-light", "7a8f94", rugosidad=0.55, metalico=0.1)

ACERO, PINTADO, AGUA = 0, 1, 2

bm = bmesh.new()

# Bandeja de goteo con 4 bordes enrasados, charco interior y válvula lateral de corte.
al.caja(bm, (-0.25, -0.25, 0.0), (0.25, 0.25, 0.02), PINTADO)         # fondo
for x0, x1 in ((-0.25, -0.22), (0.22, 0.25)):
    al.caja(bm, (x0, -0.25, 0.02), (x1, 0.25, 0.08), PINTADO)
for y0, y1 in ((-0.25, -0.22), (0.22, 0.25)):
    al.caja(bm, (-0.22, y0, 0.02), (0.22, y1, 0.08), PINTADO)
al.cilindro(bm, (0.0, 0.0, 0.02), 0.19, 0.012, AGUA, segmentos=32)    # charco
al.cilindro(bm, (0.06, 0.0, 0.42), 0.022, 0.05, ACERO, eje="x", segmentos=16)  # vástago válvula
al.cilindro(bm, (0.11, 0.0, 0.42), 0.055, 0.015, PINTADO, eje="x", segmentos=20)  # volante corte

# Montante con brida de base y 4 pernos (a tope, sin solapar volúmenes).
al.cilindro(bm, (0.0, 0.0, 0.032), 0.11, 0.03, ACERO, segmentos=32)     # brida
for x, y in ((-0.08, 0.0), (0.08, 0.0), (0.0, -0.08), (0.0, 0.08)):
    al.cilindro(bm, (x, y, 0.062), 0.012, 0.02, ACERO, segmentos=8)
al.cilindro(bm, (0.0, 0.0, 0.062), 0.06, 0.72, ACERO, segmentos=32)     # montante

# Dos abrazaderas con orejetas y pernos.
for z in (0.25, 0.58):
    al.cilindro(bm, (0.0, 0.0, z), 0.068, 0.03, PINTADO, segmentos=32)
    al.caja(bm, (0.065, -0.03, z + 0.005), (0.105, 0.03, z + 0.025), PINTADO)
    al.cilindro(bm, (0.088, 0.0, z + 0.025), 0.01, 0.02, ACERO, segmentos=8)

# Codo superior curvo en S hacia delante y boca reventada con brida desgarrada.
arco_fuga = [
    (0.0, 0.0, 0.78),
    (0.0, -0.02, 0.86),
    (0.0, -0.08, 0.92),
    (0.0, -0.12, 0.98),
]
al.tubo_curvo(bm, arco_fuga, 0.06, ACERO, segmentos=32, por_tramo=5)
al.cilindro(bm, (0.0, -0.12, 0.97), 0.076, 0.025, ACERO, segmentos=32)  # collarín roto

# 4 lengüetas de chapa desgarrada alrededor de la boca (z_max = 1,1 m).
al.caja(bm, (-0.065, -0.15, 0.995), (-0.035, -0.09, 1.1), ACERO)        # púa izquierda
al.caja(bm, (0.035, -0.15, 0.995), (0.065, -0.09, 1.07), ACERO)         # púa derecha
al.caja(bm, (-0.03, -0.075, 0.995), (0.03, -0.05, 1.085), ACERO)        # púa posterior
al.caja(bm, (-0.025, -0.185, 0.995), (0.025, -0.16, 1.05), ACERO)       # púa frontal

# Chorros/hilos de agua cayendo desde la boca rota hasta el charco de la bandeja.
for x, y, r in ((-0.02, -0.12, 0.007), (0.018, -0.13, 0.005), (0.0, -0.10, 0.006)):
    al.cilindro(bm, (x, y, 0.032), r, 0.95, AGUA, segmentos=8)

pieza = al.objeto("fuga", bm, [acero, pintado, agua])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.5, 0.5, 1.1),
    objetos={"fuga"},
    materiales={"steel-rough", "painted-steel", "panel-light"},
    z_min=0.0,
    z_max=1.1,
)
