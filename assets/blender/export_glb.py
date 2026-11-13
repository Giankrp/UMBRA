"""Exporta a `.glb` el `.blend` abierto y lo valida contra su contrato.

Uso headless (ADR-0007: el `.blend` es la fuente de verdad):
    blender --background <entrada>.blend --python assets/blender/export_glb.py -- <salida>.glb

El contrato vive en `asset-contracts.json` (bbox, pivote, objetos, materiales
y atributos obligatorios). Sin contrato no se exporta: un asset nuevo debe
declarar su contrato antes de entrar al catálogo.
"""
import json
import os
import sys

import bpy

try:
    aqui = os.path.dirname(os.path.abspath(__file__))
except NameError:
    aqui = os.getcwd()
sys.path.insert(0, aqui)

import asset_lib as al

args = al.args_headless()
if len(args) != 1:
    al.fallo("se espera exactamente un argumento: ruta del .glb de salida")
if not bpy.data.filepath:
    al.fallo("no hay .blend abierto: pásalo a Blender como fichero principal")

nombre = os.path.splitext(os.path.basename(bpy.data.filepath))[0]
ruta_contratos = os.path.join(aqui, "asset-contracts.json")
with open(ruta_contratos, encoding="utf-8") as fichero:
    contratos = json.load(fichero)["assets"]
if nombre not in contratos:
    al.fallo(f"no hay contrato para {nombre} en {ruta_contratos}")

al.exportar(args[0])
al.verificar(args[0], **contratos[nombre])
