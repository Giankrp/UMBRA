<script setup lang="ts">
// Visor 3D de UMBRA (Fase 5, Paso 1) — ensambla el plano del motor y REFLEJA
// el estado del mundo: un volumen de agua real por sala (altura = nivel del
// backend) y pilotos emisivos que encienden/apagan las máquinas. El visor no
// simula nada: la altura del agua la manda exclusivamente GET /api/world.
// Reglas aplicadas (docs/FRONTEND.md): inicialización solo en cliente, un único
// renderer, dispose completo al desmontar, fallback a primitivas cuando un
// modelo o el propio plano no está disponible — y degradación visible (nunca
// escena vacía en silencio).
// `ref`, `onMounted`, `onBeforeUnmount` y `<SceneViewer />` llegan
// auto-importados por Nuxt — no se declaran a mano.
// `Tres` es solo de TIPOS (import type: cero runtime, seguro en SSR); los
// módulos reales de three se importan dinámicamente dentro de onMounted.
import type * as Tres from "three";
import type { PlanoGenerado, VistaCamara } from "~/composables/types";
import { capaDeModulo, crearGestorModelos } from "~/utils/scene/modelos";
import { crearBancoMateriales, intensidadDeEstado } from "~/utils/scene/materiales";
import { mensajeErrorApi, useMundoCompartido } from "~/composables/useMundoCompartido";
import { crearRigCamaras } from "~/utils/scene/camaras";
import { logger } from "~/utils/logger";

// El estado del mundo lo porta el composable compartido (un solo lazo de
// sondeo para visor y panel): useMundoCompartido.

const {
  activar: activarMundo,
  corriente,
  detener: detenerMundo,
  maquinas,
  salas,
  tiempoSimulado,
} = useMundoCompartido();

const container = ref<HTMLDivElement | null>(null);

// Estado del control de regeneración (setup scope: la plantilla lo necesita).
const semilla = ref(7);
const numSalas = ref(4);
const deterioro = ref(0.65);
// Años de la instalación (0–100): segunda mitad del factor de deterioro
// visual — 0.6·deterioro + 0.4·edad/100 (FRONTEND.md).
const edad = ref(0);
const humedadInicial = ref(0);
const inundacionInicial = ref(0);
const estadoPlano = ref<"listo" | "cargando" | "error">("cargando");
const mensajePlano = ref("");
let llamarRegenerar: (() => void) | null = null;
const regenerar = () => {
  llamarRegenerar?.();
};
// El dado NO es azar de escena: escoge una semilla al azar y la ESCRIBE en el
// campo visible — la instalación sigue siendo reproble (esa semilla la
// reproduce) y el usuario sabe siempre qué número está viendo.
const tirarDado = () => {
  semilla.value = Math.floor(Math.random() * 1_000_000);
  llamarRegenerar?.();
};
// Modo construir (vídeo/demo): revela el plano ya cargado por capas —
// suelos → muros → puertas y postes → máquinas. No pide nada al motor: es
// presentación del plano actual, no otra generación.
const construyendo = ref(false);
// Ritmo del modo construir: factor sobre la duración objetivo total (~2,6 s).
// Se lee al PULSAR 🎬 (cambiarlo durante una construcción en curso afecta a
// la siguiente, no a la actual — para grabar el vídeo: ajusta, luego pulsa).
const velocidad = ref(1);
// Factor visual de deterioro del complejo (0 = recién pintado, 1 = ruina):
// 60% deterioro + 40% edad/100 + 30% humedad media (docs/FRONTEND.md).
// El uniforme es COMPARTIDO por todas las chapas pintadas: la humedad
// simulada lo actualiza en vivo sin recrear materiales.
let factorBase = 0.39;
let factorDeterioro = factorBase;
const uniformeDeterioro = { value: factorDeterioro };

// Capa de cámaras (FRONTEND.md): presets de UI sobre LA MISMA escena. Los
// valores son estado de UI; los objetivos se derivan del plano en el visor.
const vistas = ref<VistaCamara[]>([]);
const vistaActiva = ref("orbita");
let llamarVista: ((valor: string) => void) | null = null;
const cambiarVista = () => {
  llamarVista?.(vistaActiva.value);
};
let llamarConstruir: (() => void) | null = null;
const construirUI = () => {
  llamarConstruir?.();
};

