"""Genera el módulo `wall-door` (ADR-0003): pared 4 × 4 × 0,2 m con hueco de puerta 1,2 × 2,2 m.

Pivote: centro de su cara inferior (apoya en el suelo). El hueco llega hasta el
suelo (la hoja de puerta sería una pieza aparte). El marco de acero son placas
vistas por ambas caras que sobresalen 0,06 m de cada lado — la bbox del módulo
es 4 × 0,32 × 4 m (la losa base mide 0,2 m de grosor). Losas y marco se tocan
a tope, sin solapes coplanares (evita z-fighting).

Uso headless:
    blender --background --python assets/blender/gen_wall-door.py -- <salida.blend> <salida.glb>
"""
import os
import sys

import bmesh

try:
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
except NameError:
    sys.path.insert(0, os.getcwd())

import asset_lib as al

# Dimensiones del catálogo (ADR-0003): pared y hueco de puerta.
LARGO, GROSOR, ALTO = 4.0, 0.2, 4.0
HUECO_ANCHO, HUECO_ALTO = 1.2, 2.2
MARCO = 0.1      # ancho de las placas del marco de acero
SALIENTE = 0.06  # lo que el marco sobresale de cada cara de la pared

args = al.args_headless()
if len(args) != 2:
    al.fallo("se esperan dos argumentos: <salida.blend> <salida.glb>")
blend, glb = args

al.escena_nueva()
concreto = al.material_pbr("concrete-rough", "75716b", rugosidad=0.95)
acero = al.material_pbr("steel-frame", "4e545c", rugosidad=0.45, metalico=0.85)

hueco = HUECO_ANCHO / 2
grosor = GROSOR / 2
largo = LARGO / 2
cara = GROSOR / 2 + SALIENTE  # cara vista del marco

bm = bmesh.new()
# Losa monolítica con hueco en retícula manifold de 5 paños (sin juntas en T ni
# caras interiores ocultas): el bisel por ángulo (> 40°) ignora las uniones
# coplanares y el AO no sombrea costuras internas.
al.caja(bm, (-largo, -grosor, 0.0), (-hueco, grosor, HUECO_ALTO), 0)                # jamba hormigón izq.
al.caja(bm, (hueco, -grosor, 0.0), (largo, grosor, HUECO_ALTO), 0)                  # jamba hormigón der.
al.caja(bm, (-largo, -grosor, HUECO_ALTO), (-hueco, grosor, ALTO), 0)               # hombro sup. izq.
al.caja(bm, (-hueco, -grosor, HUECO_ALTO), (hueco, grosor, ALTO), 0)                # dintel central
al.caja(bm, (hueco, -grosor, HUECO_ALTO), (largo, grosor, ALTO), 0)                 # hombro sup. der.
bm.normal_update()
interiores = [
    f for f in bm.faces
    if (
        (abs(f.normal.z) > 0.9 and abs(f.calc_center_median().z - HUECO_ALTO) < 1e-4 and abs(f.calc_center_median().x) > hueco)
        or (abs(f.normal.x) > 0.9 and abs(abs(f.calc_center_median().x) - hueco) < 1e-4 and f.calc_center_median().z > HUECO_ALTO)
    )
]
bmesh.ops.delete(bm, geom=interiores, context="FACES")
bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-4)

# Marco de acero, frente y dorso: jambas escalonadas + dintel reforzado + pernos.
jamba_ext = cara - 0.01  # 0,15 m: deja 0,01 m para visera del dintel y cabezas de perno (bbox Y = 0,32 m)
al.caja(bm, (-hueco - MARCO, grosor, 0.0), (-hueco, jamba_ext, HUECO_ALTO), 1)                        # jamba izq. frente
al.caja(bm, (hueco, grosor, 0.0), (hueco + MARCO, jamba_ext, HUECO_ALTO), 1)                          # jamba der. frente
al.caja(bm, (-hueco - MARCO, grosor, HUECO_ALTO), (hueco + MARCO, jamba_ext, HUECO_ALTO + MARCO), 1)  # dintel frente
al.caja(bm, (-hueco - MARCO - 0.02, jamba_ext, HUECO_ALTO + MARCO - 0.025),
        (hueco + MARCO + 0.02, cara, HUECO_ALTO + MARCO), 1)                                          # visera frente

al.caja(bm, (-hueco - MARCO, -jamba_ext, 0.0), (-hueco, -grosor, HUECO_ALTO), 1)                      # jamba izq. dorso
al.caja(bm, (hueco, -jamba_ext, 0.0), (hueco + MARCO, -grosor, HUECO_ALTO), 1)                        # jamba der. dorso
al.caja(bm, (-hueco - MARCO, -jamba_ext, HUECO_ALTO), (hueco + MARCO, -grosor, HUECO_ALTO + MARCO), 1) # dintel dorso
al.caja(bm, (-hueco - MARCO - 0.02, -cara, HUECO_ALTO + MARCO - 0.025),
        (hueco + MARCO + 0.02, -jamba_ext, HUECO_ALTO + MARCO), 1)                                    # visera dorso

# Pernos de anclaje en ambas caras del marco y 3 bisagras industriales en la jamba izquierda.
for z_perno in (0.35, 1.1, 1.85):
    for sx in (-1, 1):
        x_p = sx * (hueco + MARCO / 2)
        al.cilindro(bm, (x_p, jamba_ext, z_perno), 0.014, 0.01, 1, segmentos=8, eje="y")
        al.cilindro(bm, (x_p, -cara, z_perno), 0.014, 0.01, 1, segmentos=8, eje="y")
for z_bisagra in (0.4, 1.1, 1.8):
    al.cilindro(bm, (-hueco + 0.018, 0.0, z_bisagra), 0.018, 0.14, 1, segmentos=16)

pieza = al.objeto("wall-door", bm, [concreto, acero])
al.acabar(pieza)
al.hornear_ao(pieza)

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(LARGO, GROSOR + 2 * SALIENTE, ALTO),
    objetos={"wall-door"},
    materiales={"concrete-rough", "steel-frame"},
    z_min=0.0,
)
