# ROADMAP — Fases de desarrollo (8–12 semanas)

## Propósito y alcance

Orden de ejecución, criterio de finalización por fase y funciones opcionales. Referencias: MVP y riesgos en [PROJECT.md](./PROJECT.md); arranque en repo vacío en [AGENTS.md](../AGENTS.md) §12. La planificación se ajusta al progreso real: **una demo sólida antes que funciones avanzadas**; nunca se implementa más de una fase por tarea.

## Fases

| # | Fase | Resultados clave | Criterio de finalización |
|---|---|---|---|
| 1 | **Fundamentos** | Repo, Go modules, app Nuxt, TypeScript + Three.js configurados | Frontend y backend arrancan por separado; `GET /api/health` responde y la página inicial lo comprueba; comandos de ejecución documentados — ✅ **cerrada 2026-10-27** |
| 2 | **Primer entorno 3D** | Escena básica, cámara + luces + OrbitControls, habitación con primitivas, primeros `.glb` modelados y verificados | Una habitación tridimensional se ve y se puede inspeccionar desde el navegador — ✅ **cerrada 2026-10-31** (kit arquitectónico + materiales CC0 por nombre + tinte por instancia; prueba de carga: 0,42 MB, sin tirones — [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)) |
| 3 | **Generación procedural** | Config del generador, PRNG con semilla, grafo + posiciones + conexiones + ensamblaje, maquinaria, validación, regeneración | Distintas semillas → instalaciones distintas; misma semilla → mismo resultado en la misma versión; invariantes validados — ✅ **cerrada 2026-11-06** (suite de generación: determinismo por semilla y variedad entre 60 semillas, invariantes auto-validados con rechazo 500, grafo de anexión con puertas, maquinaria colocada nunca frente a huecos; verificado también por HTTP — [ADR-0006](./decisions/0006-generacion-en-motor.md)) |
| 4 | **Simulación básica** | Modelo de mundo en Go, generador eléctrico, bomba, fugas, acumulación de agua, pasos temporales, acontecimientos, pruebas unitarias | La simulación corre sin abrir el visor y produce resultados comprobables — ✅ **cerrada 2026-11-06** (world/simulation/events/api: tick acotado con reglas v0, acciones idempotentes, acontecimientos por transición con historial FIFO; suite de simulación verificada con `-race`; verificado end-to-end por HTTP sin navegador — docs/SIMULATION.md "Reglas v0.2") |
| 5 | **Integración visual** | Estado por HTTP, frontend conectado a la API, estados visuales, agua, controles, historial, errores de conexión | Al detener una bomba, el agua evoluciona según las reglas del backend y el visor lo refleja — ✅ **cerrada 2026-11-12** (agua y pilotos reales desde `GET /api/world`, panel de sistemas con acciones encender/apagar y errores canónicos, historial FIFO, corriente y fugas localizadas v0.2, sondeo único compartido con degradación si el motor cae, capa de cámaras planta/sala/entidad y pausa/paso del reloj; verificado por HTTP y en navegador headless con WebDriver BiDi — [FRONTEND.md](./FRONTEND.md)) |
| 6 | **Pulido y publicación** — ✅ **cerrada 2026-12-11** | Materiales e iluminación mejorados, deterioro visual, averías por desgaste (v0.3), reinicio sin regenerar, controles completos del MVP, optimización de assets (GLB 8,18 → 5,98 MB; texturas 10,40 → 3,15 MB), documentación, `Dockerfile` + `just demo`, vídeo | Otra persona abre el proyecto, lo ejecuta siguiendo las instrucciones y entiende qué problema resuelve |

Dependencia: cada fase se apoya en la anterior. Fase 1–2 construyen la base técnica; 3 y 4 son lógica independiente; 5 las une; 6 es pulido.

## Funciones opcionales (semanas extra — nunca retrasan el MVP)

Guardar/cargar configuraciones · snapshots del mundo · reproducción de una simulación · comparación de estados · más tipos de instalaciones · exportación de escenas a Blender · navegación en primera persona · controles de configuración completos (tipo, humedad e inundación inicial) · sistema de deterioro más complejo · persistencia con SQLite. La **capa de cámaras** (presets `planta`, `sala` y `entidad`) ya está implementada en la Fase 5 y se especifica en [FRONTEND.md](./FRONTEND.md); la primera persona sigue siendo opcional. Cualquier ampliación de presets pasa por [ARCHITECTURE.md](./ARCHITECTURE.md) (decisiones abiertas) y ADR si aplica.

## Entregable de presentación (portfolio)

Puntos de verificación: instalación pequeña que se genera, se visualiza y cambia de manera coherente. Vídeo ideal: entorno generado → regenerar con otra semilla → inspección de habitaciones y maquinaria → iniciar simulación → avería → agua subiendo → historial de acontecimientos → arquitectura Go + Nuxt + Three.js → repo y pruebas.
