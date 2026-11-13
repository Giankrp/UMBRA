"""Genera la entidad `deposito` (ADR-0003): cilindro Ø 0,6 × 1,6 m — industrial+
Tres patas con cartelas, anillo de base, cuerpo con 3 cordones de soldadura,
cabezal abombado, registro con brida de 6 pernos, volante de válvula,
escalera con 6 peldaños y ménsulas, nivel con dos válvulas, purga inferior y
placa de identificación. Pivote: centro de la base (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_deposito.py -- <salida.blend> <salida.glb>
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
pintado = al.material_pbr("painted-steel", "63806d", rugosidad=0.5, metalico=0.0)  # verde depósito
panel = al.material_pbr("panel-light", "8a8f94", rugosidad=0.5, metalico=0.1)
decal = al.material_decal("decal-label", "calcos.png")

ACERO, PINTADO, PANEL, DECAL = 0, 1, 2, 3

bm = bmesh.new()

# 3 patas con cartelas triangulares simplificadas (cajas en chaflán visual).
for x, y in ((-0.22, -0.15), (0.22, -0.15), (0.0, 0.24)):
    al.caja(bm, (x - 0.05, y - 0.05, 0.0), (x + 0.05, y + 0.05, 0.15), PINTADO)
    al.caja(bm, (x - 0.03, y - 0.03, 0.15), (x + 0.03, y + 0.03, 0.22), ACERO)

al.cilindro(bm, (0.0, 0.0, 0.15), 0.3, 0.05, ACERO, segmentos=48)               # anillo de base
al.cilindro(bm, (0.0, 0.0, 0.2), 0.28, 1.15, PINTADO, segmentos=48)               # cuerpo pintado
for z in (0.45, 0.75, 1.05):                                      # cordones soldadura
    al.cilindro(bm, (0.0, 0.0, z), 0.285, 0.02, ACERO, segmentos=48)
al.esfera(bm, (0.0, 0.0, 1.35), (0.28, 0.28, 0.10), PINTADO, segmentos=32, anillos=12)      # cabezal abombado

# Registro con brida y 6 pernos.
al.cilindro(bm, (0.0, 0.0, 1.45), 0.09, 0.06, ACERO, segmentos=32)
al.cilindro(bm, (0.0, 0.0, 1.51), 0.11, 0.02, ACERO, segmentos=32)              # brida
for k in range(6):
    a = k * math.tau / 6
    al.cilindro(bm, (0.085 * math.cos(a), 0.085 * math.sin(a), 1.53),
                0.01, 0.015, ACERO, segmentos=8)
al.cilindro(bm, (0.0, 0.0, 1.53), 0.04, 0.03, ACERO)              # espiga válvula

# Volante: eje en Y, aro aproximado por cilindro fino y 3 radios.
al.cilindro(bm, (0.0, 0.0, 1.56), 0.012, 0.03, ACERO, eje="y")
al.cilindro(bm, (0.0, 0.03, 1.56), 0.04, 0.012, ACERO, eje="y")   # aro
for a in (0.0, math.tau / 3, 2 * math.tau / 3):
    dx, dz = 0.035 * math.cos(a), 0.035 * math.sin(a)
    al.caja(bm, (-0.006, 0.03, 1.56), (dx + 0.006, 0.042, 1.56 + dz), ACERO)

# Escalera: 2 guías, 6 peldaños y 3 ménsulas al casco.
for y in (-0.06, 0.06):
    al.caja(bm, (0.285, y - 0.008, 0.2), (0.30, y + 0.008, 1.35), PINTADO)
for z in (0.35, 0.53, 0.71, 0.89, 1.07, 1.25):
    al.caja(bm, (0.285, -0.06, z), (0.30, 0.06, z + 0.02), PINTADO)
for z in (0.4, 0.8, 1.2):
    al.caja(bm, (0.26, -0.05, z), (0.30, 0.05, z + 0.02), ACERO)

# 6 rigidizadores verticales del casco (dejando libre el frente Y− para placa y calco).
for k in range(8):
    a = k * math.tau / 8 + math.tau / 16
    if math.sin(a) < -0.65:
        continue
    cx, cy = 0.282 * math.cos(a), 0.282 * math.sin(a)
    al.caja(bm, (cx - 0.01, cy - 0.01, 0.22), (cx + 0.01, cy + 0.01, 1.32), ACERO)
al.caja(bm, (0.24, -0.17, 0.15), (0.28, -0.13, 0.18), ACERO)
al.cilindro(bm, (0.26, -0.13, 0.155), 0.01, 0.02, ACERO, segmentos=8, eje="y")

# Nivel: tubo vertical acotado a tope entre las dos válvulas y escala graduada.
al.cilindro(bm, (0.27, -0.08, 0.34), 0.015, 0.86, ACERO)
al.caja(bm, (0.25, -0.105, 0.35), (0.265, -0.092, 1.19), PANEL)
for z in (0.3, 1.2):
    al.cilindro(bm, (0.27, -0.08, z), 0.03, 0.04, ACERO)

# Purga inferior, placa de identificación y calco PELIGRO separados y con relieve limpio (sin z-fighting).
al.cilindro(bm, (0.0, -0.295, 0.28), 0.025, 0.03, ACERO, eje="y")
al.caja(bm, (-0.11, -0.292, 0.80), (0.11, -0.278, 0.94), PANEL)
al.caja(bm, (-0.075, -0.290, 0.99), (0.075, -0.278, 1.12), ACERO)
al.placa_calco(bm, (-0.065, -0.296, 1.00), (0.065, -0.290, 1.11), (0, 1), DECAL)

pieza = al.objeto("deposito", bm, [acero, pintado, panel, decal])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.6, 0.6, 1.6),
    objetos={"deposito"},
    materiales={"metal-plate", "painted-steel", "panel-light", "decal-label"},
    z_min=0.0,
    z_max=1.6,
)
