"""Genera la entidad `deposito` (ADR-0003): cilindro Ø 0,6 × 1,6 m — versión industrial.
Tres patas, anillo de base, cuerpo, junta intermedia, cabezal ABOMBADO,
boca de acceso, válvula, escalera lateral e indicador de nivel.
Pivote: centro de la base (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_deposito.py -- <salida.blend> <salida.glb>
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
panel = al.material_pbr("panel-light", "707a80", rugosidad=0.55, metalico=0.1)

# Índices de los slots de materiales (mismo orden que `al.objeto` al final).
ACERO, PINTADO, PANEL = 0, 1, 2

bm = bmesh.new()
for x, y in ((-0.22, -0.15), (0.22, -0.15), (0.0, 0.24)):   # 3 patas
    al.caja(bm, (x - 0.05, y - 0.05, 0.0), (x + 0.05, y + 0.05, 0.15), PINTADO)
al.cilindro(bm, (0.0, 0.0, 0.15), 0.3, 0.05, ACERO)              # anillo de base
al.cilindro(bm, (0.0, 0.0, 0.2), 0.28, 1.15, ACERO)              # cuerpo
al.cilindro(bm, (0.0, 0.0, 0.75), 0.285, 0.03, ACERO)            # junta intermedia
al.esfera(bm, (0.0, 0.0, 1.35), (0.28, 0.28, 0.10), PINTADO)     # cabezal abombado
al.cilindro(bm, (0.0, 0.0, 1.45), 0.09, 0.06, ACERO)             # boca de acceso
al.cilindro(bm, (0.0, 0.0, 1.51), 0.05, 0.09, ACERO)             # válvula

# Escalera lateral: 2 guías y 5 peldaños (sin salir del Ø 0,6).
for y in (-0.06, 0.06):
    al.caja(bm, (0.285, y - 0.008, 0.2), (0.30, y + 0.008, 1.35), PINTADO)
for z in (0.35, 0.55, 0.75, 0.95, 1.15):
    al.caja(bm, (0.285, -0.06, z), (0.30, 0.06, z + 0.02), PINTADO)

# Indicador de nivel vertical en el frente.
al.caja(bm, (0.27, -0.1, 0.3), (0.29, -0.06, 1.2), PANEL)

al.objeto("deposito", bm, [acero, pintado, panel])
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.6, 0.6, 1.6),
    objetos={"deposito"},
    materiales={"steel-rough", "painted-steel", "panel-light"},
    z_min=0.0,
    z_max=1.6,
)
