# SIMULATION — UMBRA

## Propósito y alcance

Motor independiente, determinista y discreto que evoluciona el estado lógico del mundo: modelo del mundo, sistemas, pasos temporales, determinismo y acontecimientos. No cubre el transporte HTTP ([API.md](./API.md)) ni la representación visual ([FRONTEND.md](./FRONTEND.md)).

**Principio inviolable:** Go es la única fuente de verdad de la simulación ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)). El motor no depende del navegador, ni del framerate, ni de la hora del sistema.

## Modelo del mundo (datos lógicos)

Tiempo simulado · estado eléctrico · estado de generadores · estado de bombas · desgaste · fugas · **nivel de agua por habitación** · humedad · entidades · acontecimientos recientes · historial.

Cada **habitación** tiene ID único, tipo funcional, bbox, nivel de agua y humedad. Las conexiones se materializan como una `wall-door` en el plano y no se duplican como estado. El plano incluye además `deterioroInicial` (0–1) y `danios` por sala; son datos de partida estáticos, no estado dinámico. Tipos disponibles: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md). Los modelos internos de Go no tienen por qué coincidir con las estructuras visuales del frontend.

Una **entidad** con estado lógico (generador, bomba, fuga, cuadro eléctrico, depósito) lo mantiene independiente de su modelo 3D (mapeo visual: [FRONTEND.md](./FRONTEND.md)). Bombas y generadores acumulan `desgaste` (0–1); el resto de entidades tiene estados fijos. La `luz` y las tuberías son colocaciones estáticas, no entidades simuladas; un sensor no existe todavía.

## Sistemas simulados (MVP)

| Sistema | Regla simplificada |
|---|---|
| **Eléctrico** | Red global v0: hay corriente si ≥1 generador está `encendido`. Una máquina `rota` no suministra ni bombea. |
| **Bombeo** | Bomba `encendida` reduce el agua de su habitación a `BombeoPorSegundo = 0.02` por segundo, solo con corriente; inactiva no extrae. La tasa es fija en v0. |
| **Fugas** | Una fuga activa (`estado: encendida`) añade agua a su sala a `FugaPorSegundo = 0.01` por segundo y por fuga; el aporte depende de la tasa × duración del paso. |
| **Averías** | Bombas/generadores encendidos acumulan `desgaste`; la humedad y el `deterioroInicial` de su sala aceleran el fallo. Al llegar a 1 pasan a `rota` y se registra `maquina-averiada`. Sin PRNG ni reparación en v0. |
| **Acumulación** | Nivel de agua por habitación con límites definidos. Aproximación de **volumen uniforme**: sin dinámica de fluidos ni olas. |
| **Humedad** | Cada sala converge hacia `Config.Humedad + 0.5·nivelAgua`; el agua moja y el bombeo seca. Sin PRNG ni eventos propios. |
| **Deterioro** | El plano ya trae `deterioroInicial` y `danios` por sala; **Post-MVP** es su evolución dinámica en función de humedad/edad. Se representa con materiales, manchas y variantes de modelos; nunca deformando geometría en tiempo real. |

## Pasos temporales

`Advance(world, dt)`, en orden:

1. Validar el paso temporal (dt positivo y acotado).
2. Evaluar los sistemas.
3. Calcular aportes y extracciones de agua.
4. Actualizar niveles de agua.
5. Actualizar humedad.
6. Actualizar desgaste y detectar averías.
7. Detectar transiciones de estado.
8. Registrar acontecimientos.
9. Actualizar el tiempo simulado.

La secuencia es orientativa; antes de introducir interacciones complejas entre sistemas se **documenta el orden de actualización**, evitando resultados que dependan accidentalmente del orden de iteración.

## Reglas v0.1 (agua), v0.2 (humedad) y v0.3 (averías)

Concretan los pasos 2–6 y 9 de arriba; la propagación entre salas y la reparación
quedan para más adelante:

