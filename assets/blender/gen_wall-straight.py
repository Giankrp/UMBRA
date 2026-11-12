"""Genera el módulo `wall-straight` (ADR-0003): pared de 4 × 4 × 0,2 m.

Pivote: centro de su cara inferior (apoya en el suelo). Material: concrete-rough.
Uso headless:
    blender --background --python assets/blender/gen_wall-straight.py -- <salida.blend> <salida.glb>
"""
import os
import sys

import bmesh

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

# Dimensiones del catálogo (ADR-0003): largo × grosor × alto.
LARGO, GROSOR, ALTO = 4.0, 0.2, 4.0

args = al.args_headless()
if len(args) != 2:
    al.fallo("se esperan dos argumentos: <salida.blend> <salida.glb>")
blend, glb = args

al.escena_nueva()
concreto = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)

bm = bmesh.new()
al.caja(bm, (-LARGO / 2, -GROSOR / 2, 0.0), (LARGO / 2, GROSOR / 2, ALTO))
pieza = al.objeto("wall-straight", bm, [concreto])
al.acabar(pieza)
al.hornear_ao(pieza)

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(LARGO, GROSOR, ALTO),
    objetos={"wall-straight"},
    materiales={"concrete-rough"},
    z_min=0.0,
)
