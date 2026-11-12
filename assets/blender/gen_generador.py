"""Genera la entidad `generador` (ADR-0003): 2,0 × 1,6 × 1,2 m — versión industrial+
Bastidor con aisladores, motor con tapa de válvulas y louvres, alternador con
aletas de refrigeración, radiador con 10 aletas y carenado de ventilador,
panel con bisel, pantalla, pilotos con aro y paro de emergencia, escape con
silenciador y sombrerete, depósito de combustible y caja de batería.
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
acero = al.material_pbr("metal-plate", "4e545c", rugosidad=0.55, metalico=0.85)
pintado = al.material_pbr("painted-steel", "55755c", rugosidad=0.55, metalico=0.0)
panel = al.material_pbr("panel-light", "7a838a", rugosidad=0.55, metalico=0.1)
rojo = al.material_pbr("pilot-red", "a03028", rugosidad=0.5, emision_hex="a03028", emision_fuerza=1.2)
ambar = al.material_pbr("pilot-amber", "a06a28", rugosidad=0.5, emision_hex="a06a28", emision_fuerza=1.2)
verde = al.material_pbr("pilot-green", "2f8a4a", rugosidad=0.5, emision_hex="2f8a4a", emision_fuerza=1.2)
oxido = al.material_pbr("steel-rough", "4e545c", rugosidad=0.6, metalico=0.8)  # escape oxidado
decal = al.material_decal("decal-label", "calcos.png")

ACERO, PINTADO, PANEL, ROJO, AMBAR, VERDE, OXIDO, DECAL = 0, 1, 2, 3, 4, 5, 6, 7

bm = bmesh.new()

# Bastidor: 4 aisladores de goma + 2 carriles + 3 travesaños.
for x in (-0.85, 0.85):
    for y in (-0.72, 0.72):
        al.caja(bm, (x - 0.06, y - 0.06, 0.0), (x + 0.06, y + 0.06, 0.12), PINTADO)
for y0 in (-0.73, 0.73):
    al.caja(bm, (-1.0, y0 - 0.07, 0.12), (1.0, y0 + 0.07, 0.24), ACERO)
for x in (-0.55, 0.0, 0.55):
    al.caja(bm, (x - 0.06, -0.7, 0.14), (x + 0.06, 0.7, 0.22), ACERO)

# Bloque motor con culata redonda, pernos de cresta y louvres laterales.
al.caja(bm, (-0.75, -0.45, 0.24), (0.35, 0.45, 0.85), PINTADO)
al.cilindro(bm, (-0.6, 0.0, 0.72), 0.16, 1.0, PINTADO, eje="x", segmentos=32)  # culata
for x in (-0.5, -0.2, 0.1, 0.32):
    al.cilindro(bm, (x, 0.0, 0.88), 0.018, 0.025, ACERO, segmentos=8)
for i in range(7):                                                       # louvres laterales
    x = -0.66 + i * 0.13
    al.caja(bm, (x, 0.452, 0.4), (x + 0.08, 0.47, 0.78), ACERO)

# Alternador con aletas de refrigeración (anillos finos en eje Y) y acople.
al.cilindro(bm, (0.55, -0.45, 0.50), 0.25, 0.5, ACERO, eje="y", segmentos=32)
for i in range(5):
    al.cilindro(bm, (0.55, -0.4 + i * 0.08, 0.50), 0.265, 0.02, ACERO, eje="y", segmentos=32)
al.cilindro(bm, (0.55, 0.05, 0.50), 0.27, 0.06, ACERO, eje="y", segmentos=32)
al.caja(bm, (0.35, -0.12, 0.35), (0.55, 0.12, 0.65), ACERO)              # acople
al.caja(bm, (0.38, -0.14, 0.32), (0.52, 0.14, 0.68), PINTADO)            # guarda del acople

# Mangueras radiador→bloque (dos, con catenaria real) y conducto del panel.
for y in (-0.18, 0.18):
    al.tubo_curvo(bm, [(-0.97, y, 0.77), (-0.86, y, 0.9), (-0.73, y, 0.85)], 0.018, ACERO)
al.cilindro(bm, (-0.06, 0.54, 0.24), 0.015, 0.11, ACERO, segmentos=16)

# Radiador: 10 aletas verticales y carenado del ventilador detrás.
for i in range(10):
    x = -0.95 + i * 0.035
    al.caja(bm, (x, -0.4, 0.3), (x + 0.012, 0.4, 0.75), ACERO)
al.caja(bm, (-0.995, -0.42, 0.28), (-0.96, 0.42, 0.78), PINTADO)

# Panel: bisel, pantalla, tres pilotos con aro, paro de emergencia.
al.caja(bm, (-0.2, 0.45, 0.35), (0.25, 0.65, 0.8), ACERO)                # bisel
al.caja(bm, (-0.17, 0.47, 0.38), (0.22, 0.652, 0.77), PANEL)             # frente del panel
al.caja(bm, (-0.12, 0.656, 0.44), (0.16, 0.66, 0.56), PINTADO)           # pantalla
for x, mat in ((-0.15, ROJO), (-0.02, AMBAR), (0.11, VERDE)):
    al.caja(bm, (x - 0.008, 0.652, 0.592), (x + 0.058, 0.658, 0.668), ACERO)  # aro
    al.caja(bm, (x, 0.659, 0.6), (x + 0.05, 0.666, 0.66), mat)
al.cilindro(bm, (0.19, 0.66, 0.62), 0.03, 0.03, ROJO)                     # paro seta
al.cilindro(bm, (0.19, 0.65, 0.62), 0.04, 0.012, ACERO)

# Escape: tramo vertical, silenciador, codo curvo de salida y sombrerete (z máx = 1,2).
al.cilindro(bm, (-0.45, 0.25, 0.85), 0.065, 0.16, OXIDO)
al.cilindro(bm, (-0.45, 0.25, 1.01), 0.115, 0.13, PINTADO)               # silenciador
al.tubo_curvo(
    bm,
    [(-0.34, 0.25, 1.06), (-0.27, 0.25, 1.07), (-0.25, 0.25, 1.15)],
    0.055,
    OXIDO,
    segmentos=24,
    por_tramo=5,
)
al.esfera(bm, (-0.25, 0.25, 1.17), (0.1, 0.1, 0.03), OXIDO)               # sombrerete

# Depósito de combustible y caja de batería junto al motor.
al.caja(bm, (-0.55, -0.68, 0.24), (0.15, -0.47, 0.45), PINTADO)
al.cilindro(bm, (-0.45, -0.58, 0.45), 0.04, 0.03, ACERO)                  # tapón
al.caja(bm, (0.6, 0.5, 0.24), (0.95, 0.7, 0.45), PINTADO)                 # batería
al.caja(bm, (0.62, 0.52, 0.45), (0.93, 0.68, 0.47), ACERO)                # tapa batería

# Calco de número de serie en el frontal de la batería (+Y).
al.placa_calco(bm, (0.64, 0.7, 0.28), (0.9, 0.706, 0.42), (1, 1), DECAL)

# Placa de características en el bloque.
al.caja(bm, (-0.55, 0.451, 0.5), (-0.35, 0.456, 0.58), PANEL)

# Argolla de izado sobre la cresta de culata y cables batería→panel.
al.caja(bm, (-0.1, -0.05, 0.87), (0.1, 0.05, 0.96), ACERO)
al.tubo_curvo(bm, [(0.25, 0.56, 0.52), (0.45, 0.54, 0.56), (0.66, 0.56, 0.46)], 0.014, PINTADO)
al.tubo_curvo(bm, [(0.25, 0.6, 0.44), (0.45, 0.62, 0.4), (0.66, 0.6, 0.45)], 0.011, PINTADO)
for x in (-0.85, 0.85):
    for y in (-0.72, 0.72):
        al.caja(bm, (x - 0.03, y - 0.03, 0.24), (x + 0.03, y + 0.03, 0.27), ACERO)

pieza = al.objeto("generador", bm, [acero, pintado, panel, rojo, ambar, verde, oxido, decal])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(2.0, 1.6, 1.2),
    objetos={"generador"},
    materiales={"metal-plate", "painted-steel", "panel-light",
                "pilot-red", "pilot-amber", "pilot-green", "steel-rough", "decal-label"},
    z_min=0.0,
    z_max=1.2,
)
