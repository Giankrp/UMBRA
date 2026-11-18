# ADR-0006 — La generación procedural vive en el motor (Go)

**Estado:** Aceptada (2026-10-31, ratificada por el usuario)

## Contexto

[ARCHITECTURE.md](../ARCHITECTURE.md) deja abierta la decisión 1: dónde vive la generación
procedural (provisionalmente en TypeScript). Los hechos que la cierran:

1. **El plano es dato de entrada de la simulación** ([SIMULATION.md](../SIMULATION.md):
   nivel de agua por habitación, fugas y bombas asignadas a habitación). La estructura de
   la instalación ES parte del mundo, y [ADR-0001](./0001-go-authoritative-simulation.md)
   declara a Go única autoridad del mundo.
2. **El determinismo es de simulación y generación a la vez** ([SIMULATION.md](../SIMULATION.md)):
   config + semilla + versión → resultado idéntico. Las tablas de deterioro (tintes,
   materiales por colocación — sembrados en la Fase 2) son decisiones del PRNG que la
   simulación seguirá consumiendo.
3. **La convención de ensamblaje ya está convertida a contrato** ([PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md),
   probada en la Fase 2): interior enrasado a la retícula, muros a 0,1 m en la normal
   exterior, postes en vértices — colocaciones derivables de rectángulos, sin offsets.

## Decisión

- El **motor Go** implementa los pasos 1–7 del pipeline
  ([PROCEDURAL-GENERATION.md](../PROCEDURAL-GENERATION.md)): grafo → posiciones →
  dimensiones → conexiones → ensamblaje → entidades → deterioro inicial. Paquete
  `engine/internal/generator`.
- **PRNG:** la API estándar moderna del lenguaje (`math/rand/v2`, o la revisión vigente en
  la toolchain del repo — se verificará al implementar): instancia creada desde la semilla
  de la configuración, pasada explícitamente por las funciones que deciden; sin estado
  global ni re-entenado aleatorio.
- El motor expone la generación por HTTP (el endpoint y los esquemas exactos se fijan en
  [API.md](../API.md) en el micro-paso siguiente). La respuesta es un **plano JSON**:
  habitaciones (id, tipo, bbox, deterioroInicial, danios) + colocaciones (módulo,
  posición, yaw, material, tinte) + entidades. El generador actual es v7.
- **TypeScript deja de tener lógica de generación**: el visor ensambla la escena Three.js
  a partir del plano recibido — colocación = estado, no lógica.

## Alternativas evaluadas

- **TS genera y Go instancia lo recibido:** sirvió para desbloquear la Fase 2 visual, pero
  perpetúa dos generadores, parte el estándar de determinismo entre lenguajes y hace del
  emparejamiento de IDs un contrato crítico para siempre.
- **Status quo a dos generadores:** divergencia garantizada entre lo visual y lo simulado.
- **Generación en TS con "adjuntar" al mundo por ID:** acopla el frontend al estado del
  motor por un contrato frágil; el frontend no debe fabricar parte del mundo.

## Consecuencias

- Una sola fuente de verdad del plano; determinismo en un solo lenguaje; el plano queda
  guardable/regenerable por versión del generador (base de la persistencia futura).
- El visor se simplifica: consume colocaciones y no sabe nada de grafos.
- Coste: reescribir en Go la lógica de grafo/posiciones (el diseño ya existe y está
  probado — el coste es la lógica, no el diseño); [API.md](../API.md) gana el endpoint
  y esquemas concretos (micro-paso siguiente); ARCHITECTURE.md cierra la decisión abierta 1
  cuando se ratifique este ADR.
