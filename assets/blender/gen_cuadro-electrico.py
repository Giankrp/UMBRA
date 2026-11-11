"""Genera la entidad `cuadro-electrico` (ADR-0003): 0,8 × 0,3 × 1,4 m — industrial+
Gabinete con costados y campana de lluvia, puerta con junta y panel interior
emportado, bisagras de cilindro, tirador con cerradura, visor de contador,
tres pilotos con aro, 5 lamas de ventilación, 2 prensaestopas inferiores y
4 escuadras de fijación con pernos. Pivote: centro de la base.
Uso headless:
    blender --background --python assets/blender/gen_cuadro-electrico.py -- <salida.blend> <salida.glb>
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
pintado = al.material_pbr("painted-steel", "b7bcc0", rugosidad=0.45, metalico=0.0)  # gris RAL7035
panel = al.material_pbr("panel-light", "8f959b", rugosidad=0.45, metalico=0.1)
decal = al.material_decal("decal-label", "/tmp/opencode/calcos.png")
rojo = al.material_pbr("pilot-red", "a03028", rugosidad=0.5, emision_hex="a03028", emision_fuerza=1.2)
ambar = al.material_pbr("pilot-amber", "a06a28", rugosidad=0.5, emision_hex="a06a28", emision_fuerza=1.2)
verde = al.material_pbr("pilot-green", "2f8a4a", rugosidad=0.5, emision_hex="2f8a4a", emision_fuerza=1.2)

ACERO, PINTADO, PANEL, ROJO, AMBAR, VERDE, DECAL = 0, 1, 2, 3, 4, 5, 6

bm = bmesh.new()

# Gabinete y campana de lluvia con goterón (todo dentro de y ∈ [-0,15, 0,15]).
al.caja(bm, (-0.4, -0.15, 0.0), (0.4, 0.12, 1.4), ACERO)
al.caja(bm, (-0.398, -0.15, 1.36), (0.398, 0.145, 1.4), PINTADO)      # campana
al.caja(bm, (-0.398, 0.135, 1.34), (0.398, 0.15, 1.36), PINTADO)      # goterón

# Puerta con junta y panel interior emportado.
al.caja(bm, (-0.37, 0.12, 0.05), (0.37, 0.145, 1.35), PINTADO)
al.caja(bm, (0.355, 0.13, 0.05), (0.37, 0.15, 1.35), ACERO)            # junta
al.caja(bm, (-0.33, 0.145, 0.09), (0.33, 0.148, 1.31), ACERO)          # reborde panel
al.caja(bm, (-0.31, 0.148, 0.11), (0.31, 0.149, 1.29), PINTADO)        # panel emportado

# Bisagras de cilindro y tirador con cerradura.
for z in (0.3, 1.0):
    al.cilindro(bm, (-0.36, 0.132, z), 0.018, 0.1, ACERO)
al.caja(bm, (0.30, 0.142, 0.6), (0.34, 0.15, 0.72), ACERO)             # tirador
al.cilindro(bm, (0.32, 0.13, 0.66), 0.012, 0.02, ACERO, eje="y")       # cerradura

# Visor de contador: marco y cristal.
al.caja(bm, (-0.28, 0.146, 1.02), (-0.02, 0.149, 1.12), ACERO)
al.caja(bm, (-0.26, 0.149, 1.04), (-0.04, 0.15, 1.10), PANEL)

# Tres pilotos con aro y emisión permitida (indicadores, ADR-0003).
for x, mat in ((-0.3, ROJO), (-0.12, AMBAR), (0.06, VERDE)):
    al.caja(bm, (x - 0.008, 0.14, 1.142), (x + 0.058, 0.146, 1.208), ACERO)
    al.caja(bm, (x, 0.146, 1.15), (x + 0.05, 0.15, 1.20), mat)

# 5 lamas de ventilación inferiores (abiertas, separadas).
for i in range(5):
    z = 0.28 + i * 0.055
    al.caja(bm, (-0.25, 0.145, z), (0.25, 0.15, z + 0.018), ACERO)

# 2 prensaestopas inferiores.
for x in (-0.2, 0.2):
    al.cilindro(bm, (x, -0.02, 0.0), 0.035, 0.04, ACERO)

# 4 escuadras de fijación con pernos.
for z in (0.2, 1.2):
    for sx in (-1, 1):
        al.caja(bm, (sx * 0.35 - 0.025, -0.15, z), (sx * 0.35 + 0.025, -0.13, z + 0.08), ACERO)
        al.cilindro(bm, (sx * 0.35, -0.128, z + 0.04), 0.012, 0.02, ACERO, segmentos=8, eje="y")

# Nervios verticales de la puerta (rigidizan la chapa).
for x in (-0.368, 0.352):
    al.caja(bm, (x, 0.145, 0.12), (x + 0.016, 0.1475, 1.28), PINTADO)

# Calco de ALTA TENSIÓN en la puerta (bajo los pilotos).
al.placa_calco(bm, (-0.16, 0.1495, 0.86), (-0.02, 0.15, 1.0), (0, 0), DECAL)

pieza = al.objeto("cuadro-electrico", bm, [acero, pintado, panel, rojo, ambar, verde, decal])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.8, 0.3, 1.4),
    objetos={"cuadro-electrico"},
    materiales={"metal-plate", "painted-steel", "panel-light",
                "pilot-red", "pilot-amber", "pilot-green", "decal-label"},
    z_min=0.0,
    z_max=1.4,
)
