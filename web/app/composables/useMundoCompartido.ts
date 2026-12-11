// Composable del mundo en vista (Fase 5, paso 2): un único lazo de sondeo
// — POST /api/world/tick, cuya respuesta ya es la vista — compartido por el
// visor (que pinta el estado) y el panel (que lo lista y pide acciones).
// GET /api/world se usa solo al arrancar; tick y acción ya devuelven la vista.
// FRONTEND.md: sin llamadas duplicadas; el estado del backend es la única
// fuente, aquí no se calcula ninguna regla (ADR-0001).
import type { AcontecimientoVista, MaquinaVista, MundoVista, SalaVista } from "~/composables/types";
import { logger } from "~/utils/logger";

interface ErrorApi {
  code?: string;
  campo?: string;
  message?: string;
}

// Mensaje canónico del motor: { error: { code, message, campo } } (docs/API.md).
// Si el cuerpo no es el esperado, queda el código HTTP como último recurso.
export const mensajeErrorApi = async (resp: Response): Promise<string> => {
  const cuerpo = (await resp.json().catch(() => null)) as { error?: ErrorApi } | null;
  const error = cuerpo?.error;
  if (!error?.message) return `HTTP ${resp.status}`;
  return error.campo ? `${error.message} (campo: ${error.campo})` : error.message;
};

// Estado vivo de la última vista recibida (tick o GET /api/world).
const salas = ref<SalaVista[]>([]);
const maquinas = ref<MaquinaVista[]>([]);
const acontecimientos = ref<AcontecimientoVista[]>([]);
// Corriente: la red global del complejo la DECIDE el motor (la vista la
// trae); aquí solo se refleja.
const corriente = ref(false);
// Pausa del RELOJ de simulación (estado de UI): congela el tick; las
// acciones del usuario siguen permitidas y refrescan el estado. Reanudar
// devuelve el ritmo normal (10 s simulados / 2 s reales).
const pausado = ref(false);
const tiempoSimulado = ref(0);
const errorMundo = ref<string | null>(null);
// mapeo id → true mientras hay una acción en vuelo (estado de carga de la UI).
const accionando = ref<Record<string, boolean>>({});

let activo = false;
let cronometro: number | null = null;
let enVuelo = false;

const notificarError = (error: unknown): void => {
  // Motor caído: se refleja sin spamear la consola.
  errorMundo.value = error instanceof Error ? error.message : String(error);
  logger.warn("sondeo interrumpido", { error: errorMundo.value });
};

const aplicarMundo = (m: MundoVista): void => {
  salas.value = m.salas;
  corriente.value = m.corriente;
  maquinas.value = m.maquinas;
  acontecimientos.value = m.acontecimientos;
  tiempoSimulado.value = m.tiempoSimulado;
  errorMundo.value = null;
};

const refrescar = async (): Promise<void> => {
  const resp = await fetch("/api/world");
  if (!resp.ok) throw new Error(await mensajeErrorApi(resp));
  aplicarMundo((await resp.json()) as MundoVista);
};

// El RELOJ del mundo lo mueve el motor; aquí solo se pide avanzar y se mira.
// 10 s simulados cada 2 s reales es ritmo de demo — el backend no depende de
// este intervalo (otro cliente, o ninguno, cambiaría solo la velocidad
// percibida, nunca las reglas).
// Un paso = un tick del motor de 10 s simulados (mismo tamaño que el sondeo:
// la UI no inventa reglas, solo elige CUÁNDO avanzar — docs/FRONTEND.md).
const PASO_SEGUNDOS = 10;

const avanzar = async (): Promise<void> => {
  if (enVuelo) return; // un mundo lento no se apila sobre sí mismo
  enVuelo = true;
  try {
    const resp = await fetch("/api/world/tick", {
      body: JSON.stringify({ segundos: PASO_SEGUNDOS }),
      headers: { "Content-Type": "application/json" },
      method: "POST",
    });
    if (!resp.ok) throw new Error(await mensajeErrorApi(resp));
    // El tick devuelve la misma vista que GET /api/world: no hace falta
    // volver a pedirla (docs/API.md).
    aplicarMundo((await resp.json()) as MundoVista);
  } catch (error) {
    notificarError(error);
  } finally {
    enVuelo = false;
  }
};

const iniciarSondeo = (): void => {
  if (cronometro !== null) return;
  cronometro = globalThis.setInterval(() => {
    if (activo && !pausado.value) void avanzar();
  }, 2000);
};

const alternarPausa = (): void => {
  pausado.value = !pausado.value;
};

export const useMundoCompartido = () => ({
  accion: async (id: string, accion: "encender" | "apagar") => {
    if (accionando.value[id]) return; // un clic por máquina en vuelo, basta
    accionando.value = { ...accionando.value, [id]: true };
    try {
      const resp = await fetch(`/api/entities/${id}/action`, {
        body: JSON.stringify({ accion }),
        headers: { "Content-Type": "application/json" },
        method: "POST",
      });
      if (!resp.ok) {
        // El error del motor es dato: se muestra su `message` canónico.
        const mensaje = await mensajeErrorApi(resp);
        errorMundo.value = `en ${id}: ${mensaje}`;
        logger.warn("acción rechazada", { error: mensaje, id });
        return;
      }
      // La acción devuelve la misma vista que GET /api/world: se aplica
      // directamente y no se pide otra lectura.
      aplicarMundo((await resp.json()) as MundoVista);
    } catch (error) {
      notificarError(error);
    } finally {
      const { [id]: _salió, ...resto } = accionando.value;
      accionando.value = resto;
    }
  },
  accionando,
  acontecimientos,
  // El mundo existe desde el primer GET: tras generar (o regenerar) el plano.
  activar: async () => {
    activo = true;
    try {
      await refrescar();
    } catch (error) {
      notificarError(error);
    }
    iniciarSondeo();
  },
  alternarPausa,
  avanzarPaso: avanzar,
  corriente,
  // El visor desmontado (navegación futura) no debe seguir moviendo el reloj.
  detener: () => {
    activo = false;
    if (cronometro !== null) {
      globalThis.clearInterval(cronometro);
      cronometro = null;
    }
  },
  errorMundo,
  // Fugas del mundo en vista: las salas que riegan (el panel las lista; la
  // regla de dónde sube el agua la manda el motor, no esto).
  fugas: computed(() =>
    maquinas.value.filter((m) => m.tipo === "fuga" && m.estado === "encendida"),
  ),
  maquinas,
  pausado,
  reiniciar: async () => {
    if (enVuelo) return;
    enVuelo = true;
    try {
      const resp = await fetch("/api/world/reset", { method: "POST" });
      if (!resp.ok) throw new Error(await mensajeErrorApi(resp));
      aplicarMundo((await resp.json()) as MundoVista);
      logger.info("mundo reiniciado");
    } catch (error) {
      notificarError(error);
    } finally {
      enVuelo = false;
    }
  },
  salas,
  tiempoSimulado,
});
