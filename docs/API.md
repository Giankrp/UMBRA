# API — Contrato HTTP de UMBRA

## Propósito y alcance

Contrato entre el motor Go y el frontend: endpoints, esquemas, validación, errores, concurrencia y semántica temporal. **Estado: BORRADOR — implementados `GET /api/health` y `POST /api/world/generate` (v0: límite, validación y plano provisional de una habitación fija; el generador real llega en los micro-pasos siguientes de la Fase 3); el resto no está implementado.** Los esquemas de los demás endpoints se fijarán antes de cada integración y este documento se actualizará entonces. Reglas del motor: [SIMULATION.md](./SIMULATION.md); lado consumidor: [FRONTEND.md](./FRONTEND.md).

## General

- JSON sobre HTTP; servidor local durante desarrollo; sin autenticación en el MVP.
- **Un único mundo activo en memoria** (MVP). Persistencia y múltiples mundos: decisión abierta ([ARCHITECTURE.md](./ARCHITECTURE.md)).
- Las solicitudes que modifican estado se ejecutan **de forma segura y ordenada**: dos peticiones concurrentes nunca deben corromper el mundo (errores de escritura o incoherencias). Mecanismo (decidido al implementar la Fase 4): el `api` es el único dueño del mundo activo; toda lectura/sustitución pasa por su mutex (serialización en el handler). El futuro `simulation` se ejecuta bajo el mismo cuello de botella intencional.

## Endpoints (propuestos, no implementados)

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | Comprueba que el servidor funciona → `{"status": "ok"}` — **implementado** |
| POST | `/api/world/generate` | Genera el mundo a partir de configuración + semilla y lo materializa como mundo activo — **implementado (v0 multi-sala; ver nota abajo)** |
| GET | `/api/world` | Estado actual del mundo — **implementado (v0: tiempo, salas con agua, máquinas con estado)** |
| POST | `/api/world/tick` | Avanza la simulación un nº controlado de segundos simulados — **implementado (v0)** |
| POST | `/api/entities/{id}/action` | Ejecuta una acción permitida sobre una entidad (p. ej., activar/desactivar bomba) — **implementado (v0: encender/apagar)** |
| POST | `/api/world/reset` | Aplazado: `POST /api/world/generate` YA reemplaza el mundo activo; el endpoint separata no aporta nada mientras no exista persistencia |

Pueden simplificarse si el primer prototipo necesita menos. Toda adición/cambio se refleja **antes** en este documento ([AGENTS.md](../AGENTS.md) §8).

## POST `/api/world/generate` — contrato del plano v0

Genera una instalación nueva y **reemplaza el mundo activo** (único en el MVP). Determinista: misma config + misma semilla + misma versión del generador → plano idéntico ([ADR-0006](./decisions/0006-generacion-en-motor.md)).

**Solicitud** — `Content-Type: application/json`. Todos los campos opcionales toman su defecto si se omiten:

| Campo | Tipo | Rango | Defecto | Significado |
|---|---|---|---|---|
| `semilla` | entero | ≥ 0 | obligatorio | Semilla del PRNG determinista |
| `tipoInstalacion` | string | `"industrial"` (MVP) | `"industrial"` | Tipo de instalación |
| `numHabitaciones` | entero | 1–16 | obligatorio | Nº de habitaciones a generar |
| `tamanioHabitaciones` | string | `"pequeno" \| "medio" \| "grande"` | `"medio"` | Rango de tamaños sobre la retícula de 4 m |
| `edad` | número | 0–100 | 0 | Años de la instalación |
| `deterioro` | número | 0–1 | 0 | Deterioro objetivo (machaca materiales/tinte vía PRNG) |
| `humedad` | número | 0–1 | 0 | Humedad inicial y base de la simulación; el agua la modula |
| `inundacionInicial` | número | 0–1 | 0 | Nivel de agua inicial normalizado |

Un campo fuera de rango o mal tipado → `400` con el formato de errores de abajo (`code: "CONFIG_INVALIDA"`).

