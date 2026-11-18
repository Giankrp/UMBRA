# ADR-0001 — Go porta la simulación autoritativa

**Estado:** Aceptada (extraída de la especificación maestra v1.0, §4.2 y §17.5)

## Contexto

La aplicación separa la simulación del mundo (reglas y estado lógico) de su representación 3D. Si ambas partes aplicaran reglas propias, la lógica quedaría duplicada: divergencias garantizadas al evolucionar el sistema y resultados imposibles de reproducir o testear en dos lados.

## Decisión

**Go es la única fuente de verdad de la simulación:** estado del mundo, reglas, transiciones de estados de entidades y acontecimientos. El frontend no implementa una segunda versión de las reglas: lee el estado vía HTTP y lo convierte en representación visual. La escena renderizada es una vista del mundo, nunca su verdad. La simulación es independiente del framerate del navegador y de la hora del sistema.

## Alternativas evaluadas

- Simulación completa en TypeScript: compartiría lenguaje con la generación, pero rompería la separación de responsabilidades y el objetivo de aprendizaje del motor en Go.
- Lógica duplicada (Go + TS): divergencia garantizada ante cada cambio de reglas.

## Consecuencias

- Cambios de estado (ticks, acciones de usuario) fluyen siempre por la API ([API.md](../API.md)) — sin mutaciones locales de estado en el frontend.
- El determinismo y las restricciones de validez son contrato testable ([SIMULATION.md](../SIMULATION.md)).
- La ubicación de la generación procedural quedó **resuelta en Go** por [ADR-0006](./0006-generacion-en-motor.md) (2026-10-31); el frontend solo ensambla el plano. Cualquier cambio futuro no puede violar la fuente de verdad aquí establecida.
