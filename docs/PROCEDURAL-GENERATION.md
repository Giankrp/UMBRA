# PROCEDURAL-GENERATION — UMBRA

## Propósito y alcance

Cómo se transforma configuración + semilla en una instalación válida, conectada y visualmente coherente: contrato de configuración, pipeline, catálogo de módulos, reproducibilidad y validación. No cubre el estado simulado ni las reglas del motor ([SIMULATION.md](./SIMULATION.md)) ni la autoría/modelado de las piezas ([3D-ASSETS.md](./3D-ASSETS.md)).

**Ubicación de la generación: en el motor Go** ([ADR-0006](./decisions/0006-generacion-en-motor.md) — Aceptada 2026-10-31). TypeScript quedó reducido a ensamblar el plano recibido.

## Enfoque

**Grafo de habitaciones sobre cuadrícula:** cada habitación es un nodo y cada puerta/arista una conexión; se asignan posiciones evitando solapamientos y conexiones imposibles. El objetivo son escenarios **válidos y coherentes, no edificios completamente arbitrarios**.

Tipos de habitación MVP: sala de máquinas · almacén · sala eléctrica · sala de bombas · pasillo · habitación genérica.

## Contrato de configuración — PROVISIONAL v0 (no implementado)

```json
{
  "seed": 12345,
  "facilityType": "industrial",
  "roomCount": 6,
  "roomSize": "medium",
  "age": 40,
  "deterioration": 0.65,
  "humidity": 0.8,
  "initialFlooding": 0.1
}
```

Todos los parámetros se **validan y normalizan antes de generar**: nada fuera de rango y no se confía jamás en que el frontend envíe datos válidos (principio de validación en límites: [AGENTS.md](../AGENTS.md)).

## Pipeline (8 pasos)

1. **Grafo** de habitaciones (nodos = habitaciones, aristas = conexiones).
2. **Posiciones**, evitando solapamientos y conexiones imposibles.
3. **Dimensiones** compatibles con los módulos arquitectónicos disponibles.
4. **Conexiones** con puertas/aperturas donde dos habitaciones conectadas se encuentren.
5. **Ensamblaje** de módulos: suelos, paredes, techos, puertas, estructura.
6. **Objetos**: entidades y decoración según el tipo de habitación.
7. **Deterioro inicial**: condiciones de partida de humedad, daños y efectos.
8. **Resultado**: plano estructurado que el ensamblador convierte en escena Three.js.

## Catálogo de módulos (canónico)

| Categoría | Piezas |
|---|---|
| Arquitectura | suelo, pared recta, esquina interior, esquina exterior, pared con puerta, pared con ventana, techo, marco de puerta, tramo de pasillo |
| Infraestructura | tubería recta, codo, válvula, conducto, cableado visible, cuadro eléctrico, depósito |
| Maquinaria | generador, bomba de agua, armario eléctrico, ventilador industrial |
| Deterioro | manchas de humedad, materiales oxidados, hormigón agrietado, escombros, vegetación, charcos |

No hace falta tenerlas todas antes de programar: el primer escenario puede usar primitivas geométricas (conjunto mínimo exigible: [3D-ASSETS.md](./3D-ASSETS.md)).

**Colocables v6 del generador** (perfiles por tipo de sala en `engine/internal/generator/entidades.go`; dimensiones y pivotes: [ADR-0003](./decisions/0003-asset-conventions.md)): `generador` (sala de máquinas), `bomba` (sala de bombas), `cuadro-electrico` (sala eléctrica — listada arriba en Infraestructura), `deposito` (almacén/generic — arriba en Infraestructura) y **`fuga`** — la rotura de tubería que riega su sala, en dos sabores: **estructural** (toda sala de bombeo lleva la suya, doctrina Opción 2: el agua nace donde el edificio previó defensa) y **decorativa** (0–1 en sala de máquinas, almacén, pasillo y genéricas, **tope global 2** — caos verdadero: no se puede parar, no existe aún la regla de reparación). **Ley de reparto v3**: en mundos de ≥2 salas la última es siempre sala de bombas (`tipoDeSala` en grafo.go) y un pase de reparación degrada/promueve tipos si una bomba nace saturada por E4 — ningún mundo mediano es puro desastre, y siempre hay ≥1 inundación frenable. **Reserva de celda**: en la sala de bombeo las máquinas ceden la última celda libre a la fuga — la bomba se sortea primero y jamás es invadida. `versionGenerador` = **v6**: además de las entidades, el pase `colocarInstalaciones` coloca módulos de servicio — una **luz** centrada a 3,6 m en todas las salas y una **tubería contextual** SOLO en salas con bomba o generador (no almacenes, eléctricas, genéricas ni pasillos). La esquina se elige por cercanía a la máquina (cada sala distinta, no siempre la suroeste) y el conjunto no tiene ramales muertos: `tuberia-vertical` (bajante 2,6 m) → `tuberia-codo-vertical` (giro vertical→horizontal, bridas conectadas) → `tuberia-recta` de 2 m por la pared más larga, a 2,9 m de altura. Margen 0,17 m a la pared para que la abrazadera muerda la cara interior del muro.

