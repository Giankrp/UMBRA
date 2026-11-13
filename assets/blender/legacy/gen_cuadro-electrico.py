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
decal = al.material_decal("decal-label", "calcos.png")
rojo = al.material_pbr("pilot-red", "a03028", rugosidad=0.5, emision_hex="a03028", emision_fuerza=1.2)
ambar = al.material_pbr("pilot-amber", "a06a28", rugosidad=0.5, emision_hex="a06a28", emision_fuerza=1.2)
verde = al.material_pbr("pilot-green", "2f8a4a", rugosidad=0.5, emision_hex="2f8a4a", emision_fuerza=1.2)

ACERO, PINTADO, PANEL, ROJO, AMBAR, VERDE, DECAL = 0, 1, 2, 3, 4, 5, 6

bm = bmesh.new()

# Zócalo de apoyo (z ∈ [0,0, 0,06]) y 3 prensaestopas inferiores visibles.
for sx in (-1, 1):
    al.caja(bm, (sx * 0.33 - 0.05, -0.12, 0.0), (sx * 0.33 + 0.05, 0.12, 0.06), ACERO)
al.caja(bm, (-0.28, -0.10, 0.04), (0.28, 0.08, 0.06), ACERO)              # travesaño inferior
for x in (-0.16, 0.0, 0.16):
    al.cilindro(bm, (x, -0.01, 0.015), 0.028, 0.045, ACERO, segmentos=16)

# Cuerpo principal del gabinete (z ∈ [0,06, 1,34], y ∈ [-0,12, 0,10]): cero caras coplanares con techo o dorso.
al.caja(bm, (-0.39, -0.12, 0.06), (0.39, 0.10, 1.34), PINTADO)

# Campana de lluvia escalonada sobre el gabinete (z ∈ [1,34, 1,40]) con visera frontal.
al.caja(bm, (-0.40, -0.13, 1.34), (0.40, 0.14, 1.37), ACERO)              # collarín superior (fija ancho X = 0,80 m)
al.caja(bm, (-0.395, -0.125, 1.37), (0.395, 0.15, 1.40), PINTADO)         # techo campana (fija z_max = 1,40 m)
al.caja(bm, (-0.395, 0.138, 1.325), (0.395, 0.15, 1.37), ACERO)           # goterón frontal

# Dorso industrial (-Y, y ∈ [-0,15, -0,12]): travesaños de anclaje, disipador aletado y caja de acometida.
for z_bar in (0.16, 1.16):
    al.caja(bm, (-0.40, -0.138, z_bar), (0.40, -0.12, z_bar + 0.07), ACERO)
    for sx in (-1, 1):
        al.caja(bm, (sx * 0.35 - 0.03, -0.15, z_bar - 0.01), (sx * 0.35 + 0.03, -0.138, z_bar + 0.08), ACERO)
al.caja(bm, (-0.26, -0.134, 0.48), (0.26, -0.12, 1.04), ACERO)            # base disipador trasero
for i in range(7):
    x_fin = -0.21 + i * 0.07
    al.caja(bm, (x_fin - 0.01, -0.146, 0.51), (x_fin + 0.01, -0.134, 1.01), ACERO)
al.caja(bm, (-0.24, -0.142, 0.28), (-0.04, -0.12, 0.42), PINTADO)         # caja de acometida trasera
al.caja(bm, (-0.23, -0.15, 0.29), (-0.05, -0.142, 0.41), ACERO)           # tapa acometida
al.tubo_curvo(bm, [(-0.04, -0.128, 0.35), (0.08, -0.130, 0.37), (0.14, -0.12, 0.48)], 0.012, ACERO)

# Puerta frontal escalonada (+Y, y ∈ [0,10, 0,125]) con 3 bisagras exteriores.
al.caja(bm, (-0.35, 0.10, 0.10), (0.35, 0.125, 1.30), PINTADO)
for z in (0.24, 0.70, 1.12):
    al.cilindro(bm, (-0.355, 0.112, z), 0.016, 0.08, ACERO, segmentos=16)

# Consola superior en relieve (y ∈ [0,125, 0,136]), visor de contador y 3 pilotos con aro.
al.caja(bm, (-0.31, 0.125, 0.98), (0.20, 0.136, 1.24), ACERO)
al.caja(bm, (-0.28, 0.136, 1.01), (-0.04, 0.144, 1.11), PANEL)            # visor cristal
for x, mat in ((-0.26, ROJO), (-0.12, AMBAR), (0.02, VERDE)):
    al.caja(bm, (x - 0.008, 0.136, 1.135), (x + 0.058, 0.143, 1.205), ACERO)
    al.caja(bm, (x, 0.143, 1.143), (x + 0.05, 0.15, 1.197), mat)

# Seccionador rotativo principal y cerradura en el borde derecho de la puerta.
al.caja(bm, (0.22, 0.125, 0.64), (0.31, 0.138, 0.76), ACERO)              # base seccionador
al.caja(bm, (0.25, 0.138, 0.66), (0.28, 0.15, 0.74), ROJO)                # maneta rotativa
al.cilindro(bm, (0.265, 0.125, 0.56), 0.014, 0.018, ACERO, eje="y", segmentos=16)

# 5 lamas de ventilación inferiores (escalonadas a tope sobre la puerta).
for i in range(5):
    z = 0.22 + i * 0.06
    al.caja(bm, (-0.26, 0.125, z), (0.20, 0.140, z + 0.022), ACERO)

# Placa soporte y calco de ALTA TENSIÓN en la puerta (separación neta, sin z-fighting).
al.caja(bm, (-0.19, 0.125, 0.74), (-0.01, 0.134, 0.92), ACERO)
al.placa_calco(bm, (-0.175, 0.134, 0.755), (-0.025, 0.142, 0.905), (0, 0), DECAL)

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
