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

# Bastidor: 4 aisladores de goma + 2 largueros (fijan X ∈ [-1, 1] e Y ∈ [-0,8, 0,8]) + 3 travesaños a tope.
for x in (-0.85, 0.85):
    for y in (-0.72, 0.72):
        al.caja(bm, (x - 0.06, y - 0.06, 0.0), (x + 0.06, y + 0.06, 0.12), PINTADO)
        al.caja(bm, (x - 0.03, y - 0.03, 0.24), (x + 0.03, y + 0.03, 0.27), ACERO)
for y0 in (-0.73, 0.73):
    al.caja(bm, (-1.0, y0 - 0.07, 0.12), (1.0, y0 + 0.07, 0.24), ACERO)
for x in (-0.55, 0.0, 0.55):
    al.caja(bm, (x - 0.06, -0.66, 0.14), (x + 0.06, 0.66, 0.24), ACERO)

# Bloque motor (z ∈ [0,24, 0,84]) con culata escalonada arriba (sin volúmenes solapados).
al.caja(bm, (-0.72, -0.42, 0.24), (0.22, 0.42, 0.84), PINTADO)
al.caja(bm, (-0.66, -0.26, 0.84), (0.16, 0.26, 0.92), PINTADO)            # culata
al.caja(bm, (-0.62, -0.18, 0.92), (0.12, 0.18, 0.96), ACERO)              # tapa de balancines
al.cilindro(bm, (-0.54, 0.0, 0.96), 0.032, 0.025, ACERO, segmentos=16)    # tapón de aceite
for x in (-0.42, -0.24, -0.06, 0.08):
    al.cilindro(bm, (x, 0.0, 0.96), 0.016, 0.02, ACERO, segmentos=8)
al.caja(bm, (-0.18, -0.04, 0.96), (-0.02, 0.04, 1.03), ACERO)             # argolla de izado

# Louvres laterales (+Y y -Y) y filtros dobles en el costado trasero (-Y).
for i in range(4):
    x = -0.66 + i * 0.11
    al.caja(bm, (x, 0.42, 0.40), (x + 0.07, 0.44, 0.76), ACERO)
    al.caja(bm, (x, -0.44, 0.40), (x + 0.07, -0.42, 0.76), ACERO)
for x_f in (-0.08, 0.08):
    al.cilindro(bm, (x_f, -0.48, 0.44), 0.048, 0.18, ACERO, segmentos=24) # filtros traseros
    al.caja(bm, (x_f - 0.03, -0.48, 0.62), (x_f + 0.03, -0.42, 0.65), ACERO)

# Alternador coaxial en eje X con envolvente de volante, 6 aletas y excitatriz trasera.
al.caja(bm, (0.36, -0.22, 0.24), (0.82, 0.22, 0.34), PINTADO)             # cuna del alternador
al.cilindro(bm, (0.22, 0.0, 0.54), 0.28, 0.12, PINTADO, eje="x", segmentos=32)  # campana volante
al.cilindro(bm, (0.34, 0.0, 0.54), 0.24, 0.48, ACERO, eje="x", segmentos=32)    # cuerpo alternador
for i in range(6):
    al.cilindro(bm, (0.38 + i * 0.07, 0.0, 0.54), 0.26, 0.018, ACERO, eje="x", segmentos=32)
al.cilindro(bm, (0.82, 0.0, 0.54), 0.19, 0.08, PINTADO, eje="x", segmentos=32)  # tapa trasera

# Mangueras radiador→bloque (dos, con catenaria real) y conducto del panel.
for y in (-0.18, 0.18):
    al.tubo_curvo(bm, [(-0.88, y, 0.78), (-0.80, y, 0.89), (-0.70, y, 0.82)], 0.02, ACERO)
al.cilindro(bm, (-0.06, 0.52, 0.24), 0.018, 0.11, ACERO, segmentos=16)