- **Fuga localizada**: SOLO las salas con una entidad `fuga` activa (`estado: encendida`) acumulan agua, a `FugaPorSegundo = 0.01` **por cada fuga** en la sala (2 fugas = doble riego). Sin fuga, la sala permanece seca y no recibe `inundacionInicial`; esa agua inicial solo se aplica a las salas con fuga. El generador actual (v7) garantiza **una fuga estructural en toda sala de bombeo** (reserva de celda: el agua nace donde está la defensa; ley de reparto: todo mundo de ≥2 salas tiene al menos una sala de bombas) más **0–2 decorativas** — esas son el caos verdadero: no hay forma de pararlas hasta que exista la regla de reparación. Invariante verificada por barrido en tests (120 semillas × tamaños 1–8).
- **Bombeo**: cada bomba `encendida` drena SU sala a `BombeoPorSegundo = 0.02`, **solo si hay corriente**. Otras máquinas encendidas NO drenan.
- **Humedad (v0.2)**: cada sala parte de `Config.Humedad` y converge hacia
  `objetivo = clamp(Config.Humedad + 0.5·nivelAgua, 0, 1)` con constante de
  tiempo de 120 s (`Δ = (objetivo − humedad)·min(1, dt/120)`). El agua moja y
  el bombeo seca; sin PRNG ni acontecimientos propios, clamp [0, 1].
- **Electricidad v0 (red global)**: hay corriente si ≥1 generador del complejo está `encendida`. El corte de corriente NO muta estados (la bomba encendida sigue encendida — simplemente no bombea); la vista expone `corriente` para que el frontend refleje sin interpretar (ADR-0001). Sin cableado espacial ni tensión por sala: eso pedirá su regla si algún día hace falta.
- **Averías v0.3**: cada bomba/generador `encendido` acumula
  `desgaste += DesgasteBasePorSegundo · (1 + 1,5·humedad + 1,5·deterioroInicial) · dt`;
  una bomba solo lo hace si hay corriente. Al alcanzar 1 pasa a `rota` (deja de operar)
  y se registra `maquina-averiada` una sola vez. La corriente se evalúa al inicio del
  tick: una avería no cambia el bombeo hasta el tick siguiente. No hay PRNG ni reparación en v0.
- **Clamp**: nivel siempre en [0, 1]; `tiempoSimulado` acumula solo segundos declarados por los ticks (nunca reloj real).
- **Tick**: `simulation.Avanzar(mundo, dt)` con dt entero en 1–300 s
  (`DuracionMaxima`) — fuera de rango, `ErrTiempoInvalido` y **el mundo no se
  muta** (rechazo antes de tocar nada).
- **Acciones**: `encender/apagar` solo en `bomba`/`generador` (idempotentes; `fuga` y demás reciben `ACCION_NO_PERMITIDA`); una máquina `rota` no admite operación y no existe reparación en v0. La rotura la produce el desgaste v0.3.
- **Arranque**: las bombas y generadores nacen `apagados`; las `fuga` nacen `encendidas` (una rotura presente es una fuga activa) y no se accionan.
- **Orden determinista**: drenajes y salas procesados por ID ordenado — el
  resultado no depende del orden de iteración de maps.
- **Garantía de máquinas**: todo plano legal tiene al menos un generador y una bomba; las salas cuyo perfil exige ≥1 máquina nacen con suelo mínimo 2×2 celdas y admiten como mucho 3 puertas; una sala de bombas conserva su bomba.

## Determinismo

Mismo estado inicial + mismos pasos temporales → mismos resultados. Prohibido: hora del sistema, temporizadores aleatorios no controlados, acoplamiento al framerate. Si en el futuro hay eventos aleatorios, se usará un PRNG determinista explícito (mismo estándar que en generación: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

## Restricciones de validez

Nunca: niveles de agua negativos · humedad fuera de rango · desgaste fuera de [0,1] · tasas de bombeo negativas · pasos temporales inválidos · referencias a entidades inexistentes · acontecimientos duplicados · estados contradictorios entre sistemas.

No se busca física de precisión científica: un sistema **coherente, comprobable y visualmente convincente**.

## Acontecimientos e historial

Su función: explicar qué ocurrió y por qué cambió un sistema; depurar la simulación; preparar futuros snapshots/reproducción.

Catálogo **v0 implementado** (`engine/internal/events`): `maquina-encendida` · `maquina-apagada` · `maquina-averiada` · `sala-anegada` · `sala-secada`. La ampliación queda para la reparación y otros sistemas: `generator_started/failed` · `leak_detected` · `light_power_lost` (nombres definitivos entonces, con su regla y su test).

Campos por acontecimiento (v0, en el alambre: `GET /api/world` → `acontecimientos`): `tiempo` (segundos **simulados** al ocurrir — al acabar el tick que lo provocó; las acciones usan el tiempo corriente), `codigo`, `sala` y/o `maquina` según proceda, `mensaje` opcional. Historial **FIFO acotado a 120** entradas (las viejas se descartan).

**Regla anti-spam:** solo se registra la **transición** (la bomba pasa a inactiva una vez), nunca el mismo acontecimiento repetido en cada paso si el estado no cambió de forma significativa.
