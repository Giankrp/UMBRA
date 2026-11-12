"""Genera la entidad `bomba` (ADR-0003): 0,8 × 0,6 × 1,0 m — versión industrial+
Plinto de hormigón con anclajes, motor horizontal con aletas y caja de bornes,
guarda del acople, voluta con corona de 8 pernos, aspiración vertical con
brida empernada, descarga en cuello de ganso con dos bridas, manómetro en
espiga y placa de características. Pivote: centro de la base.
Uso headless:
    blender --background --python assets/blender/gen_bomba.py -- <salida.blend> <salida.glb>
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
hormigon = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)
acero = al.material_pbr("metal-plate", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "6f8ea3", rugosidad=0.5, metalico=0.0)  # azul máquina
panel = al.material_pbr("panel-light", "8a8f94", rugosidad=0.5, metalico=0.1)
decal = al.material_decal("decal-label", "calcos.png")

HORMIGON, ACERO, PINTADO, PANEL, DECAL = 0, 1, 2, 3, 4

bm = bmesh.new()

# Plinto de hormigón con 4 placas de anclaje y pernos.
al.caja(bm, (-0.4, -0.3, 0.0), (0.4, 0.3, 0.1), HORMIGON)
for x in (-0.32, 0.32):
    for y in (-0.22, 0.22):
        al.caja(bm, (x - 0.035, y - 0.035, 0.1), (x + 0.035, y + 0.035, 0.12), ACERO)
        al.cilindro(bm, (x, y, 0.12), 0.012, 0.02, ACERO, segmentos=8)

# Bancada metálica bajo motor y voluta (apoyo real al plinto, sin piezas flotando).
al.caja(bm, (-0.34, -0.14, 0.1), (-0.12, 0.14, 0.15), PINTADO)
al.caja(bm, (-0.02, -0.15, 0.1), (0.14, 0.15, 0.15), PINTADO)

# Motor horizontal esmaltado en azul con 6 aletas, tapa trasera y caja de bornes.
al.cilindro(bm, (-0.32, 0.0, 0.28), 0.15, 0.22, PINTADO, eje="x", segmentos=32)
for i in range(6):
    al.cilindro(bm, (-0.30 + i * 0.032, 0.0, 0.28), 0.165, 0.012, PINTADO, eje="x", segmentos=32)
al.cilindro(bm, (-0.35, 0.0, 0.28), 0.13, 0.03, ACERO, eje="x", segmentos=32)    # caperuza ventilador
al.caja(bm, (-0.28, -0.07, 0.43), (-0.14, 0.07, 0.50), PINTADO)                  # caja de bornes
al.cilindro(bm, (-0.21, 0.0, 0.50), 0.018, 0.025, ACERO)                         # prensaestopas superior
al.tubo_curvo(bm, [(-0.21, -0.07, 0.47), (-0.24, -0.18, 0.52), (-0.21, -0.28, 0.44)], 0.013, ACERO)

# Eje visto, acople y guarda protectora entre motor y voluta.
al.cilindro(bm, (-0.10, 0.0, 0.28), 0.035, 0.08, ACERO, eje="x", segmentos=16)
al.caja(bm, (-0.09, -0.065, 0.15), (-0.03, 0.065, 0.38), ACERO)

# Voluta centrífuga esmaltada con corona de 8 pernos sobre su tapa frontal (X+).
al.cilindro(bm, (-0.03, 0.0, 0.32), 0.20, 0.18, PINTADO, eje="x", segmentos=32)
al.cilindro(bm, (0.15, 0.0, 0.32), 0.17, 0.02, ACERO, eje="x", segmentos=32)     # plato frontal
for k in range(8):
    a = k * math.tau / 8
    y, z = 0.175 * math.cos(a), 0.32 + 0.175 * math.sin(a)
    al.cilindro(bm, (0.15, y, z), 0.014, 0.02, ACERO, segmentos=8, eje="x")

# Colector de aspiración axial (sale de X+ y gira hacia arriba con brida).
al.cilindro(bm, (0.17, 0.0, 0.32), 0.095, 0.025, ACERO, eje="x", segmentos=32)   # brida aspiración
arco_aspiracion = [
    (0.195 + 0.11 * math.sin(k * (math.pi / 2) / 5), 0.0, 0.43 - 0.11 * math.cos(k * (math.pi / 2) / 5))
    for k in range(6)
]
al.tubo_curvo(bm, arco_aspiracion, 0.06, PINTADO, segmentos=24, por_tramo=4)
al.cilindro(bm, (0.305, 0.0, 0.43), 0.095, 0.03, ACERO, segmentos=32)            # brida superior aspiración
for dx, dy in ((-0.07, 0.0), (0.07, 0.0), (0.0, -0.07), (0.0, 0.07)):
    al.cilindro(bm, (0.305 + dx, dy, 0.46), 0.012, 0.02, ACERO, segmentos=8)

# Descarga vertical desde el lomo de la voluta con cuello de ganso curvo (z_max = 1,0 m).
al.cilindro(bm, (0.06, 0.0, 0.50), 0.065, 0.04, PINTADO, segmentos=32)           # cuello voluta
al.cilindro(bm, (0.06, 0.0, 0.54), 0.10, 0.03, ACERO, segmentos=32)              # brida base descarga
for dx, dy in ((-0.075, 0.0), (0.075, 0.0), (0.0, -0.075), (0.0, 0.075)):
    al.cilindro(bm, (0.06 + dx, dy, 0.57), 0.012, 0.02, ACERO, segmentos=8)
al.cilindro(bm, (0.06, 0.0, 0.57), 0.065, 0.19, PINTADO, segmentos=32)           # tramo vertical
arco_descarga = [
    (0.06, -0.14 + 0.14 * math.cos(k * (math.pi / 2) / 6), 0.76 + 0.14 * math.sin(k * (math.pi / 2) / 6))
    for k in range(7)
]
al.tubo_curvo(bm, arco_descarga, 0.065, PINTADO, segmentos=32, por_tramo=4)
al.cilindro(bm, (0.06, -0.17, 0.90), 0.10, 0.03, ACERO, eje="y", segmentos=32)   # brida salida (z_max = 1,0)
for dx, dz in ((-0.075, 0.0), (0.075, 0.0), (0.0, -0.075), (0.0, 0.075)):
    al.cilindro(bm, (0.06 + dx, -0.14, 0.90 + dz), 0.012, 0.02, ACERO, segmentos=8, eje="y")

# Manómetro radial sobre la brida de descarga: espiga, caja cilíndrica y esfera.
al.cilindro(bm, (0.06, 0.065, 0.66), 0.012, 0.05, ACERO, eje="y", segmentos=12)
al.cilindro(bm, (0.06, 0.115, 0.66), 0.045, 0.025, ACERO, eje="y", segmentos=24)
al.cilindro(bm, (0.06, 0.14, 0.66), 0.038, 0.005, PANEL, eje="y", segmentos=24)

# Tapón de purga inferior de la voluta.
al.cilindro(bm, (0.06, -0.22, 0.22), 0.02, 0.03, ACERO, segmentos=12, eje="y")

# Calco de tensión en la tapa de la caja de bornes y placa en el motor.
al.placa_calco(bm, (-0.26, -0.05, 0.50), (-0.16, 0.05, 0.505), (1, 0), DECAL)
al.caja(bm, (-0.28, -0.168, 0.25), (-0.16, -0.162, 0.32), PANEL)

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
