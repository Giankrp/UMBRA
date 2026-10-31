# API — Contrato HTTP de UMBRA

## Propósito y alcance

Contrato entre el motor Go y el frontend: endpoints, esquemas, validación, errores, concurrencia y semántica temporal. **Estado: BORRADOR — implementado hasta ahora solo `GET /api/health`; el resto no está implementado.** Los esquemas exactos se fijarán antes de cada integración y este documento se actualizará entonces. Reglas del motor: [SIMULATION.md](./SIMULATION.md); lado consumidor: [FRONTEND.md](./FRONTEND.md).

## General

- JSON sobre HTTP; servidor local durante desarrollo; sin autenticación en el MVP.
- **Un único mundo activo en memoria** (MVP). Persistencia y múltiples mundos: decisión abierta ([ARCHITECTURE.md](./ARCHITECTURE.md)).
- Las solicitudes que modifican estado se ejecutan **de forma segura y ordenada**: dos peticiones concurrentes nunca deben corromper el mundo (errores de escritura o incoherencias). Mecanismo de sincronización concreto por decidir al implementarlo.

## Endpoints (propuestos, no implementados)

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | Comprueba que el servidor funciona → `{"status": "ok"}` — **implementado** |
| POST | `/api/world/generate` | Genera el mundo a partir de configuración + semilla |
| GET | `/api/world` | Estado actual del mundo |
| POST | `/api/world/tick` | Avanza la simulación un nº controlado de segundos simulados |
| POST | `/api/world/reset` | Reinicia el mundo con una configuración y semilla determinadas |
| POST | `/api/entities/{id}/action` | Ejecuta una acción permitida sobre una entidad (p. ej., activar/desactivar bomba) |

Pueden simplificarse si el primer prototipo necesita menos. Toda adición/cambio se refleja **antes** en este documento ([AGENTS.md](../AGENTS.md) §8).

## Obligaciones del contrato

Esquemas de solicitud/respuesta y tipos de datos · campos obligatorios vs opcionales · límites numéricos (p. ej., dt positivo y acotado) · códigos HTTP · formato de errores · comportamiento ante identificadores inexistentes · reglas de concurrencia · semántica temporal (`tick` avanza segundos **simulados**, no de reloj).

**La API no acepta datos inválidos silenciosamente**; todo se valida y normaliza en el límite (configuración: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

Formato de errores (orientativo; la lista canónica de códigos se definirá con la primera implementación):

```json
{
  "error": {
    "code": "INVALID_TIME_STEP",
    "message": "The simulation time step must be positive."
  }
}
```

## Uso por el frontend

- `generate` / `reset` → reconstrucción del estado del mundo + del plano visual (sincronización: decisión abierta 1 de [ARCHITECTURE.md](./ARCHITECTURE.md)).
- `tick` / acciones → el frontend recibe estado + acontecimientos y actualiza lo visual sin recalcular reglas ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)).
- `GET /api/world` → única fuente para paneles de sistemas, agua, estados de entidades e historial.

Sin WebSockets en el MVP; si las actualizaciones frecuentes los justifican, se decide con documentación ([ARCHITECTURE.md](./ARCHITECTURE.md), decisión abierta 2).
