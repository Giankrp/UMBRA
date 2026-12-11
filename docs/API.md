# API — Contrato HTTP de UMBRA

## Propósito y alcance

Contrato entre el motor Go y el frontend: endpoints, esquemas, validación, errores, concurrencia y semántica temporal. **Estado: contrato vigente.** Están implementados `GET /api/health`, `POST /api/world/generate`, `GET /api/world`, `POST /api/world/tick`, `POST /api/world/reset` y `POST /api/entities/{id}/action`. Reglas del motor: [SIMULATION.md](./SIMULATION.md); lado consumidor: [FRONTEND.md](./FRONTEND.md).

## General

- JSON sobre HTTP; servidor local durante desarrollo; sin autenticación en el MVP.
- **Un único mundo activo en memoria** (MVP). Persistencia y múltiples mundos: decisión abierta ([ARCHITECTURE.md](./ARCHITECTURE.md)).
- Las solicitudes que modifican estado se ejecutan **de forma segura y ordenada**: dos peticiones concurrentes nunca deben corromper el mundo (errores de escritura o incoherencias). El `api` es el único dueño del mundo activo: las lecturas, los ticks, las acciones y la sustitución final del puntero pasan por su mutex. La construcción del plano (`Normalizar` + `GenerarPlano` + `world.Nuevo`) se hace fuera del mutex para no bloquear el mundo actual; dos `generate` concurrentes pueden calcularse en paralelo, pero el reemplazo final es atómico y el mundo resultante es exactamente uno de los dos.

## Endpoints

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | Comprueba que el servidor funciona → `{"status": "ok"}` — **implementado** |
| POST | `/api/world/generate` | Genera el mundo a partir de configuración + semilla y lo materializa como mundo activo — **implementado (v0 multi-sala; ver nota abajo)** |
| GET | `/api/world` | Estado actual del mundo — **implementado (v0: tiempo, salas con agua, máquinas con estado)** |
| POST | `/api/world/tick` | Avanza la simulación un nº controlado de segundos simulados — **implementado (v0)** |
| POST | `/api/entities/{id}/action` | Ejecuta una acción permitida sobre una entidad (p. ej., activar/desactivar bomba) — **implementado (v0: encender/apagar)** |
| POST | `/api/world/reset` | Reinicia la simulación al estado inicial (`t+0 s`) sobre el mismo plano, sin regenerar — **implementado (v0)** |

Toda adición o cambio de contrato se refleja **antes** en este documento ([AGENTS.md](../AGENTS.md) §8).

## POST `/api/world/generate` — contrato del plano v0

Genera una instalación nueva y **reemplaza el mundo activo** (único en el MVP). Determinista: misma config + misma semilla + misma versión del generador → plano idéntico ([ADR-0006](./decisions/0006-generacion-en-motor.md)).

**Solicitud** — `Content-Type: application/json`. Todos los campos opcionales toman su defecto si se omiten:

| Campo | Tipo | Rango | Defecto | Significado |
|---|---|---|---|---|
| `semilla` | entero | ≥ 0 | obligatorio (la ausencia se rechaza) | Semilla del PRNG determinista |
| `tipoInstalacion` | string | `"industrial"` (MVP) | `"industrial"` | Tipo de instalación |
| `numHabitaciones` | entero | 1–16 | obligatorio | Nº de habitaciones a generar |
| `tamanioHabitaciones` | string | `"pequeno" \| "medio" \| "grande"` | `"medio"` | Rango de tamaños sobre la retícula de 4 m |
| `edad` | entero | 0–100 | 0 | Años de la instalación |
| `deterioro` | número | 0–1 | 0 | Deterioro objetivo (machaca materiales/tinte vía PRNG) |
| `humedad` | número | 0–1 | 0 | Humedad inicial y base de la simulación; el agua la modula |
| `inundacionInicial` | número | 0–1 | 0 | Nivel de agua inicial de las salas con `fuga`; las salas sin fuga nacen secas |

Un campo fuera de rango, mal tipado o desconocido → `400` con el formato de errores de abajo (`code: "CONFIG_INVALIDA"`; `campo` identifica el campo cuando aplica).

**Respuesta 200** — el plano v0 (claves en español, la convención del visor):