# Radiador escalonado a tope: carenado (-0,86..-0,72), bastidor (-0,96..-0,86) y 9 aletas (-0,99..-0,96).
al.caja(bm, (-0.86, -0.38, 0.28), (-0.72, 0.38, 0.78), PINTADO)           # carenado ventilador
al.caja(bm, (-0.96, -0.42, 0.26), (-0.86, 0.42, 0.82), ACERO)             # núcleo radiador
al.cilindro(bm, (-0.91, 0.0, 0.82), 0.032, 0.025, ACERO, segmentos=16)    # tapón radiador
for i in range(9):
    y_aleta = -0.36 + i * 0.085
    al.caja(bm, (-0.99, y_aleta, 0.30), (-0.96, y_aleta + 0.03, 0.78), ACERO)

# Panel de control a tope sobre el bloque (y ∈ [0,42, 0,62]), frente en relieve, pantalla, pilotos y seta en eje Y.
al.caja(bm, (-0.20, 0.42, 0.35), (0.24, 0.62, 0.80), ACERO)               # armario del panel
al.caja(bm, (-0.17, 0.62, 0.38), (0.21, 0.635, 0.77), PANEL)              # carátula
al.caja(bm, (-0.13, 0.635, 0.43), (0.12, 0.648, 0.55), PINTADO)           # pantalla digital
for x, mat in ((-0.13, ROJO), (-0.01, AMBAR), (0.11, VERDE)):
    al.caja(bm, (x - 0.008, 0.635, 0.592), (x + 0.058, 0.646, 0.668), ACERO)
    al.caja(bm, (x, 0.646, 0.60), (x + 0.05, 0.658, 0.66), mat)
al.cilindro(bm, (0.17, 0.635, 0.49), 0.028, 0.014, ACERO, eje="y", segmentos=16)
al.cilindro(bm, (0.17, 0.649, 0.49), 0.024, 0.022, ROJO, eje="y", segmentos=16)  # seta paro

# Escape: colector vertical, silenciador, codo curvo de salida y sombrerete (z máx = 1,2 m).
al.cilindro(bm, (-0.45, 0.25, 0.84), 0.065, 0.17, OXIDO)
al.cilindro(bm, (-0.45, 0.25, 1.01), 0.115, 0.13, PINTADO)                # silenciador
al.tubo_curvo(
    bm,
    [(-0.34, 0.25, 1.06), (-0.27, 0.25, 1.07), (-0.25, 0.25, 1.15)],
    0.055,
    OXIDO,
    segmentos=24,
    por_tramo=5,
)
al.esfera(bm, (-0.25, 0.25, 1.17), (0.1, 0.1, 0.03), OXIDO)               # sombrerete

# Depósito de combustible (-Y) con cinchas metálicas y caja de batería (+Y) con calco sin solapes.
al.caja(bm, (-0.62, -0.64, 0.24), (-0.18, -0.45, 0.46), PINTADO)
for x_c in (-0.52, -0.28):
    al.caja(bm, (x_c - 0.015, -0.65, 0.24), (x_c + 0.015, -0.44, 0.47), ACERO)
al.cilindro(bm, (-0.40, -0.55, 0.46), 0.038, 0.03, ACERO, segmentos=16)   # tapón diésel
al.caja(bm, (0.58, 0.46, 0.24), (0.94, 0.65, 0.45), PINTADO)              # caja batería
al.caja(bm, (0.57, 0.45, 0.45), (0.95, 0.66, 0.475), ACERO)               # tapa batería
al.placa_calco(bm, (0.64, 0.65, 0.28), (0.88, 0.662, 0.42), (1, 1), DECAL)

# Placa de características en relieve neto sobre el bloque y cables batería→panel.
al.caja(bm, (-0.55, 0.42, 0.28), (-0.33, 0.432, 0.36), PANEL)
al.tubo_curvo(bm, [(0.24, 0.54, 0.52), (0.42, 0.54, 0.55), (0.62, 0.54, 0.475)], 0.014, PINTADO)
al.tubo_curvo(bm, [(0.24, 0.58, 0.44), (0.42, 0.60, 0.41), (0.62, 0.58, 0.44)], 0.012, ACERO)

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
