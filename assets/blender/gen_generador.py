"""Genera la entidad `generador` (ADR-0003): 2,0 × 1,6 × 1,2 m — versión industrial.
Bastidor con 2 carriles y 4 patas, bloque motor, alternador horizontal en eje Y,
radiador con aletas, panel de control con pilotos y escape doblado.
Pivote: centro de la base (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_generador.py -- <salida.blend> <salida.glb>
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
rojo = al.material_pbr("pilot-red", "a03028", rugosidad=0.5, emision_hex="a03028", emision_fuerza=1.2)
ambar = al.material_pbr("pilot-amber", "a06a28", rugosidad=0.5, emision_hex="a06a28", emision_fuerza=1.2)
verde = al.material_pbr("pilot-green", "2f8a4a", rugosidad=0.5, emision_hex="2f8a4a", emision_fuerza=1.2)

# Índices de los slots de materiales (mismo orden que `al.objeto` al final).
ACERO, PINTADO, PANEL, ROJO, AMBAR, VERDE = 0, 1, 2, 3, 4, 5

bm = bmesh.new()

# Bastidor: 4 patas de goma + 2 carriles longitudinales.
for x in (-0.85, 0.85):
    for y in (-0.72, 0.72):
        al.caja(bm, (x - 0.06, y - 0.06, 0.0), (x + 0.06, y + 0.06, 0.12), PINTADO)
for y0 in (-0.73, 0.73):
    al.caja(bm, (-1.0, y0 - 0.07, 0.12), (1.0, y0 + 0.07, 0.24), ACERO)

# Bloque motor y alternador en eje Y con acople.
al.caja(bm, (-0.75, -0.45, 0.24), (0.35, 0.45, 0.85), PINTADO)
al.cilindro(bm, (0.55, -0.45, 0.50), 0.25, 0.5, ACERO, eje="y")       # alternador
al.cilindro(bm, (0.55, 0.05, 0.50), 0.27, 0.06, ACERO, eje="y")       # anillo delantero
al.caja(bm, (0.35, -0.12, 0.35), (0.55, 0.12, 0.65), ACERO)           # acople

# Radiador: 6 aletas finas al fondo.
for i in range(6):
    x = -0.95 + i * 0.035
    al.caja(bm, (x, -0.4, 0.3), (x + 0.012, 0.4, 0.75), ACERO)

# Panel de control lateral con 3 pilotos (rojo, ámbar, verde).
al.caja(bm, (-0.2, 0.45, 0.35), (0.25, 0.65, 0.8), PANEL)
for x, mat in ((-0.15, ROJO), (-0.02, AMBAR), (0.11, VERDE)):
    al.caja(bm, (x, 0.655, 0.6), (x + 0.05, 0.665, 0.66), mat)

# Escape doblado: vertical → codo en X → vertical final (z máx = 1,2).
al.cilindro(bm, (-0.45, 0.25, 0.85), 0.07, 0.2, ACERO)                 # tramo vertical
al.cilindro(bm, (-0.45, 0.25, 1.05), 0.07, 0.2, ACERO, eje="x")        # codo horizontal
al.cilindro(bm, (-0.25, 0.25, 1.05), 0.07, 0.15, ACERO)                # tramo final

# Argolla de izado y tornillos del bastidor.
al.caja(bm, (-0.1, -0.05, 0.85), (0.1, 0.05, 1.0), ACERO)
for x in (-0.85, 0.85):
    for y in (-0.72, 0.72):
        al.caja(bm, (x - 0.03, y - 0.03, 0.24), (x + 0.03, y + 0.03, 0.27), ACERO)

al.objeto("generador", bm, [acero, pintado, panel, rojo, ambar, verde])
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(2.0, 1.6, 1.2),
    objetos={"generador"},
    materiales={"steel-rough", "painted-steel", "panel-light",
                "pilot-red", "pilot-amber", "pilot-green"},
    z_min=0.0,
    z_max=1.2,
)
