"""Genera el módulo `corner-outer` (ADR-0003): poste de esquina 0,2 × 0,2 × 4 m.

Pivote: centro de su base (apoya en el suelo). Cierra el vértice exterior de
una habitación de retícula: con la regla de ensamblaje (muros enrasados hacia
fuera del interior), cada vértice deja exactamente este hueco de 0,2 × 0,2 y
el poste lo tila sin solapes coplanares (regla: PROCEDURAL-GENERATION.md).
Uso headless:
    blender --background --python assets/blender/gen_corner.py -- <salida.blend> <salida.glb>
"""
import os
import sys

import bmesh

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

# Dimensiones del catálogo: grosor × grosor × alto (igual que el muro).
GROSOR, ALTO = 0.2, 4.0

args = al.args_headless()
if len(args) != 2:
    al.fallo("se esperan dos argumentos: <salida.blend> <salida.glb>")
blend, glb = args

al.escena_nueva()
concreto = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)

bm = bmesh.new()
al.caja(bm, (-GROSOR / 2, -GROSOR / 2, 0.0), (GROSOR / 2, GROSOR / 2, ALTO))
pieza = al.objeto("corner-outer", bm, [concreto])
al.acabar(pieza)
al.hornear_ao(pieza)

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(GROSOR, GROSOR, ALTO),
    objetos={"corner-outer"},
    materiales={"concrete-rough"},
    z_min=0.0,
)