### Convención de ensamblaje sobre la retícula

Los módulos arquitectónicos se **derivan** de la huella de cada habitación (retícula de 4 m) con estas reglas — el colocador nunca aplica offsets ni escalas por pieza ([ADR-0003](./decisions/0003-asset-conventions.md)):

- **Interior enrasado a la retícula:** la huella útil queda exactamente entre las líneas de retícula; el suelo (`floor`) cubre esa huella completa, con pivote en el centro de su cara superior (top en y=0).
- **Muros apoyados hacia fuera:** la cara interior de cada muro queda sobre la línea del borde y el muro ocupa 0,2 m hacia fuera. Posición del muro = punto medio del borde + 0,1 m en la normal exterior; yaw según la orientación del borde.
- **Poste en cada vértice con muro:** `corner-outer` (0,2 × 0,2 × 4 m) ocupa el cuadrado exterior del vértice: posición = vértice + (0,1, 0,1) en las direcciones exteriores. Tilta con los muros adyacentes a tope, sin caras coplanares (cero z-fighting).
- **Puertas:** `wall-door` mantiene su losa centrada en el plano del borde (cara interior enrasada igual que un muro recto) y el marco de acero sobresale 0,06 m a cada lado — el paso visible en los encuentros con postes y muros rectos es esperado.
- **Tabique interior compartido = UN muro centrado en la línea de retícula:** cuando dos salas son anexas, en la línea compartida va una sola losa de 0,2 m (cara visible por sala; cada interior cede 0,1 m en ese lado — única excepción al enrasado, documentada aquí). La conexión abre **una** `wall-door` en la celda sorteada: un marco, un paso de 0,2 m de profundidad, cero interpenetraciones. Las fronteras con vacío mantienen la losa propia apoyada hacia fuera (interior enrasado al 100 %).
- **Postes solo en vértices limpios:** el cuadrado exterior de 0,2 × 0,2 del `corner-outer` no debe caer dentro de otra sala NI intersectar losa ya colocada; en encuentros en T el propio cruce de losas hace de nudo y el poste se omite.
- **Grafo de anexión (v0 del generador):** h1 en el origen; cada sala siguiente se anexa por arista a una ya colocada — conexiones = n−1, alcanzabilidad garantizada por construcción; `validar()` (sin solapes, sin módulos duplicados, puertas == conexiones, **árbol exacto n−1**, entidades dentro de sala y nunca frente a hueco) es la red que lo certifica en cada plano. Salas con máquina obligada: suelo mínimo 2×2 celdas y tope de 3 puertas (garantiza celda libre frente a la exclusión E4 — una sala de bombas siempre tiene bomba).

Validado en la Fase 2 con la habitación 4 × 4 completa en el visor (planta ortográfica con corte + vista angular).

## Reproducibilidad

Config + semilla + versión del generador iguales → resultado lógico idéntico:

- PRNG con semilla explícita para toda decisión aleatoria; sin estado aleatorio global.
- Sin decisiones basadas en el orden de iteración de mapas.
- Algoritmo estable dentro de cada versión; entre versiones los resultados pueden cambiar legítimamente (contrato por versión).
- Registrar la versión del generador cuando exista persistencia de mundos (futuro).

## Validación del resultado (invariantes mínimos)

Sin habitaciones/IDs duplicados · sin posiciones incompatibles · conexiones hacia habitaciones existentes · puertas ↔ conexiones válidas · punto de inicio accesible · habitaciones principales alcanzables · IDs de entidad únicos · objetos dentro de sus límites permitidos · **ninguna entidad en la celda contigua a una conexión** (paso libre por construcción, E4).

Si el resultado es inválido: corregir, regenerar con límite de intentos o devolver un error comprensible. **Nunca bucle infinito** persiguiendo el edificio perfecto.

## Puntos abiertos

- ~~Sincronización entre el plano visual y el estado del mundo~~ — **resuelto** por [ADR-0006](./decisions/0006-generacion-en-motor.md): ambos nacen del mismo generador en el motor; el frontend solo ensambla.
- La evolución posterior del deterioro pertenece a la simulación ([SIMULATION.md](./SIMULATION.md)); aquí solo se fija su estado inicial.
