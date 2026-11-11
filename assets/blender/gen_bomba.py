"""Genera la entidad `bomba` (ADR-0003): 0,8 × 0,6 × 1,0 m — versión industrial+
Plinto de hormigón con anclajes, motor horizontal con aletas y caja de bornes,
guarda del acople, voluta con corona de 8 pernos, aspiración vertical con
brida empernada, descarga en cuello de ganso con dos bridas, manómetro en
espiga y placa de características. Pivote: centro de la base.
Uso headless:
    blender --background --python assets/blender/gen_bomba.py -- <salida.blend> <salida.glb>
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
hormigon = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)
acero = al.material_pbr("metal-plate", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "6f8ea3", rugosidad=0.5, metalico=0.0)  # azul máquina
panel = al.material_pbr("panel-light", "8a8f94", rugosidad=0.5, metalico=0.1)
decal = al.material_decal("decal-label", "/tmp/opencode/calcos.png")

HORMIGON, ACERO, PINTADO, PANEL, DECAL = 0, 1, 2, 3, 4

bm = bmesh.new()

# Plinto con 4 anclajes y canal de drenaje.
al.caja(bm, (-0.4, -0.3, 0.0), (0.4, 0.3, 0.1), HORMIGON)
for x in (-0.32, 0.32):
    for y in (-0.22, 0.22):
        al.caja(bm, (x - 0.03, y - 0.03, 0.1), (x + 0.03, y + 0.03, 0.13), ACERO)
al.caja(bm, (-0.36, -0.02, 0.1), (0.36, 0.02, 0.11), HORMIGON)          # canal

# Motor horizontal con 6 aletas y caja de bornes.
al.cilindro(bm, (-0.32, 0.0, 0.26), 0.16, 0.25, ACERO, eje="x", segmentos=32)
for i in range(6):
    al.cilindro(bm, (-0.3 + i * 0.04, 0.0, 0.26), 0.175, 0.012, ACERO, eje="x", segmentos=32)
al.cilindro(bm, (-0.33, 0.0, 0.26), 0.1, 0.03, PINTADO, eje="x", segmentos=32)  # tapa delantera
al.caja(bm, (-0.28, -0.07, 0.42), (-0.12, 0.07, 0.5), PINTADO)          # bornes
al.cilindro(bm, (-0.2, 0.0, 0.5), 0.02, 0.03, ACERO)                    # prensaestopas
al.tubo_curvo(bm, [(-0.2, -0.06, 0.48), (-0.24, -0.18, 0.54), (-0.2, -0.29, 0.46)], 0.013, PINTADO)  # cable al muro

# Guarda del acople (marco abierto, no macizo).
al.caja(bm, (-0.1, -0.06, 0.15), (-0.05, 0.06, 0.4), ACERO)
for z in (0.2, 0.35):
    al.caja(bm, (-0.1, -0.075, z), (-0.05, 0.075, z + 0.015), PINTADO)
al.cilindro(bm, (-0.05, 0.0, 0.32), 0.22, 0.2, ACERO, eje="x", segmentos=32)          # voluta

# Corona de 8 pernos de la voluta (sobre su cara X+).
import math
for k in range(8):
    a = k * math.tau / 8
    y, z = 0.19 * math.cos(a), 0.32 + 0.19 * math.sin(a)
    al.cilindro(bm, (0.15, y, z), 0.016, 0.025, ACERO, segmentos=8, eje="x")

# Aspiración vertical con brida y 4 pernos.
al.cilindro(bm, (-0.15, 0.0, 0.26), 0.06, 0.15, ACERO)
al.cilindro(bm, (-0.15, 0.0, 0.41), 0.1, 0.03, ACERO)
for x, y in ((-0.21, 0.0), (-0.09, 0.0), (-0.15, -0.06), (-0.15, 0.06)):
    al.cilindro(bm, (x, y, 0.44), 0.014, 0.02, ACERO, segmentos=8)

# Descarga en cuello de ganso: subida, codo frontal y remate a 1,0 m.
al.cilindro(bm, (0.1, 0.0, 0.32), 0.07, 0.55, ACERO, segmentos=32)
al.cilindro(bm, (0.1, -0.15, 0.87), 0.07, 0.15, ACERO, eje="y", segmentos=32)
al.cilindro(bm, (0.1, 0.0, 0.87), 0.07, 0.13, ACERO, segmentos=32)
al.cilindro(bm, (0.1, 0.0, 0.32), 0.1, 0.03, ACERO)
al.cilindro(bm, (0.1, 0.0, 0.87), 0.1, 0.03, ACERO)
for x, y in ((0.04, 0.0), (0.16, 0.0), (0.1, -0.06), (0.1, 0.06)):
    al.cilindro(bm, (x, y, 0.35), 0.014, 0.02, ACERO, segmentos=8)

# Manómetro en espiga junto a la descarga: vástago, cuerpo y dial.
al.cilindro(bm, (0.22, 0.05, 0.5), 0.012, 0.06, ACERO)
al.cilindro(bm, (0.22, 0.05, 0.56), 0.045, 0.025, ACERO)
al.caja(bm, (0.18, 0.055, 0.54), (0.26, 0.06, 0.585), PANEL)             # dial

# Tapón de purga de la voluta, placa de alineación y pernos del plinto.
al.cilindro(bm, (-0.05, -0.25, 0.2), 0.02, 0.03, ACERO, segmentos=16, eje="y")
al.caja(bm, (-0.1, -0.02, 0.4), (-0.05, 0.02, 0.415), PANEL)
for x in (-0.3, 0.24):
    al.caja(bm, (x, -0.27, 0.1), (x + 0.06, -0.22, 0.13), ACERO)

# Calco de tensión en la caja de bornes.
al.placa_calco(bm, (-0.26, -0.05, 0.5), (-0.14, 0.05, 0.506), (1, 0), DECAL)

# Placa de características en el motor.
al.caja(bm, (-0.3, -0.09, 0.3), (-0.16, -0.085, 0.38), PANEL)

pieza = al.objeto("bomba", bm, [hormigon, acero, pintado, panel, decal])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.8, 0.6, 1.0),
    objetos={"bomba"},
    materiales={"concrete-rough", "metal-plate", "painted-steel", "panel-light", "decal-label"},
    z_min=0.0,
    z_max=1.0,
)
