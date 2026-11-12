"""Genera el módulo `floor` (ADR-0003): losa de 4 × 4 × 0,2 m.

Pivote: centro de su CARA SUPERIOR (y=0 = nivel de suelo); la losa cuelga
por debajo. Cubre la huella interior de una habitación de retícula (4 m);
los muros enrasan contra sus bordes (regla de ensamblaje: PROCEDURAL-GENERATION.md).
Uso headless:
    blender --background --python assets/blender/gen_floor.py -- <salida.blend> <salida.glb>
"""
import os
import sys

import bmesh

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

# Dimensiones del catálogo (ADR-0003): huella × huella × grosor.
HUELLA, GROSOR = 4.0, 0.2

args = al.args_headless()
if len(args) != 2:
    al.fallo("se esperan dos argumentos: <salida.blend> <salida.glb>")
blend, glb = args

al.escena_nueva()
concreto = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)

bm = bmesh.new()
# Cara superior en z=0 (pivote), losa colgando hasta z=-GROSOR.
al.caja(bm, (-HUELLA / 2, -HUELLA / 2, -GROSOR), (HUELLA / 2, HUELLA / 2, 0.0))
pieza = al.objeto("floor", bm, [concreto])
al.acabar(pieza)
al.hornear_ao(pieza)

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(HUELLA, HUELLA, GROSOR),
    objetos={"floor"},
    materiales={"concrete-rough"},
    z_min=-GROSOR,
    z_max=0.0,
)
