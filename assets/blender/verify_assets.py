"""Verifica los `.glb` del catálogo contra `asset-contracts.json` (ADR-0007).

Uso headless:
    blender --background --python assets/blender/verify_assets.py -- [nombre|all]

No exporta ni modifica nada: re-importa cada GLB y comprueba escala, bbox,
pivote, objetos, materiales y atributos obligatorios (TEXCOORD_0 y COLOR_0).
"""
import json
import os
import sys

try:
    aqui = os.path.dirname(os.path.abspath(__file__))
except NameError:
    aqui = os.getcwd()
sys.path.insert(0, aqui)

import asset_lib as al

raiz = os.path.dirname(os.path.dirname(aqui))
ruta_contratos = os.path.join(aqui, "asset-contracts.json")
with open(ruta_contratos, encoding="utf-8") as fichero:
    contratos = json.load(fichero)["assets"]

args = al.args_headless()
objetivo = args[0] if args else "all"
if objetivo != "all" and objetivo not in contratos:
    al.fallo(f"asset desconocido: {objetivo}")

verificados = 0
for nombre in sorted(contratos):
    if objetivo != "all" and nombre != objetivo:
        continue
    ruta_glb = os.path.join(raiz, "assets", "models", f"{nombre}.glb")
    if not os.path.isfile(ruta_glb):
        al.fallo(f"no existe {ruta_glb}")
    print(f"==> {nombre}")
    al.verificar(ruta_glb, **contratos[nombre])
    verificados += 1

print(f"OK: {verificados} asset(s) verificados contra {ruta_contratos}")
