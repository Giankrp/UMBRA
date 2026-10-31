# FRONTEND — Visor 3D e interfaz

## Propósito y alcance

Aplicación Nuxt/Vue/TypeScript: páginas, paneles, controles, visor 3D y sincronización visual con el motor. Nada en este documento altera qué sucede en el mundo: eso lo decide Go ([ARCHITECTURE.md](./ARCHITECTURE.md)).

## Concepto visual

Herramienta de exploración técnica de instalaciones abandonadas: fondo oscuro, paneles compactos, indicadores de estado, información técnica contextual, controles discretos. **El visor 3D es el elemento principal.** Legibilidad y claridad funcional por encima de los efectos decorativos.

## Pantalla principal

- **Visor central** — el escenario 3D ocupa la mayor parte de la pantalla.
- **Panel de configuración** — semilla, nº de habitaciones, tipo de instalación, deterioro, humedad inicial (contrato: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).
- **Panel de sistemas** — estado de generador, bomba, fugas, agua e iluminación.
- **Controles de simulación** — iniciar/pausar, avanzar un paso, reiniciar, regenerar.
- **Historial** — acontecimientos recientes con su tiempo simulado (catálogo: [SIMULATION.md](./SIMULATION.md); transporte: [API.md](./API.md)).

## Comportamiento de la interfaz (estricto)

- La UI **solo refleja el estado real del backend**: prohibido inventar estados visuales independientes que puedan contradecir la simulación.
- Los controles muestran estados de carga y errores de las llamadas; la aplicación se degrada con mensajes claros si el backend no responde.
- La simulación no depende del renderizado: pausar/ralentizar la escena no altera el mundo físico/lógico.

## Visor 3D

Encapsulado en un componente/módulo dedicado con responsabilidades: crear escena, cámara y renderizador; cargar modelos; crear luces; gestionar controles; actualizar la representación; **liberar recursos al desmontar**.

Ciclo de vida con Nuxt (SSR):

- Three.js se inicializa **solo en cliente** (provee APIs gráficas del navegador; Nuxt puede renderizar componentes en servidor).
- Un único renderizador: nada de crear renderizadores nuevos en cada actualización reactiva.
- Al desmontar el componente: dispose de geometrías, materiales y texturas de su propiedad.

Cámara: perspectiva con `OrbitControls` (MVP). La navegación en primera persona es funcionalidad futura ([ROADMAP.md](./ROADMAP.md)).

## Carga de modelos y sincronización entidad ↔ visual

Sobre los GLB ([convenciones: 3D-ASSETS.md](./3D-ASSETS.md)):

- Errores de carga manejados explícitamente; indicaciones de progreso solo cuando valgan la pena.
- Escalas y unidades coherentes; nombres de modelos estables; carga diferida donde tenga sentido.
- **Fallback obligatorio:** sin algunos modelos la app sigue ejecutándose con primitivas (cajas, cilindros) como sustitutos.

Mapeo lógico → visual:

```text
Entidad lógica: pump-001 · tipo: water_pump · estado: inactive
   → modelo pump.glb · indicador apagado · sin animación
```

El **identificador lógico es estable** aunque cambie el modelo que lo representa. Al recibir estado nuevo, se actualizan modelos, indicadores, nivel de agua y luces **sin re-simular nada localmente** ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)).

## Rendimiento visual

- Evitar geometría innecesariamente duplicada y compartir materiales.
- Instancing para elementos repetidos cuando beneficie.
- Sin llamadas HTTP por cada pequeño cambio de estado; sin recrear la escena completa en cada actualización.
- Liberar recursos que dejan de usarse (presupuesto de modelos/texturas razonable).

Medida global de arquitectura — simulación independiente del render: [ARCHITECTURE.md](./ARCHITECTURE.md).

## Puntos abiertos

- Mecanismo de actualizaciones frecuentes: polling vs WebSockets ([ARCHITECTURE.md](./ARCHITECTURE.md), decisión abierta 2).
- Inspección en detalle y primera persona (funciones opcionales: [ROADMAP.md](./ROADMAP.md)).
