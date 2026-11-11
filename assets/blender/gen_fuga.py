"""Genera la entidad `fuga` (ADR-0003): 0,5 × 0,5 × 1,1 m — tramo reventado.
Colecta en bandeja de goteo, montante vertical con brida de base, dos
abrazaderas, codo superior y boca rota con 3 púas de chapa desgarrada —
la rotura que riega su sala en la simulación (fuga estructural/decorativa).
Pivote: centro de la base de la bandeja (apoya en el suelo).
Uso headless:
    blender --background --python assets/blender/gen_fuga.py -- <salida.blend> <salida.glb>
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
pintado = al.material_pbr("painted-steel", "7c685a", rugosidad=0.55, metalico=0.0)  # marrón óxido
agua = al.material_pbr("panel-light", "7a8f94", rugosidad=0.55, metalico=0.1)

ACERO, PINTADO, AGUA = 0, 1, 2

bm = bmesh.new()

# Bandeja de goteo con 4 bordes y charco interior.
al.caja(bm, (-0.25, -0.25, 0.0), (0.25, 0.25, 0.02), PINTADO)         # fondo
for x in (-0.24, 0.22):
    al.caja(bm, (x, -0.25, 0.02), (x + 0.02, 0.25, 0.08), PINTADO)
for y in (-0.24, 0.22):
    al.caja(bm, (-0.22, y, 0.02), (0.22, y + 0.02, 0.08), PINTADO)
al.cilindro(bm, (0.0, 0.0, 0.02), 0.19, 0.012, AGUA, segmentos=32)   # charco
al.caja(bm, (0.061, -0.03, 0.3), (0.066, 0.03, 0.37), AGUA)              # placa

# Montante con brida de base y 4 pernos.
al.cilindro(bm, (0.0, 0.0, 0.02), 0.11, 0.03, ACERO, segmentos=32)     # brida
for x, y in ((-0.08, 0.0), (0.08, 0.0), (0.0, -0.08), (0.0, 0.08)):
    al.cilindro(bm, (x, y, 0.05), 0.012, 0.02, ACERO, segmentos=8)
al.cilindro(bm, (0.0, 0.0, 0.05), 0.06, 0.75, ACERO, segmentos=32)     # montante

# Dos abrazaderas con orejetas y pernos.
for z in (0.25, 0.6):
    al.cilindro(bm, (0.0, 0.0, z), 0.068, 0.03, PINTADO, segmentos=32)
    al.caja(bm, (0.06, -0.03, z + 0.005), (0.1, 0.03, z + 0.025), PINTADO)
    al.cilindro(bm, (0.085, 0.0, z + 0.025), 0.01, 0.02, ACERO, segmentos=8)

# Codo superior: tramo en Y y boca rota hacia delante (cae el agua al centro).
al.cilindro(bm, (0.0, 0.0, 0.8), 0.06, 0.15, ACERO, segmentos=32)
al.cilindro(bm, (0.0, -0.12, 0.95), 0.06, 0.12, ACERO, eje="y", segmentos=32)
al.cilindro(bm, (0.0, -0.12, 0.95), 0.075, 0.02, ACERO, segmentos=32)  # collarín roto

# 3 púas de chapa desgarrada alrededor de la boca (rotura visible).
al.caja(bm, (-0.07, -0.16, 0.97), (-0.03, -0.1, 1.1), ACERO)          # púa izquierda
al.caja(bm, (0.03, -0.16, 0.97), (0.07, -0.1, 1.06), ACERO)           # púa derecha
al.caja(bm, (-0.02, -0.05, 0.97), (0.02, 0.05, 1.08), ACERO)          # púa posterior

# Hilos de goteo hasta la bandeja (geometría mínima, no simulación).
for x in (-0.02, 0.02):
    al.caja(bm, (x - 0.004, -0.13, 0.06), (x + 0.004, -0.12, 0.95), AGUA)

pieza = al.objeto("fuga", bm, [acero, pintado, agua])
al.acabar(pieza)
al.hornear_ao(pieza)
al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(0.5, 0.5, 1.1),
    objetos={"fuga"},
    materiales={"steel-rough", "painted-steel", "panel-light"},
    z_min=0.0,
    z_max=1.1,
)
