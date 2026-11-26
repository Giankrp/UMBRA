# FRONTEND — Visor 3D e interfaz

## Propósito y alcance

Aplicación Nuxt/Vue/TypeScript: páginas, paneles, controles, visor 3D y sincronización visual con el motor. Nada en este documento altera qué sucede en el mundo: eso lo decide Go ([ARCHITECTURE.md](./ARCHITECTURE.md)).

## Concepto visual

Herramienta de exploración técnica de instalaciones abandonadas: fondo oscuro, paneles compactos, indicadores de estado, información técnica contextual, controles discretos. **El visor 3D es el elemento principal.** Legibilidad y claridad funcional por encima de los efectos decorativos.

## Pantalla principal

- **Visor central** — el escenario 3D ocupa la mayor parte de la pantalla.
- **Panel de configuración** — semilla, nº de habitaciones, tipo de instalación, deterioro, humedad inicial (contrato: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)). *(v0 en la barra del visor: semilla 🎲, salas, deterioro y edad.)* Los controles de tipo de instalación, humedad e inundación inicial quedan para una fase posterior de controles de usuario; hasta entonces están disponibles por API.
- **Panel de sistemas** — **v0 implementado** (`WorldPanel.vue`, Fase 5 paso 2): nivel de agua, humedad y deterioro inicial por sala; máquinas accionables con su estado real, `desgaste` y botones encender/apagar (`POST /api/entities/{id}/action`; el vocabulario de acciones del backend manda); e **historial** de acontecimientos con su tiempo simulado, lo más reciente arriba. Una máquina `rota` conserva el botón, deshabilitado y con la etiqueta `rota`; `maquina-averiada` se muestra en rojo.
- **Controles de simulación** — **v0 implementado**: pausar/reanudar el reloj (congela el tick; las acciones siguen disponibles) y **avanzar un paso** de 10 s simulados (solo en pausa), más regenerar. Reiniciar el mundo sin regenerar queda para Fase 6.
- **Historial** — acontecimientos recientes con su tiempo simulado (catálogo: [SIMULATION.md](./SIMULATION.md); transporte: [API.md](./API.md)). **v0 implementado** dentro del panel de sistemas.

Un solo lazo de sondeo alimenta visor y panel (`composables/useMundoCompartido.ts`): cada 2 s reales hace `POST /api/world/tick` y aplica directamente la vista que devuelve; las acciones también aplican la vista de su respuesta y `GET /api/world` se usa solo al arrancar. No hay lecturas duplicadas. Errores del motor: se muestra el `message` canónico de `docs/API.md` (incluido el `campo` cuando aplica), nunca estados inventados.

## Comportamiento de la interfaz (estricto)

- La UI **solo refleja el estado real del backend**: prohibido inventar estados visuales independientes que puedan contradecir la simulación.
- Los controles muestran estados de carga y errores de las llamadas; la aplicación se degrada con mensajes claros si el backend no responde.
- Los logs del visor usan `consola` con tag `umbra`; en producción se limita a `warn`/`error` y nunca se registran cuerpos de petición ni datos sensibles.
- La simulación no depende del renderizado: pausar/ralentizar la escena no altera el mundo físico/lógico.

## Visor 3D

Encapsulado en un componente/módulo dedicado con responsabilidades: crear escena, cámara y renderizador; cargar modelos; crear luces; gestionar controles; actualizar la representación; **liberar recursos al desmontar**.

Ciclo de vida con Nuxt (SSR):

- Three.js se inicializa **solo en cliente** (provee APIs gráficas del navegador; Nuxt puede renderizar componentes en servidor).
- Un único renderizador: nada de crear renderizadores nuevos en cada actualización reactiva.
- Al desmontar el componente: dispose de geometrías, materiales y texturas de su propiedad.

Cámara: perspectiva con `OrbitControls` para la vista de órbita (amortiguación, zoom y pan), más los presets `planta`, `sala` y `entidad` descritos abajo. La navegación en primera persona es funcionalidad futura ([ROADMAP.md](./ROADMAP.md), opcional).

### Capa de cámaras (v0 implementada — Fase 5 cerrada)

La inspección y el vídeo de demo necesitarán varios puntos de vista; se concibe como **una capa de presets sobre la misma escena**, no como renderizadores separados:

| Preset | Encuadre | Uso |
|---|---|---|
| `orbita` (actual) | OrbitControls sobre el centro del plano | default de trabajo |
| `planta` | ortográfica cenital, sin perspectiva | lectura del grafo completo (como la planta de verificación de Blender) |
| `sala <id>` | target en el centro de la bbox de la sala, distancia según tamaño | inspección habitación a habitación (atracción fuerte para demo/vídeo) |
| `entidad <id>` | target en la posición de la máquina | foco en generador/bomba/estado |
| `primera persona` | pointer-lock + colisión con muros | opcional post-MVP — solo con necesidad demostrada |

