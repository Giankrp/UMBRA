"""Genera el módulo `tuberia-codo-vertical` (ADR-0003): codo de 90° que giro
del eje vertical (bajante) al horizontal (tramo de pared), Ø 0,12 m.
Pivote: esquina de ejes (x = z = 0): el tramo vertical baja 0,3 m desde el
pivote y el horizontal sale +X 0,3 m; las bridas de unión quedan en
z = −0,3 y x = +0,3. Así se conecta sin ramales muertos.
Uso headless:
    blender --background --python assets/blender/gen_tuberia-codo-vertical.py -- <salida.blend> <salida.glb>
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
acero = al.material_pbr("metal-plate", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "2f5d78", rugosidad=0.55, metalico=0.0)

ACERO, PINTADO = 0, 1

bm = bmesh.new()

# Tramo vertical (bajante) y arco de 90° hacia el horizontal.
al.cilindro(bm, (0.0, 0.0, -0.3), 0.06, 0.12, PINTADO, segmentos=32)
arco = []
centro_x, centro_z, radio = 0.18, -0.18, 0.18
for k in range(7):
    angulo = math.pi - (math.pi / 2) * (k / 6)
    arco.append((centro_x + radio * math.cos(angulo), 0.0, centro_z + radio * math.sin(angulo)))
al.tubo_curvo(bm, arco, 0.06, PINTADO, segmentos=32, por_tramo=4)

# Tramo horizontal corto hasta la brida.
al.cilindro(bm, (0.18, 0.0, 0.0), 0.06, 0.12, PINTADO, eje="x", segmentos=32)

# Bridas de unión con 4 pernos interiores cada una.
al.cilindro(bm, (0.0, 0.0, -0.3), 0.09, 0.03, ACERO, segmentos=32)
for x, y in ((-0.065, 0.0), (0.065, 0.0), (0.0, -0.065), (0.0, 0.065)):
    al.cilindro(bm, (x, y, -0.27), 0.011, 0.02, ACERO, segmentos=8)
al.cilindro(bm, (0.27, 0.0, 0.0), 0.09, 0.03, ACERO, eje="x", segmentos=32)
for y, z in ((-0.065, 0.0), (0.065, 0.0), (0.0, -0.065), (0.0, 0.065)):
    al.cilindro(bm, (0.27, y, z), 0.011, 0.02, ACERO, segmentos=8, eje="x")

# Anillos de unión pintados en cada rama.
al.cilindro(bm, (0.0, 0.0, -0.18), 0.07, 0.03, PINTADO, segmentos=32)
al.cilindro(bm, (0.18, 0.0, 0.0), 0.07, 0.03, PINTADO, eje="x", segmentos=32)

pieza = al.objeto("tuberia-codo-vertical", bm, [acero, pintado])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.39, 0.18, 0.39),
    objetos={"tuberia-codo-vertical"},
    materiales={"metal-plate", "painted-steel"},
    z_min=-0.3,
    z_max=0.09,
)
