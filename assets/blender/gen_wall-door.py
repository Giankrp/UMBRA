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
# Losa con hueco: columnas laterales + cabecera a todo el ancho. Todos los
# contactos son a tope (caras opuestas coincidentes), nunca del mismo lado.
al.caja(bm, (-largo, -grosor, 0.0), (-hueco, grosor, HUECO_ALTO), 0)               # columna izquierda
al.caja(bm, (hueco, -grosor, 0.0), (largo, grosor, HUECO_ALTO), 0)                 # columna derecha
al.caja(bm, (-largo, -grosor, HUECO_ALTO), (largo, grosor, ALTO), 0)               # cabecera de hormigón

# Marco de acero, frente y dorso: jambas + cabecera metálica sobre el hueco.
al.caja(bm, (-hueco - MARCO, grosor, 0.0), (-hueco, cara, HUECO_ALTO), 1)                            # jamba izq. frente
al.caja(bm, (hueco, grosor, 0.0), (hueco + MARCO, cara, HUECO_ALTO), 1)                              # jamba der. frente
al.caja(bm, (-hueco - MARCO, grosor, HUECO_ALTO), (hueco + MARCO, cara, HUECO_ALTO + MARCO), 1)      # cabecera frente
al.caja(bm, (-hueco - MARCO, -cara, 0.0), (-hueco, -grosor, HUECO_ALTO), 1)                          # jamba izq. dorso
al.caja(bm, (hueco, -cara, 0.0), (hueco + MARCO, -grosor, HUECO_ALTO), 1)                            # jamba der. dorso
al.caja(bm, (-hueco - MARCO, -cara, HUECO_ALTO), (hueco + MARCO, -grosor, HUECO_ALTO + MARCO), 1)    # cabecera dorso

al.objeto("wall-door", bm, [concreto, acero])

al.guardar_blend(blend)
al.exportar(glb)
al.verificar(
    glb,
    dims=(LARGO, GROSOR + 2 * SALIENTE, ALTO),
    objetos={"wall-door"},
    materiales={"concrete-rough", "steel-frame"},
    z_min=0.0,
)