let teardown: (() => void) | null = null;
let cancelled = false;

onMounted(async () => {
  const el = container.value;
  if (!el) return;

  // Importación dinámica: three no se evalúa ni se descarga en el servidor
  // (SSR); solo en el cliente al montar el visor.
  const THREE = await import("three");
  const { OrbitControls } = await import("three/addons/controls/OrbitControls.js");
  const { GLTFLoader } = await import("three/addons/loaders/GLTFLoader.js");

  // El componente pudo desmontarse mientras se resolvían los módulos.
  if (cancelled || !el.isConnected) return;

  const renderer = new THREE.WebGLRenderer({ antialias: true });
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
  // Respuesta fílmica: sin tone mapping los metales y el óxido se ven planos.
  renderer.toneMapping = THREE.ACESFilmicToneMapping;
  renderer.toneMappingExposure = 1.0;
  // Ancho/alto mínimos de 1 px: un clienteWidth 0 daría aspect 0 y una
  // proyección degenerada (todo fuera del frustum = escena "vacía").
  renderer.setSize(Math.max(el.clientWidth, 1), Math.max(el.clientHeight, 1));
  el.appendChild(renderer.domElement);

  const scene = new THREE.Scene();
  scene.background = new THREE.Color(0x0b0e12);
  // Niebla sutil: separa planos y da profundidad sin lavar los interiores.
  scene.fog = new THREE.FogExp2(0x0b0e12, 0.026);

  // Entorno IBL de estudio (RoomEnvironment): da reflejos físicos a los
  // materiales metálicos sin descargar un HDRI. Es lo que separa "plastilina"
  // de metal: sin entorno, metalness > 0 se ve negro.
  let entorno: Tres.Texture | null = null;
  try {
    const { RoomEnvironment } = await import("three/addons/environments/RoomEnvironment.js");
    const pmrem = new THREE.PMREMGenerator(renderer);
    entorno = pmrem.fromScene(new RoomEnvironment(), 0.04).texture;
    scene.environment = entorno;
    pmrem.dispose();
  } catch {
    logger.warn("entorno IBL no disponible; se usan solo luces directas");
  }

  const rigCamaras = crearRigCamaras(THREE, OrbitControls, {
    domElement: renderer.domElement,
    el,
  });

  scene.add(new THREE.HemisphereLight(0xa8b6c8, 0x1c2129, 1.4));
  const keyLight = new THREE.DirectionalLight(0xffffff, 1.3);
  keyLight.position.set(3, 5, 2);
  scene.add(keyLight);

  const bancoMateriales = await crearBancoMateriales(THREE, renderer, uniformeDeterioro);
  const modelos = crearGestorModelos(THREE, new GLTFLoader(), bancoMateriales.reemplazar);

  let generacion = 0; // invalida cargas obsoletas si el usuario regenera rápido
  let grupoPlano: Tres.Group | null = null;
  let cronos: number[] = []; // timeouts del modo construir pendientes

  // --- Agua y pilotos (Fase 5): el visor ALMACENA la referencia visual, el
  // motor MANDA el valor. Un volumen por sala con la base en y=0 para escalar
  // la altura sin mover el fondo. ---
  const aguas = new Map<string, Tres.Mesh>();
  const pilotos = new Map<string, Tres.MeshStandardMaterial[]>();
  const ALTURA_MAX_AGUA = 3.5; // deja rechufo bajo el techo de 4 m

  const cargarPlano = async () => {
    const mia = ++generacion;
    estadoPlano.value = "cargando";
    mensajePlano.value = "";
    for (const c of cronos) globalThis.clearTimeout(c); // cancela construcciones en curso
    cronos = [];
    construyendo.value = false;
    aguas.clear(); // el agua del plano viejo ya no existe: nada de referencias colgando
    pilotos.clear();
    try {
      const resp = await fetch("/api/world/generate", {
        body: JSON.stringify({
          deterioro: deterioro.value,
          edad: edad.value,
          humedad: humedadInicial.value,
          inundacionInicial: inundacionInicial.value,
          numHabitaciones: numSalas.value,
          semilla: semilla.value,
        }),
        headers: { "Content-Type": "application/json" },
        method: "POST",
      });
      if (!resp.ok) throw new Error(await mensajeErrorApi(resp));
      const plano = (await resp.json()) as PlanoGenerado;
      const deterioroPlano = plano.config?.deterioro ?? 0.65;
      const edadPlano = plano.config?.edad ?? 0;
      const humedadPlano = plano.config?.humedad ?? 0;
      factorBase = Math.min(1, Math.max(0, 0.6 * deterioroPlano + 0.4 * (edadPlano / 100)));
      factorDeterioro = Math.min(1, Math.max(0, factorBase + 0.3 * humedadPlano));
      uniformeDeterioro.value = factorDeterioro;
      if (cancelled || mia !== generacion) return;

      vistas.value = rigCamaras.actualizarObjetivosPlano(plano, vistaActiva.value);

      const grupo = new THREE.Group();
      await Promise.allSettled(
        plano.colocaciones.map(async (col) => {
          const raiz = await modelos.cargarColocacion(col);
          if (!raiz) return;
          const etapa = capaDeModulo(col.modulo);
          raiz.position.set(col.posicion[0], col.posicion[1], col.posicion[2]);
          raiz.rotation.y = col.yaw;
          raiz.traverse((o) => {
            if (o instanceof THREE.Mesh) o.userData.etapa = etapa;
          });
          grupo.add(raiz);
          if (col.modulo === "luz") {
            const practica = new THREE.PointLight(0xffd2a1, 10, 7, 2);
            practica.position.set(col.posicion[0], col.posicion[1] - 0.25, col.posicion[2]);
            grupo.add(practica);
          }
        }),
      );

      await Promise.allSettled(
        (plano.entidades ?? []).map(async (ent) => {
          const raiz = await modelos.cargarEntidad(ent);
          raiz.position.set(ent.posicion[0], ent.posicion[1], ent.posicion[2]);
          raiz.rotation.y = ent.yaw;
          raiz.traverse((o) => {
            if (!(o instanceof THREE.Mesh)) return;
            o.userData.etapa = 3;
            // Pilotos emisivos: la misma máquina guarda sus materiales de
            // indicador (pilot-*) para que el estado del mundo los encienda.
            const mat = Array.isArray(o.material) ? o.material[0] : o.material;
            if (mat && mat.name.startsWith("pilot-")) {
              const lista = pilotos.get(ent.id) ?? [];
              if (!lista.includes(mat as Tres.MeshStandardMaterial)) {
                lista.push(mat as Tres.MeshStandardMaterial);
              }
              pilotos.set(ent.id, lista);
            }
          });
          grupo.add(raiz);
        }),
      );

      if (cancelled || mia !== generacion) {
        modelos.liberarGrupo(grupo); // llegó tarde: nada de ensuciar la escena actual
        return;
      }

      const capas = modelos.agregarCapasHabitaciones(
        grupo,
        plano.habitaciones ?? [],
        bancoMateriales.crearMaterialTecho(),
      );
      for (const [id, agua] of capas.aguas) aguas.set(id, agua);
      rigCamaras.setGrupoTechos(capas.techos, vistaActiva.value);

      if (grupoPlano) {
        scene.remove(grupoPlano);
        modelos.liberarGrupo(grupoPlano);
      }
      grupoPlano = grupo;
      scene.add(grupo);
      logger.info("plano cargado", {
        entidades: plano.entidades?.length ?? 0,
        habitaciones: plano.habitaciones?.length ?? 0,
      });
      estadoPlano.value = "listo";
      // Mundo nuevo en el motor: que el lazo compartido lo lea ya, sin esperar
      // el próximo sondeo (y activará su reloj de tick si estaba parado).
      void activarMundo();
    } catch (error) {
      if (cancelled || mia !== generacion) return;
      logger.error("no se pudo cargar el plano", error);
      estadoPlano.value = "error";
      mensajePlano.value = error instanceof Error ? error.message : String(error);
    }
  };

  // Modo construir (demo/vídeo): oculta el grupo del plano y lo revela pieza a
  // pieza, por capas (etapa). Presentación del plano YA cargado — no genera
  // nada ni toca el contrato.
  const construir = () => {
    if (!grupoPlano || construyendo.value || estadoPlano.value !== "listo") return;
    const mallas: Tres.Mesh[] = [];
    grupoPlano.traverse((o) => {
      if (o instanceof THREE.Mesh && o.userData.etapa !== undefined) mallas.push(o);
    });
    if (mallas.length === 0) return;
    mallas.sort((a, b) => (a.userData.etapa as number) - (b.userData.etapa as number));
    for (const m of mallas) m.visible = false;
    construyendo.value = true;
    // Duración objetivo total ~2,6 s modulada por el selector de ritmo; el
    // paso por pieza se acota [8 ms, 400 ms] para que edificios enormes no
    // duren un minuto ni los de 9 piezas un parpadeo.
    const objetivo = 2600 / velocidad.value;
    const paso = Math.min(400, Math.max(8, objetivo / mallas.length));
    mallas.forEach((m, i) => {
      cronos.push(
        globalThis.setTimeout(
          () => {
            m.visible = true;
            if (i === mallas.length - 1) construyendo.value = false;
          },
          (i + 1) * paso,
        ),
      );
    });
  };

  llamarRegenerar = () => {
    void cargarPlano();
  };
  llamarConstruir = construir;
  llamarVista = rigCamaras.aplicarVista;

  // El estado del mundo se REFLEJA: nivel de agua por sala y emisión de los
  // pilotos según lo que dijo el último GET (el lazo de sondeo es del
  // composable compartido). Nada de reglas aquí — si el frontend calculase
  // el agua, rompería ADR-0001.
  watchEffect(() => {
    for (const s of salas.value) {
      const agua = aguas.get(s.id);
      if (agua) {
        const nivel = Math.min(1, Math.max(0, s.nivelAgua));
        agua.visible = nivel > 0.004;
        agua.scale.y = Math.max(0.001, nivel * ALTURA_MAX_AGUA);
      }
    }
    // Emisión del piloto según estado del mundo (decisión de intensidad:
    // visual del frontend; el ESTADO es del backend).
    for (const q of maquinas.value) {
      for (const mat of pilotos.get(q.id) ?? []) {
        mat.emissiveIntensity = intensidadDeEstado(q.estado, corriente.value);
      }
    }
    // La humedad es estado del motor: aquí solo se refleja en el factor
    // visual compartido (ADR-0001: el visor no inventa reglas).
    if (salas.value.length > 0) {
      const humedadMedia =
        salas.value.reduce((suma, s) => suma + (s.humedad ?? 0), 0) / salas.value.length;
      factorDeterioro = Math.min(1, Math.max(0, factorBase + 0.3 * humedadMedia));
      uniformeDeterioro.value = factorDeterioro;
    }
  });

  void cargarPlano(); // primera carga: sin bloquear el resto del montaje

  // Rejilla de referencia de escala: 10 m con celdas de 1 m (ADR-0003). Bajo el
  // canto de la losa (-0,25 < -0,2) para que no sangre por la cara del suelo.
  const grid = new THREE.GridHelper(10, 10, 0x39424d, 0x252b33);
  grid.position.y = -0.25;
  scene.add(grid);

  const resize = () => {
    const w = Math.max(el.clientWidth, 1);
    const h = Math.max(el.clientHeight, 1);
    rigCamaras.resize(w, h);
    renderer.setSize(w, h);
  };
  const resizeObserver = new ResizeObserver(resize);
  resizeObserver.observe(el);

  renderer.setAnimationLoop(() => {
    rigCamaras.render(renderer, scene);
  });

  teardown = () => {
    cancelled = true;
    generacion++; // invalida cualquier carga en vuelo
    detenerMundo(); // el lazo compartido no sobrevive a un visor muerto
    for (const c of cronos) globalThis.clearTimeout(c);
    cronos = [];
    renderer.setAnimationLoop(null);
    rigCamaras.dispose();
    resizeObserver.disconnect();
    scene.traverse((obj) => {
      if (obj instanceof THREE.Mesh || obj instanceof THREE.GridHelper) {
        obj.geometry.dispose();
        const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach((m) => m.dispose());
      }
    });
    modelos.dispose();
    entorno?.dispose(); // textura PMREM del entorno IBL
    bancoMateriales.dispose(); // texturas compartidas: liberar una vez, al final
    renderer.dispose();
    renderer.domElement.remove();
  };
});

