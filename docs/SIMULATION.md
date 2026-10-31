# SIMULATION — UMBRA

## Propósito y alcance

Motor independiente, determinista y discreto que evoluciona el estado lógico del mundo: modelo del mundo, sistemas, pasos temporales, determinismo y acontecimientos. No cubre el transporte HTTP ([API.md](./API.md)) ni la representación visual ([FRONTEND.md](./FRONTEND.md)).

**Principio inviolable:** Go es la única fuente de verdad de la simulación ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)). El motor no depende del navegador, ni del framerate, ni de la hora del sistema.

## Modelo del mundo (datos lógicos)

Tiempo simulado · estado eléctrico · estado de generadores · estado de bombas · fugas · **nivel de agua por habitación** · humedad · entidades · acontecimientos recientes · historial.

Cada **habitación**: ID único, tipo funcional, posición, dimensiones, conexiones, deterioro, humedad y contenido. Tipos disponibles: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md). Los modelos internos de Go no tienen por qué coincidir con las estructuras visuales del frontend.

Una **entidad** (generador, bomba, tubería, fuga, luz, sensor, depósito) tiene propiedades físicas/visuales y un **estado lógico independiente de su modelo 3D** (mapeo visual: [FRONTEND.md](./FRONTEND.md)).

## Sistemas simulados (MVP)

| Sistema | Regla simplificada |
|---|---|
| **Eléctrico** | Determina si una entidad recibe corriente. Un generador operativo suministra; las averías desactivan a los dependientes. Sin red eléctrica físicamente precisa. |
| **Bombeo** | Bomba activa reduce el agua de su habitación a una capacidad configurable (tasa no negativa); bomba inactiva no extrae nada. |
| **Fugas** | Una fuga activa añade agua a su zona a tasa determinada; el aporte por paso depende de la tasa × duración del paso. |
| **Acumulación** | Nivel de agua por habitación con límites definidos. Aproximación de **volumen uniforme**: sin dinámica de fluidos ni olas. |
| **Humedad** | Aumenta en presencia de fugas; disminuye con una tasa simplificada de secado/ventilación. |
| **Deterioro** | **Post-MVP**: crece en función de humedad/edad. Se representa con materiales, manchas y variantes de modelos; nunca deformando geometría en tiempo real. |

## Pasos temporales

`Advance(world, dt)`, en orden:

1. Validar el paso temporal (dt positivo y acotado).
2. Evaluar los sistemas.
3. Calcular aportes y extracciones de agua.
4. Actualizar niveles de agua.
5. Actualizar humedad.
6. Detectar transiciones de estado.
7. Registrar acontecimientos.
8. Actualizar el tiempo simulado.

La secuencia es orientativa; antes de introducir interacciones complejas entre sistemas se **documenta el orden de actualización**, evitando resultados que dependan accidentalmente del orden de iteración.

## Determinismo

Mismo estado inicial + mismos pasos temporales → mismos resultados. Prohibido: hora del sistema, temporizadores aleatorios no controlados, acoplamiento al framerate. Si en el futuro hay eventos aleatorios, se usará un PRNG determinista explícito (mismo estándar que en generación: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

## Restricciones de validez

Nunca: niveles de agua negativos · humedad fuera de rango · tasas de bombeo negativas · pasos temporales inválidos · referencias a entidades inexistentes · acontecimientos duplicados · estados contradictorios entre sistemas.

No se busca física de precisión científica: un sistema **coherente, comprobable y visualmente convincente**.

## Acontecimientos e historial

Su función: explicar qué ocurrió y por qué cambió un sistema; depurar la simulación; preparar futuros snapshots/reproducción.

Catálogo propuesto (nombres provisionales hasta integrarlos con la UI):

`generator_started` · `generator_failed` · `pump_stopped` · `pump_started` · `leak_detected` · `water_level_increased` · `room_flooded` · `light_power_lost`

Campos por acontecimiento: identificador, tipo, tiempo simulado, entidad relacionada, habitación relacionada, datos adicionales. Transporte y esquema definitivo: [API.md](./API.md).

**Regla anti-spam:** solo se registra la **transición** (la bomba pasa a inactiva una vez), nunca el mismo acontecimiento repetido en cada paso si el estado no cambió de forma significativa.