```json
{
  "versionGenerador": "v7",
  "config": { "semilla": 12345, "numHabitaciones": 2, "deterioro": 0.65, "...": "normalizada" },
  "habitaciones": [
    { "id": "h1", "tipo": "almacen", "bbox": [0, 0, 4, 4], "deterioroInicial": 0.62, "danios": ["humedad", "grietas"] },
    { "id": "h2", "tipo": "sala-de-maquinas", "bbox": [4, 0, 4, 4], "deterioroInicial": 0.81, "danios": ["oxido"] }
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
- `deterioroInicial` (0–1) y `danios` (`humedad`, `grietas`, `oxido`, `escombros`) son datos de partida generados por el PRNG para cada sala; no son estado dinámico de la simulación.
- `posicion` de colocación: `[x, y, z]` metros — pivotes de módulo: [ADR-0003](./decisions/0003-asset-conventions.md).
- `yaw`: radianes (giro alrededor de Y).
- `material`: nombre del set CC0 (compartido por nombre, [ADR-0005](./decisions/0005-materiales-cc0-por-nombre.md)); puede omitirse si el módulo no lleva.
- `tinte`: `[r, g, b]` multiplicador RGB 0.5–1.5 (números del PRNG según deterioro/edad); opcional.
- `modulo` incluye desde v4 las **instalaciones de servicio**: `luz` (una por sala, techo) y `tuberia-recta`/`tuberia-codo-vertical`/`tuberia-vertical` (instalación contextual: solo en salas con bomba o generador, en la esquina más cercana a la máquina, bajante → codo → tramo; nunca pasillos). Son módulos estáticos, sin estado simulado.
- `entidades`: máquinas colocadas (pipeline paso 6): perfiles por tipo de sala sorteados por el PRNG — sala-de-maquinas 1–2 generadores (+0–1 depósito), almacén 1–3 depósitos, sala-electrica 1–2 cuadros, sala-de-bombas 1–2 bombas (+0–1 depósito), pasillo 0. `id` único, posición SIEMPRE dentro del rectángulo de su sala (auto-validado). El estado simulado (`apagada`/`encendida`/`rota`) vive en `world`/`simulation` ([SIMULATION.md](./SIMULATION.md)); las `fuga` nacen `encendidas` y no se accionan. Además, hay una garantía global de al menos un generador y una bomba por plano (ver nota de implementación).

```json
"entidades": [
  { "id": "e1", "tipo": "generador", "habitacion": "h1", "posicion": [2.0, 0, 2.0], "yaw": 0 }
]
```

**Errores** — `400` config inválida (con `campo` señalado), `405` método no permitido, `500` fallo del generador (no debería ocurrir; el motor responde el formato canónico):

```json
{ "error": { "code": "CONFIG_INVALIDA", "message": "deterioro debe estar entre 0 y 1", "campo": "deterioro" } }
```

**Concurrencia:** la construcción del plano se computa fuera del mutex; la sustitución final del puntero activo es atómica. Dos `generate` concurrentes no corrompen el mundo y el estado final es exactamente el de uno de ellos (probado con `-race`; ver "General").

**Nota de implementación:** el límite decodifica, rechaza campos desconocidos, exige `semilla`, valida/normaliza la config, responde el plano con la forma exacta de arriba **y materializa el mundo activo** con él. `generator.GenerarPlano` honra **semilla, numHabitaciones (grafo de anexión; tabique compartido de un muro y UNA puerta por conexión), tamanioHabitaciones, deterioro/edad (tintes y deterioroInicial/danios por sala) y colocación de entidades por perfil de sala**, y auto-valida invariantes (500 si se violara). Todo plano legal garantiza al menos un **generador**, una **bomba** y una **fuga**: si la geometría deja a la sala de máquinas sin generador o a la instalación sin bomba, una pasada determinista coloca la máquina que falta en una celda libre (o convierte un depósito/cuadro opcional). Las reglas y los acontecimientos de simulación están implementados en `simulation`/`events` (v0.3); las variantes de material siguen pendientes.

## GET `/api/world` — estado del mundo activo v0

Devuelve el estado autoritativo que el visor refleja (nunca reglas, nunca geometría de escena — las colocaciones estáticas van en el plano de `generate`).

- **200** con la vista ordenada por ID (los maps internos no filtran su orden al contrato):

```json
{
  "versionGenerador": "v7",
  "config": { "...": "la normalizada del último generate" },
  "tiempoSimulado": 0,
  "corriente": false,
  "salas": [
    { "id": "h1", "tipo": "sala-de-maquinas", "bbox": [0, 0, 8, 8], "nivelAgua": 0.3, "humedad": 0.25, "deterioroInicial": 0.62, "danios": ["humedad", "grietas"] },
    { "id": "h2", "tipo": "sala-de-bombas", "bbox": [8, 0, 4, 4], "nivelAgua": 1.0, "humedad": 0.75, "deterioroInicial": 0.41, "danios": ["oxido"] }
  ],
  "maquinas": [
    { "id": "e1", "tipo": "generador", "sala": "h1", "posicion": [2.0, 0, 2.0], "yaw": 0, "estado": "rota", "desgaste": 1 },
    { "id": "e2", "tipo": "fuga", "sala": "h1", "posicion": [6.0, 0, 2.0], "yaw": 1.5707963, "estado": "encendida", "desgaste": 0 },
    { "id": "e3", "tipo": "fuga", "sala": "h2", "posicion": [10.0, 0, 2.0], "yaw": 1.5707963, "estado": "encendida", "desgaste": 0 }
  ],
  "acontecimientos": [
    { "tiempo": 120, "codigo": "sala-anegada", "sala": "h2", "mensaje": "la sala alcanza el nivel máximo de agua" },
    { "tiempo": 600, "codigo": "maquina-averiada", "sala": "h1", "maquina": "e1", "mensaje": "la máquina se avería por desgaste" }
  ]
}
```

- `tiempoSimulado`: segundos simulados acumulados — avanza solo por `tick`, nunca reloj de pared ([SIMULATION.md](./SIMULATION.md)).
- `corriente`: `true` si AL MENOS un generador del complejo está `encendida` (red global v0; regla de `simulation`, la UI solo la refleja).
- `nivelAgua` y `humedad` normalizados 0–1 — las salas sin `fuga` nacen secas; `inundacionInicial` solo se aplica a las salas con `fuga`. El agua solo sube en salas con una fuga `encendida`; la humedad converge hacia `config.humedad + 0.5·nivelAgua` (SIMULATION.md "Reglas v0.2"). `deterioroInicial` (0–1) es el dato estático del plano que acelera el desgaste. `estado ∈ {apagada, encendida, rota}`: las `fuga` nacen `encendida` (rotura activa) y no son accionables; bombas/generadores acumulan `desgaste` (0–1) y pasan a `rota` al llegar a 1. Las acciones solo admiten `bomba`/`generador` (`409 ACCION_NO_PERMITIDA` para `fuga`/`deposito`/`cuadro-electrico`).
- **404** `SIN_MUNDO` si aún no se ha generado ninguno.

## POST `/api/world/tick` — avanzar la simulación

- Cuerpo: `{"segundos": N}` entero; N ≤ 0 o > 300 → `400 TIEMPO_INVALIDO` con `campo: "segundos"` **y el mundo no se muta** (rechazo antes de tocar estado). Sin mundo → `404 SIN_MUNDO`.
- **200**: la MISMA vista que `GET /api/world` ya actualizada (el cliente no vuelve a pedir: la respuesta del tick ES el estado nuevo). Reglas aplicadas: docs/SIMULATION.md "Reglas v0.3".

```json
{ "error": { "code": "TIEMPO_INVALIDO", "message": "segundos debe estar entre 1 y 300", "campo": "segundos" } }
```

## POST `/api/world/reset` — reiniciar sin regenerar

- Sin cuerpo obligatorio. Reconstruye el estado inicial sobre el **mismo plano activo** (`tiempoSimulado = 0`, agua/humedad iniciales, `desgaste = 0`, máquinas en su estado de arranque e historial vacío) sin volver a ejecutar el generador.
- **200**: la misma vista que `GET /api/world` ya reiniciada. Sin mundo → `404 SIN_MUNDO`.

## POST `/api/entities/{id}/action` — accionar una máquina

- Cuerpo: `{"accion": "encender" | "apagar"}`. Idempotente.
- Códigos: `200` con la vista actualizada · `404 ENTIDAD_NO_ENCONTRADA` (`campo:"id"`) · `400 ACCION_INVALIDA` (`campo:"accion"`) · `409 ACCION_NO_PERMITIDA` si la entidad no es accionable (`fuga`, `deposito`, `cuadro-electrico`) o la máquina está `rota` por desgaste (no hay reparación en v0) · `404 SIN_MUNDO`.

## Obligaciones del contrato

Esquemas de solicitud/respuesta y tipos de datos · campos obligatorios vs opcionales · límites numéricos (p. ej., dt positivo y acotado) · códigos HTTP · formato de errores · comportamiento ante identificadores inexistentes · reglas de concurrencia · semántica temporal (`tick` avanza segundos **simulados**, no de reloj).

**La API no acepta datos inválidos silenciosamente**; todo se valida y normaliza en el límite (configuración: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

Formato de errores (`campo` se incluye cuando el límite puede identificar el campo; los mensajes son en español y los errores de sintaxis JSON no tienen campo):

```json
{
  "error": {
    "code": "TIEMPO_INVALIDO",
    "message": "segundos debe estar entre 1 y 300",
    "campo": "segundos"
  }
}
```

Los mensajes son descriptivos y en español; por ejemplo, un tipo incorrecto en `semilla` devuelve `campo: "semilla"` y un mensaje con el tipo esperado. Códigos actuales: `CONFIG_INVALIDA`, `FALLO_GENERACION`, `SIN_MUNDO`, `TIEMPO_INVALIDO`, `ENTIDAD_NO_ENCONTRADA`, `ACCION_INVALIDA`, `ACCION_NO_PERMITIDA`, `FALLO_SIMULACION`.

## Uso por el frontend

- `generate` → el motor devuelve el **plano** y el frontend lo ensambla — la sincronización plano/mundo ya no existe como problema: ambos nacen del mismo generador ([ADR-0006](./decisions/0006-generacion-en-motor.md)).
- `tick` / `reset` / acciones → el frontend recibe estado + acontecimientos y actualiza lo visual sin recalcular reglas ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)).
- `GET /api/world` → única fuente para paneles de sistemas, agua, estados de entidades e historial.

Sin WebSockets en el MVP; si las actualizaciones frecuentes los justifican, se decide con documentación ([ARCHITECTURE.md](./ARCHITECTURE.md), decisión abierta 2).