onBeforeUnmount(() => {
  cancelled = true;
  teardown?.();
  teardown = null;
});
</script>

<template>
  <div class="scene-viewer">
    <div ref="container" class="scene-canvas" aria-label="Visor 3D de UMBRA" />
    <div class="scene-vignette" aria-hidden="true" />
    <div class="scene-controls">
      <label for="semilla">semilla</label>
      <input id="semilla" v-model.number="semilla" type="number" min="0" step="1" />
      <button type="button" :disabled="estadoPlano === 'cargando'" @click="tirarDado">🎲</button>
      <button
        type="button"
        :disabled="construyendo || estadoPlano !== 'listo'"
        title="construir paso a paso (demo)"
        @click="construirUI"
      >
        🎬
      </button>
      <label for="salas">salas</label>
      <input id="salas" v-model.number="numSalas" type="number" min="1" max="16" step="1" />
      <label for="deterioro">deterioro</label>
      <input id="deterioro" v-model.number="deterioro" type="number" min="0" max="1" step="0.05" />
      <label for="edad">edad</label>
      <input id="edad" v-model.number="edad" type="number" min="0" max="100" step="1" />
      <label for="humedad">humedad</label>
      <input
        id="humedad"
        v-model.number="humedadInicial"
        type="number"
        min="0"
        max="1"
        step="0.05"
      />
      <label for="agua">agua</label>
      <input
        id="agua"
        v-model.number="inundacionInicial"
        type="number"
        min="0"
        max="1"
        step="0.05"
      />
      <label for="ritmo">ritmo</label>
      <select id="ritmo" v-model.number="velocidad">
        <option :value="0.5">lento</option>
        <option :value="1">normal</option>
        <option :value="2">rápido</option>
        <option :value="4">vf. rápido</option>
      </select>
      <label for="vista">vista</label>
      <select
        id="vista"
        v-model="vistaActiva"
        class="scene-vista"
        :disabled="estadoPlano !== 'listo'"
        @change="cambiarVista"
      >
        <option v-for="v in vistas" :key="v.valor" :value="v.valor">{{ v.etiqueta }}</option>
      </select>
      <button type="button" :disabled="estadoPlano === 'cargando'" @click="regenerar">
        regenerar
      </button>
      <span v-if="estadoPlano === 'listo'" class="scene-estado" title="reloj del mundo (backend)">
        t+{{ tiempoSimulado }} s
      </span>
      <span v-if="construyendo" class="scene-estado">construyendo…</span>
      <span v-else-if="estadoPlano === 'cargando'" class="scene-estado">generando…</span>
      <span v-else-if="estadoPlano === 'error'" class="scene-estado scene-error">
        motor no responde ({{ mensajePlano }})
      </span>
    </div>
  </div>
