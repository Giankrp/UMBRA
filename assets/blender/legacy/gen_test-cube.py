"""Genera el asset de verificación `test-cube` (ADR-0003): cubo de 1 × 1 × 1 m.

Pivote: centro de su base (apoya en el suelo). Es el primer asset del pipeline:
su función es verificar el flujo completo Blender → `.glb` → visor.
Uso headless:
    blender --background --python assets/blender/gen_test-cube.py -- <salida.blend> <salida.glb>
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
material = al.material_pbr("test-material", "8f96a3", rugosidad=0.85)

bm = bmesh.new()
al.caja(bm, (-0.5, -0.5, 0.0), (0.5, 0.5, 1.0))
al.objeto("test-cube", bm, [material])

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(1.0, 1.0, 1.0),
    objetos={"test-cube"},
    materiales={"test-material"},
    z_min=0.0,
)