Reglas de diseño (implementadas): el preset es **estado de UI, nunca del mundo**; los objetivos se derivan del plano (bboxes/entidades), sin coordenadas hardcodeadas; cambiar de preset **no recompone la escena** (misma `Scene`, misma geometría — solo `camera`/`controls`). En la barra del visor hay un selector **vista** con `órbita`, `planta`, una entrada por sala y una por entidad; `planta` usa una cámara ortográfica cenital con pan/zoom (sin rotación). Al **regenerar** se conserva la vista: en órbita no se mueve la cámara; `planta` y `sala <id>` se re-aplican sobre el plano nuevo; una `entidad <id>` desaparecida deja la cámara quieta.

**Atmósfera y techo (v0.3, capa visual)**: `FogExp2` sutil sobre el fondo, exposición ACES ajustada, una `PointLight` cálida por luminaria y una viñeta CSS. El techo es geometría **solo visual** (no viaja en el plano ni en la API): una losa `PlaneGeometry` de una cara por sala, con UVs métricas, orientada hacia abajo para verse desde dentro y quedar culled desde arriba (la órbita no se tapa); en `planta` se oculta el grupo completo. No altera el estado del mundo: es la misma capa de representación que el agua o los pilotos. Coste: una luz puntual y una losa por sala; medir draw calls/FPS en hardware objetivo.

## Carga de modelos y sincronización entidad ↔ visual

Sobre los GLB ([convenciones: 3D-ASSETS.md](./3D-ASSETS.md)):

- Errores de carga manejados explícitamente; indicaciones de progreso solo cuando valgan la pena.
- Escalas y unidades coherentes; nombres de modelos estables; carga diferida donde tenga sentido.
- **Fallback obligatorio:** sin algunos modelos la app sigue ejecutándose con primitivas (cajas, cilindros) como sustitutos.

Mapeo lógico → visual (**v0 implementado**, `SceneViewer.vue` — valores siempre del backend, nunca calculados aquí):

```text
sala.nivelAgua 0–1   → volumen de agua real (caja translúcida con la huella de la
                       bbox, base en el suelo, altura = nivel × 3,5 m; invisible
                       bajo 0,004). Sube/baja solo con lo que reporta GET /api/world.
maquina.estado       → piloto emissivo del GLB (materiales `pilot-*`):
   encendida 2,4 · rota 1,5 · apagada 0,2 de emissiveIntensity.
tiempoSimulado       → etiqueta `t+N s` en la barra del visor (reloj del motor).
```

El visor sondea el mundo cada 2 s reales con un `POST /api/world/tick` de 10 s simulados; la respuesta ya es la vista y se aplica sin recomponer la escena. Las acciones también aplican su respuesta; `GET /api/world` se usa solo al arrancar. Si el motor cae, el sondeo degrada en silencio (un `console.warn`, no spam) y la geometría sigue viva.

El **identificador lógico es estable** aunque cambie el modelo que lo representa. Al recibir estado nuevo, se actualizan modelos, indicadores, nivel de agua y luces **sin re-simular nada localmente** ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)).

Añadido en v0.1: `corriente` (la vista la manda el motor) atenúa los pilotos de las máquinas `encendida` sin red (0,8) — se ve la intención sin poder — y el panel muestra el chip de red y la lista de **fugas activas** con su sala.

**Deterioro visual (v0.3 de la capa visual)**: la chapa pintada de las máquinas mezcla en shader `painted-clean` ↔ `painted-steel` con `factor = clamp(0.6·deterioro + 0.4·(edad/100) + 0.3·humedad media, 0, 1)`. El deterioro y la edad salen del **config del plano**; la humedad media sale de `GET /api/world` y actualiza un **uniforme compartido** en vivo (no recrea materiales al cambiar el nivel). Regenerar recompone con el nuevo factor; los acentos oxidados (escape, fuga) no dependen de él. El plano también incluye `deterioroInicial`/`danios` por sala; el panel muestra `deterioroInicial` y la capa 3D todavía usa el factor global, dejando los `danios` para capas visuales posteriores.

## Rendimiento visual

- Evitar geometría innecesariamente duplicada y compartir materiales.
- Instancing para elementos repetidos cuando beneficie.
- Sin llamadas HTTP por cada pequeño cambio de estado; sin recrear la escena completa en cada actualización.
- Liberar recursos que dejan de usarse (presupuesto de modelos/texturas razonable).

Medida global de arquitectura — simulación independiente del render: [ARCHITECTURE.md](./ARCHITECTURE.md).

## Puntos abiertos

- Mecanismo de actualizaciones frecuentes: polling vs WebSockets ([ARCHITECTURE.md](./ARCHITECTURE.md), decisión abierta 2).
- Inspección en detalle y primera persona (funciones opcionales: [ROADMAP.md](./ROADMAP.md)).