</template>

<style scoped>
.scene-viewer {
  position: absolute;
  inset: 0;
}
.scene-canvas {
  position: absolute;
  inset: 0;
}
.scene-canvas canvas {
  display: block;
}
.scene-vignette {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  background: radial-gradient(ellipse at center, transparent 52%, rgba(0, 0, 0, 0.55) 100%);
}
.scene-controls {
  position: absolute;
  top: 0.6rem;
  left: 0.6rem;
  z-index: 5;
  box-sizing: border-box;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem 0.5rem;
  max-width: calc(100% - 21.5rem); /* deja sitio al panel de sistemas */
  padding: 0.35rem 0.6rem;
  background: rgba(5, 9, 9, 0.72);
  border: 1px solid #232a33;
  border-radius: 0.5rem;
  color: #d8dee7;
  font:
    500 0.78rem/1.2 system-ui,
    sans-serif;
}
.scene-controls input,
.scene-controls select {
  padding: 0.15rem 0.35rem;
  background: #10141a;
  border: 1px solid #2c3540;
  border-radius: 0.35rem;
  color: #d8dee7;
  font: inherit;
}
.scene-controls input {
  width: 5.5rem;
}
.scene-controls select {
  width: 6.5rem;
}
.scene-controls .scene-vista {
  width: 10.5rem;
}
.scene-controls button {
  padding: 0.2rem 0.6rem;
  background: #1b2430;
  border: 1px solid #2c3540;
  border-radius: 0.35rem;
  color: #d8dee7;
  font: inherit;
  cursor: pointer;
}
.scene-controls button:disabled {
  opacity: 0.5;
  cursor: default;
}
.scene-estado {
  color: #7d8794;
}
.scene-error {
  color: #e06666;
}
</style>