**Respuesta 200** — el plano v0 (claves en español, la convención del visor):

```json
{
  "versionGenerador": "v6",
  "config": { "semilla": 12345, "numHabitaciones": 2, "deterioro": 0.65, "...": "normalizada" },
  "habitaciones": [
    { "id": "h1", "tipo": "almacen", "bbox": [0, 0, 4, 4] },
    { "id": "h2", "tipo": "sala-maquinas", "bbox": [4, 0, 4, 4] }
  ],
  "colocaciones": [
    { "modulo": "floor",         "habitacion": "h1", "posicion": [0.0, 0.0, 0.0],  "yaw": 0,        "material": "concrete-rough", "tinte": [1.02, 1.0, 0.98] },
    { "modulo": "wall-straight", "habitacion": "h1", "posicion": [-2.1, 0, 0],     "yaw": 1.570796, "material": "concrete-rough", "tinte": [0.9, 0.87, 0.84] },
    { "modulo": "corner-outer",  "habitacion": "h1", "posicion": [-2.1, 0, -2.1],  "yaw": 0,        "material": "concrete-rough", "tinte": [0.88, 0.88, 0.88] }
  ],
  "entidades": []
}
```

- `bbox` de habitación: `[x0, z0, w, d]` en metros, esquina en la retícula de 4 m ([PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).
- `posicion` de colocación: `[x, y, z]` metros — pivotes de módulo: [ADR-0003](./decisions/0003-asset-conventions.md).
- `yaw`: radianes (giro alrededor de Y).
- `material`: nombre del set CC0 (compartido por nombre, [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); puede omitirse si el módulo no lleva.
- `tinte`: `[r, g, b]` multiplicador RGB 0.5–1.5 (números del PRNG según deterioro/edad); opcional.
- `modulo` incluye desde v4 las **instalaciones de servicio**: `luz` (una por sala, techo) y `tuberia-recta`/`tuberia-codo-vertical`/`tuberia-vertical` (instalación contextual: solo en salas con bomba o generador, en la esquina más cercana a la máquina, bajante → codo → tramo; nunca pasillos). Son módulos estáticos, sin estado simulado.
- `entidades`: máquinas colocadas (pipeline paso 6): perfiles por tipo de sala sorteados por el PRNG — sala-de-maquinas 1–2 generadores (+0–1 depósito), almacén 1–3 depósitos, sala-electrica 1–2 cuadros, sala-de-bombas 1–2 bombas (+0–1 depósito), pasillo 0. `id` único, posición SIEMPRE dentro del rectángulo de su sala (auto-validado). Su ESTADO simulado (encendida/rota) es de la Fase 4 ([SIMULATION.md](./SIMULATION.md)).

```json
"entidades": [
  { "id": "e1", "tipo": "generador", "habitacion": "h1", "posicion": [2.0, 0, 2.0], "yaw": 0 }
]
```

**Errores** — `400` config inválida (con `campo` señalado), `405` método no permitido, `500` fallo del generador (no debería ocurrir; el motor responde el formato canónico):

```json
{ "error": { "code": "CONFIG_INVALIDA", "message": "deterioro debe estar entre 0 y 1", "campo": "deterioro" } }
```

**Concurrencia:** la generación reemplaza el mundo activo bajo el mutex del handler — dos `generate` concurrentes se serializan (decidida y probada con `-race`; ver "General").

**Nota (Fase 4 en curso):** el límite decodifica, rechaza campos desconocidos, valida/normaliza la config y responde el plano con la forma exacta de arriba, **y materializa el mundo activo** con él. `generator.GenerarPlano` honra **semilla, numHabitaciones (grafo de anexión; tabique compartido de un muro y UNA puerta por conexión), tamanioHabitaciones, deterioro (tintes) y colocación de entidades por perfil de sala**, y auto-valida invariantes (500 si alguno se violara). Pendientes: reglas de simulación y acontecimientos (micro-pasos 3–4), tipos funcionales y variantes de material.

## GET `/api/world` — estado del mundo activo v0

Devuelve el estado autoritativo que el visor refleja (nunca reglas, nunca geometría de escena — las colocaciones estáticas van en el plano de `generate`).

- **200** con la vista ordenada por ID (los maps internos no filtran su orden al contrato):

```json
{
  "versionGenerador": "v6",
  "config": { "...": "la normalizada del último generate" },
  "tiempoSimulado": 0,
  "corriente": false,
  "salas": [
    { "id": "h1", "tipo": "sala-de-maquinas", "bbox": [0, 0, 8, 8], "nivelAgua": 0.3, "humedad": 0.25 }
  ],
  "maquinas": [
    { "id": "e1", "tipo": "generador", "sala": "h1", "posicion": [2.0, 0, 2.0], "yaw": 0, "estado": "apagada" },
    { "id": "e2", "tipo": "fuga", "sala": "h2", "posicion": [6.0, 0, 2.0], "yaw": 1.5707963, "estado": "apagada" }
  ],
  "acontecimientos": [
    { "tiempo": 120, "codigo": "sala-anegada", "sala": "h2", "mensaje": "la sala alcanza el nivel máximo de agua" }
  ]
}
```

- `tiempoSimulado`: segundos simulados acumulados — avanza solo por `tick`, nunca reloj de pared ([SIMULATION.md](./SIMULATION.md)).
- `corriente`: `true` si AL MENOS un generador del complejo está `encendida` (red global v0.1; regla de `simulation`, la UI solo la refleja).
- `nivelAgua` y `humedad` normalizados 0–1 — el agua solo sube en salas con una `fuga` activa; la humedad converge hacia `config.humedad + 0.5·nivelAgua` (SIMULATION.md "Reglas v0.2"). `estado ∈ {apagada, encendida, rota}`: las transiciones las decide `simulation`; las acciones solo admiten `bomba`/`generador` (`409 ACCION_NO_PERMITIDA` para `fuga`/`deposito`/`cuadro-electrico`).
- **404** `SIN_MUNDO` si aún no se ha generado ninguno.

## POST `/api/world/tick` — avanzar la simulación

- Cuerpo: `{"segundos": N}` entero; N ≤ 0 o > 300 → `400 TIEMPO_INVALIDO` con `campo: "segundos"` **y el mundo no se muta** (rechazo antes de tocar estado). Sin mundo → `404 SIN_MUNDO`.
- **200**: la MISMA vista que `GET /api/world` ya actualizada (el cliente no vuelve a pedir: la respuesta del tick ES el estado nuevo). Reglas aplicadas: docs/SIMULATION.md "Reglas v0".

```json
{ "error": { "code": "TIEMPO_INVALIDO", "message": "segundos debe estar entre 1 y 300", "campo": "segundos" } }
```

## POST `/api/entities/{id}/action` — accionar una máquina

- Cuerpo: `{"accion": "encender" | "apagar"}`. Idempotente.
- Códigos: `200` con la vista actualizada · `404 ENTIDAD_NO_ENCONTRADA` (`campo:"id"`) · `400 ACCION_INVALIDA` (`campo:"accion"`) · `409 ACCION_NO_PERMITIDA` si la máquina está `rota` (todavía no la rompe nada; el código existe para cuando exista la regla) · `404 SIN_MUNDO`.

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

- `generate` / `reset` → el motor devuelve el **plano** y el frontend lo ensambla — la sincronización plano/mundo ya no existe como problema: ambos nacen del mismo generador ([ADR-0006](./decisions/0006-generacion-en-motor.md)).
- `tick` / acciones → el frontend recibe estado + acontecimientos y actualiza lo visual sin recalcular reglas ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)).
- `GET /api/world` → única fuente para paneles de sistemas, agua, estados de entidades e historial.

Sin WebSockets en el MVP; si las actualizaciones frecuentes los justifican, se decide con documentación ([ARCHITECTURE.md](./ARCHITECTURE.md), decisión abierta 2).
