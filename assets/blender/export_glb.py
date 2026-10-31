"""Exporta a `.glb` el `.blend` abierto en Blender (vía canónica, ADR-0003).

Uso headless, pensado para `.blend` editados a mano en la GUI:
    blender --background <entrada>.blend --python assets/blender/export_glb.py -- <salida>.glb

Verificación genérica, independiente del asset: escala == 1. Los checks
específicos (bbox en metros, pivote, nombres) los declara cada `gen_*.py`.
"""
import os
import sys

import bpy

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

args = al.args_headless()
if len(args) != 1:
    al.fallo("se espera exactamente un argumento: ruta del .glb de salida")
if not bpy.data.filepath:
    al.fallo("no hay .blend abierto: pásalo a Blender como fichero principal")

al.exportar(args[0])
al.verificar(args[0])
