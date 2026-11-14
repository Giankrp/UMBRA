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
import { useMundoCompartido } from "~/composables/useMundoCompartido";

// Interfaz del plano JSON del motor (contrato: docs/API.md).
interface ColocacionPlano {
  habitacion: string;
  material?: string;
  modulo: string;
  posicion: [number, number, number];
  tinte?: [number, number, number];
  yaw: number;
}

interface EntidadPlano {
  habitacion: string;
  id: string;
  tipo: string;
  posicion: [number, number, number];
  yaw: number;
}

interface HabitacionPlano {
  bbox: [number, number, number, number]; // [x0, z0, w, d] metros
  id: string;
  tipo: string;
}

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

// Respaldo por tipo de entidad: los GLB del conjunto exigible ya existen y se
// cargan con la misma ruta loadAsync→fallback que las colocaciones. Esta caja
// solo aparece si el GLB falla; conserva el pivote de los módulos (base en
// y=0, ADR-0003).
const cajasPorTipoEntidad: Record<string, { tam: [number, number, number]; color: number }> = {
  bomba: { color: 0x46708a, tam: [0.6, 0.8, 0.6] },
  "cuadro-electrico": { color: 0x3f6b4f, tam: [0.8, 1.6, 0.4] },
  deposito: { color: 0x6b5d4f, tam: [1.0, 1.2, 1.0] },
  // Fuga: tramo de tubería reventado (placeholder reglado — el GLB vendrá
  // con el kit Tubería exigible, docs/3D-ASSETS.md #7).
  fuga: { color: 0x39657a, tam: [0.5, 1.1, 0.5] },
  generador: { color: 0x5d6673, tam: [1.2, 1.0, 0.8] },
};

const container = ref<HTMLDivElement | null>(null);

// Estado del control de regeneración (setup scope: la plantilla lo necesita).
const semilla = ref(7);
const numSalas = ref(4);
const deterioro = ref(0.65);
// Años de la instalación (0–100): segunda mitad del factor de deterioro
// visual — 0.6·deterioro + 0.4·edad/100 (FRONTEND.md).
const edad = ref(0);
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
interface Vista {
  etiqueta: string;
  valor: string;
}
const vistas = ref<Vista[]>([]);
const vistaActiva = ref("orbita");
let llamarVista: ((valor: string) => void) | null = null;
const cambiarVista = () => {
  llamarVista?.(vistaActiva.value);
};
let llamarConstruir: (() => void) | null = null;
const construirUI = () => {
  llamarConstruir?.();
};

// Capa de revelado para el modo construir por tipo de módulo.
const capaDeModulo = (modulo: string): number => {
  if (modulo === "floor") return 0;
  if (modulo === "wall-straight") return 1;
  return 2; // puertas y postes: estructura de huecos
};

// Emisión del piloto según el estado que reporta el backend (la decisión de
// intensidad es visual del frontend; el ESTADO es del motor). Una máquina
// "encendida" sin corriente pierde el brillo: se ve la intención sin poder.
const intensidadDeEstado = (estado: string, hayCorriente: boolean): number => {
  if (estado === "encendida" && hayCorriente) return 2.4;
  if (estado === "rota") return 1.5;
  if (estado === "encendida") return 0.8; // pedida pero sin red
  return 0.2;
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
    console.warn("[SceneViewer] entorno IBL no disponible; se usan solo luces directas.");
  }

  const camera = new THREE.PerspectiveCamera(
    50,
    Math.max(el.clientWidth, 1) / Math.max(el.clientHeight, 1),
    0.1,
    100,
  );
  camera.position.set(6.5, 4.2, 8.2);

  const controls = new OrbitControls(camera, renderer.domElement);
  controls.target.set(0, 1.4, 0);
  controls.enableDamping = true;
  controls.update();

  // Cámara ortográfica cenital (`planta`): misma escena, otro encuadre. Se
  // alterna el par cámara+controles activo; la geometría no se recompone
  // (FRONTEND.md: "el preset es estado de UI, nunca del mundo").
  const camaraPlanta = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 200);
  camaraPlanta.up.set(0, 0, -1); // norte del plano = arriba en pantalla
  const controlesPlanta = new OrbitControls(camaraPlanta, renderer.domElement);
  controlesPlanta.enableDamping = true;
  controlesPlanta.enableRotate = false; // cenital puro: solo pan y zoom
  controlesPlanta.enabled = false;
  let camaraActiva: Tres.Camera = camera;
  let controlesActivos: InstanceType<typeof OrbitControls> = controls;
  let plantaMediaAncho: number | null = null;

  // Datos del plano para derivar los objetivos de los presets (sin
  // coordenadas hardcodeadas): se recargan con cada plano y se vacían al
  // empezar una generación.
  const salasVista = new Map<string, { centroX: number; centroZ: number; radio: number }>();
  const entidadesVista = new Map<string, { x: number; y: number; z: number }>();
  let limitesPlano: { centroX: number; centroZ: number; radio: number } | null = null;
  let grupoTechos: Tres.Group | null = null;

  const colocarPerspectiva = (objetivo: Tres.Vector3, distancia: number) => {
    const direccion = new THREE.Vector3(0.62, 0.5, 0.62).normalize();
    camera.position.copy(objetivo).addScaledVector(direccion, distancia);
    controls.target.copy(objetivo);
    controls.update();
  };

  const aplicarVista = (valor: string) => {
    if (grupoTechos) grupoTechos.visible = valor !== "planta";
    if (valor === "planta" && limitesPlano) {
      const { centroX, centroZ, radio } = limitesPlano;
      camaraPlanta.position.set(centroX, 50, centroZ);
      controlesPlanta.target.set(centroX, 0, centroZ);
      plantaMediaAncho = radio * 1.15;
      const w = Math.max(el.clientWidth, 1);
      const h = Math.max(el.clientHeight, 1);
      const aspecto = w / h;
      camaraPlanta.left = -plantaMediaAncho;
      camaraPlanta.right = plantaMediaAncho;
      camaraPlanta.top = plantaMediaAncho / aspecto;
      camaraPlanta.bottom = -plantaMediaAncho / aspecto;
      camaraPlanta.updateProjectionMatrix();
      controlesPlanta.enabled = true;
      controls.enabled = false;
      controlesPlanta.update();
      camaraActiva = camaraPlanta;
      controlesActivos = controlesPlanta;
      return;
    }
    controlesPlanta.enabled = false;
    controls.enabled = true;
    camaraActiva = camera;
    controlesActivos = controls;
    plantaMediaAncho = null;
    if (valor.startsWith("sala:")) {
      const sala = salasVista.get(valor.slice(5));
      if (sala) {
        colocarPerspectiva(
          new THREE.Vector3(sala.centroX, 1.2, sala.centroZ),
          sala.radio * 1.6 + 2.2,
        );
        return;
      }
    }
    if (valor.startsWith("entidad:")) {
      const entidad = entidadesVista.get(valor.slice(8));
      if (entidad) {
        colocarPerspectiva(new THREE.Vector3(entidad.x, entidad.y + 0.6, entidad.z), 2.6);
        return;
      }
    }
    camera.position.set(6.5, 4.2, 8.2);
    controls.target.set(0, 1.4, 0);
    controls.update();
  };

  scene.add(new THREE.HemisphereLight(0xa8b6c8, 0x1c2129, 1.4));
  const keyLight = new THREE.DirectionalLight(0xffffff, 1.3);
  keyLight.position.set(3, 5, 2);
  scene.add(keyLight);

  // --- Materiales texturizados por nombre (docs/decisions/0005-*.md) ---
  // Se cargan UNA vez y viven en el visor (no en el plano): regenerar el plano
  // reutiliza las mismas texturas compartidas. Si el set no carga, se conservan
  // los materiales planos del GLB — degradación clara (FRONTEND.md).
  const materialesPorNombre = new Map<string, () => Tres.MeshStandardMaterial>();
  const texturas: Tres.Texture[] = [];
  try {
    const cargadorTexturas = new THREE.TextureLoader();
    const [albedo, normal, rugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/concrete-rough/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/concrete-rough/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/concrete-rough/roughness.jpg"),
    ]);
    texturas.push(albedo, normal, rugosidad);
    for (const textura of texturas) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    albedo.colorSpace = THREE.SRGBColorSpace; // los otros dos quedan lineales
    materialesPorNombre.set(
      "concrete-rough",
      () =>
        new THREE.MeshStandardMaterial({
          map: albedo,
          normalMap: normal,
          roughness: 1.0, // multiplicador: el mapa ya codifica la rugosidad
          roughnessMap: rugosidad,
        }),
    );

    // Set de acero oxidado para la carcasa de maquinaria (`steel-rough`, CC0
    // Poly Haven). Albedo sRGB; normal/roughness lineales. Mismo patrón de
    // fábrica por malla (comparte texturas entre instancias).
    const [oxido, oxidoNormal, oxidoRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/steel-rough/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/steel-rough/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/steel-rough/roughness.jpg"),
    ]);
    texturas.push(oxido, oxidoNormal, oxidoRugosidad);
    for (const textura of [oxido, oxidoNormal, oxidoRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    oxido.colorSpace = THREE.SRGBColorSpace;
    materialesPorNombre.set(
      "steel-rough",
      () =>
        new THREE.MeshStandardMaterial({
          map: oxido,
          metalness: 0.8,
          normalMap: oxidoNormal,
          roughness: 1.0,
          roughnessMap: oxidoRugosidad,
        }),
    );

    // Acero estructural desgastado (`metal-plate`, CC0 ambientCG
    // MetalPlates002): placas cepilladas con arañazos — la carcasa de
    // maquinaria, bridas y bastidores. El óxido intenso (steel-rough) queda
    // para los acentos narrativos (escape, fuga).
    const [placa, placaNormal, placaRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/metal-plate/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/metal-plate/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/metal-plate/roughness.jpg"),
    ]);
    texturas.push(placa, placaNormal, placaRugosidad);
    for (const textura of [placa, placaNormal, placaRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    placa.colorSpace = THREE.SRGBColorSpace;
    materialesPorNombre.set(
      "metal-plate",
      () =>
        new THREE.MeshStandardMaterial({
          map: placa,
          metalness: 0.85,
          normalMap: placaNormal,
          roughness: 1.0,
          roughnessMap: placaRugosidad,
        }),
    );
    // El marco metálico de `wall-door` (`steel-frame`, ADR-0003) y las guardas
    // amarillas (`safety-yellow`) cargan sus sets CC0 compartidos una sola vez.
    const [marco, marcoNormal, marcoRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/steel-frame/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/steel-frame/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/steel-frame/roughness.jpg"),
    ]);
    texturas.push(marco, marcoNormal, marcoRugosidad);
    for (const textura of [marco, marcoNormal, marcoRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    marco.colorSpace = THREE.SRGBColorSpace;
    materialesPorNombre.set(
      "steel-frame",
      () =>
        new THREE.MeshStandardMaterial({
          map: marco,
          metalness: 0.85,
          normalMap: marcoNormal,
          roughness: 1.0,
          roughnessMap: marcoRugosidad,
        }),
    );

    const [amarillo, amarilloNormal, amarilloRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/safety-yellow/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/safety-yellow/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/safety-yellow/roughness.jpg"),
    ]);
    texturas.push(amarillo, amarilloNormal, amarilloRugosidad);
    for (const textura of [amarillo, amarilloNormal, amarilloRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    amarillo.colorSpace = THREE.SRGBColorSpace;
    materialesPorNombre.set(
      "safety-yellow",
      () =>
        new THREE.MeshStandardMaterial({
          map: amarillo,
          metalness: 0.1,
          normalMap: amarilloNormal,
          roughness: 1.0,
          roughnessMap: amarilloRugosidad,
        }),
    );

    // Chapa pintada envejecida (`painted-steel`, CC0 ambientCG PaintedMetal012):
    // blanco desconchado con óxido. El COLOR del material del GLB (verde
    // generador, azul bomba, gris cuadro…) multiplica el albedo en
    // `reemplazar`, así cada máquina conserva su esmaltado y gana textura.
    const [pintura, pinturaNormal, pinturaRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/painted-steel/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/painted-steel/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/painted-steel/roughness.jpg"),
    ]);
    texturas.push(pintura, pinturaNormal, pinturaRugosidad);
    for (const textura of [pintura, pinturaNormal, pinturaRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    pintura.colorSpace = THREE.SRGBColorSpace;

    // Variante LIMPIA de la chapa pintada (`painted-clean`, CC0 ambientCG
    // Metal016): pintura entera con arañazos. La fábrica mezcla ambas en el
    // fragment shader con `factorDeterioro`: a 0 se ve recién pintada; a 1,
    // con desconchones y óxido. Mezcla suave, sin saltos al regenerar.
    const [pinturaLimpia, , pinturaLimpiaRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/painted-clean/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/painted-clean/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/painted-clean/roughness.jpg"),
    ]);
    texturas.push(pinturaLimpia, pinturaLimpiaRugosidad);
    for (const textura of [pinturaLimpia, pinturaLimpiaRugosidad]) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = renderer.capabilities.getMaxAnisotropy();
    }
    pinturaLimpia.colorSpace = THREE.SRGBColorSpace;
    materialesPorNombre.set("painted-steel", () => {
      const material = new THREE.MeshStandardMaterial({
        map: pintura,
        metalness: 0.05,
        normalMap: pinturaNormal,
        roughness: 1.0,
        roughnessMap: pinturaRugosidad,
      });
      material.onBeforeCompile = (shader) => {
        shader.uniforms.texturaLimpia = { value: pinturaLimpia };
        shader.uniforms.rugosidadLimpia = { value: pinturaLimpiaRugosidad };
        shader.uniforms.factorDeterioro = uniformeDeterioro;
        shader.fragmentShader = shader.fragmentShader
          .replace(
            "#include <map_pars_fragment>",
            "#include <map_pars_fragment>\nuniform sampler2D texturaLimpia;\nuniform sampler2D rugosidadLimpia;\nuniform float factorDeterioro;",
          )
          .replace(
            "#include <map_fragment>",
            `vec4 texDesgastada = texture2D(map, vMapUv);
             vec4 texLimpia = texture2D(texturaLimpia, vMapUv);
             diffuseColor *= mix(texLimpia, texDesgastada, factorDeterioro);`,
          )
          .replace(
            "#include <roughnessmap_fragment>",
            `float roughnessFactor = roughness;
             #ifdef USE_ROUGHNESSMAP
               vec4 texelRugosidad = texture2D(roughnessMap, vRoughnessMapUv);
               vec4 texelRugosidadLimpia = texture2D(rugosidadLimpia, vRoughnessMapUv);
               roughnessFactor *= mix(texelRugosidadLimpia.g, texelRugosidad.g, factorDeterioro);
             #endif`,
          );
      };
      material.customProgramCacheKey = () => "painted-steel-deterioro";
      return material;
    });
  } catch (error) {
    globalThis.dispatchEvent(
      new CustomEvent("umbra:materiales-precarios", {
        detail: `texturas no cargadas: ${error instanceof Error ? error.message : String(error)}`,
      }),
    );
    console.warn(
      `[SceneViewer] /textures/ no disponible (${error instanceof Error ? error.message : String(error)}); se conservan los materiales planos del GLB.`,
    );
  }

  // --- Fallback obligatorio (FRONTEND.md): primitiva equivalente por módulo
  // del catálogo, con el MISMO pivote (ADR-0003), si el .glb no está. ---
  const primitivas = {
    "corner-outer": () => {
      const geo = new THREE.BoxGeometry(0.2, 4, 0.2);
      geo.translate(0, 2, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x75716b }));
    },
    floor: () => {
      const geo = new THREE.BoxGeometry(4, 0.2, 4);
      geo.translate(0, -0.1, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x6f6b66 }));
    },
    // Instalaciones de servicio (Fase 6): primitivas de respaldo equivalentes
    // al pivote del GLB, por si el modelo no está disponible (FRONTEND.md).
    luz: () => {
      const geo = new THREE.BoxGeometry(1.2, 0.06, 0.18);
      return new THREE.Mesh(
        geo,
        new THREE.MeshStandardMaterial({
          color: 0xe8ecee,
          emissive: 0xe8ecee,
          emissiveIntensity: 0.6,
        }),
      );
    },
    "tuberia-codo": () => {
      const geo = new THREE.BoxGeometry(0.4, 0.12, 0.4);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x4e545c }));
    },
    "tuberia-codo-vertical": () => {
      const geo = new THREE.BoxGeometry(0.39, 0.39, 0.18);
      geo.translate(0.195, -0.105, 0); // pivote en la esquina de ejes del GLB
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x2f5d78 }));
    },
    "tuberia-recta": () => {
      const geo = new THREE.CylinderGeometry(0.06, 0.06, 2.0, 12);
      geo.rotateZ(Math.PI / 2);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x4e545c }));
    },
    "tuberia-vertical": () => {
      const geo = new THREE.CylinderGeometry(0.06, 0.06, 2.6, 12);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x4e545c }));
    },
    "wall-door": () => {
      const perfil = new THREE.Shape();
      perfil.moveTo(-2, 0);
      perfil.lineTo(2, 0);
      perfil.lineTo(2, 4);
      perfil.lineTo(-2, 4);
      perfil.closePath();
      const hueco = new THREE.Path();
      hueco.moveTo(-0.6, 0);
      hueco.lineTo(0.6, 0);
      hueco.lineTo(0.6, 2.2);
      hueco.lineTo(-0.6, 2.2);
      hueco.closePath();
      perfil.holes.push(hueco);
      const geo = new THREE.ExtrudeGeometry(perfil, { bevelEnabled: false, depth: 0.2 });
      geo.translate(0, 0, -0.1);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x75716b }));
    },
    "wall-straight": () => {
      const geo = new THREE.BoxGeometry(4, 4, 0.2);
      geo.translate(0, 2, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x75716b }));
    },
  };

  // --- Plano del motor: única fuente de lo que se ensambla aquí ---
  // El array de piezas hardcodeado desaparece: POST /api/world/generate dice
  // qué módulo, dónde, con qué giro, material y tinte. Regenerar = otro fetch
  // con la semilla del control; el renderer/cámara/luces NO se reinician.
  // Variante por NOMBRE del material del GLB (ADR-0005); col.material queda
  // reservado en el contrato hasta que existan sets alternativos. El tinte es
  // dato del plano: multiplicador RGB por instancia. Compartida por
  // colocaciones Y entidades (ambas traen el material desde el motor).
  const reemplazar = (m: Tres.Material, tinte?: [number, number, number]): Tres.Material => {
    const fabrica = materialesPorNombre.get(m.name);
    if (!fabrica) return m;
    // El esmalte del GLB sobrevive a la sustitución en la chapa pintada:
    // color × albedo texturizado = verde/azul/gris real por máquina. El resto
    // de sets (concreto, óxido) usan su albedo tal cual, como siempre.
    const colorBase = m instanceof THREE.MeshStandardMaterial ? m.color.clone() : undefined;
    m.dispose();
    const material = fabrica();
    if (tinte) {
      material.color.setRGB(tinte[0], tinte[1], tinte[2]);
    } else if (m.name === "painted-steel" && colorBase) {
      // El esmalte del GLB se autoró como color de pantalla; convertirlo de
      // lineal a sRGB antes del multiply conserva el verde/azul/gris real.
      material.color.copy(colorBase).convertLinearToSRGB();
    }
    // AO horneado (COLOR_0): el GLTFLoader marca vertexColors en el material
    // original; el nuevo material debe conservarlo o perdemos la suciedad de
    // las grietas — la mitad del realismo.
    if (m instanceof THREE.MeshStandardMaterial) {
      material.vertexColors = m.vertexColors;
    }
    return material;
  };

  const cargador = new GLTFLoader();
  const plantillasGLB = new Map<string, Promise<Tres.Group>>();
  const geometriasPlantilla = new Set<Tres.BufferGeometry>();
  const clonarPlantilla = async (url: string): Promise<Tres.Group> => {
    let promesa = plantillasGLB.get(url);
    if (!promesa) {
      promesa = cargador.loadAsync(url).then((gltf) => {
        gltf.scene.traverse((obj) => {
          if (obj instanceof THREE.Mesh) geometriasPlantilla.add(obj.geometry);
        });
        return gltf.scene;
      });
      plantillasGLB.set(url, promesa);
    }
    const base = await promesa;
    const clon = base.clone(true);
    clon.traverse((obj) => {
      if (!(obj instanceof THREE.Mesh)) return;
      obj.material = Array.isArray(obj.material)
        ? obj.material.map((m: Tres.Material) => m.clone())
        : obj.material.clone();
    });
    return clon;
  };
  let generacion = 0; // invalida cargas obsoletas si el usuario regenera rápido
  let grupoPlano: Tres.Group | null = null;
  let cronos: number[] = []; // timeouts del modo construir pendientes

  // --- Agua y pilotos (Fase 5): el visor ALMACENA la referencia visual, el
  // motor MANDA el valor. aguaMaterial compartida; un volumen por sala con la
  // base en y=0 para escalar la altura sin mover el fondo. ---
  const aguaMaterial = new THREE.MeshStandardMaterial({
    color: 0x2f6f8f,
    metalness: 0.05,
    opacity: 0.62,
    roughness: 0.12,
    transparent: true,
  });
  const aguas = new Map<string, Tres.Mesh>();
  const pilotos = new Map<string, Tres.MeshStandardMaterial[]>();
  const ALTURA_MAX_AGUA = 3.5; // deja rechufo bajo el techo de 4 m

  const liberarGrupo = (grupo: Tres.Group) => {
    // Materiales de instancia sí; las geometrías de plantilla y texturas NO
    // (compartidas entre salas y regeneraciones; se liberan al desmontar).
    // Las geometrías dinámicas (agua, primitivas de respaldo) sí se liberan.
    grupo.traverse((obj) => {
      if (obj instanceof THREE.Mesh) {
        if (!geometriasPlantilla.has(obj.geometry)) obj.geometry.dispose();
        const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach((m) => m.dispose());
      }
    });
  };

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
          numHabitaciones: numSalas.value,
          semilla: semilla.value,
        }),
        headers: { "Content-Type": "application/json" },
        method: "POST",
      });
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const plano = (await resp.json()) as {
        colocaciones: ColocacionPlano[];
        config?: { deterioro?: number; edad?: number; humedad?: number };
        entidades?: EntidadPlano[];
        habitaciones?: HabitacionPlano[];
      };
      const deterioroPlano = plano.config?.deterioro ?? 0.65;
      const edadPlano = plano.config?.edad ?? 0;
      const humedadPlano = plano.config?.humedad ?? 0;
      factorBase = Math.min(1, Math.max(0, 0.6 * deterioroPlano + 0.4 * (edadPlano / 100)));
      factorDeterioro = Math.min(1, Math.max(0, factorBase + 0.3 * humedadPlano));
      uniformeDeterioro.value = factorDeterioro;
      if (cancelled || mia !== generacion) return;

      // Objetivos de cámara derivados del plano (nada hardcodeado).
      salasVista.clear();
      entidadesVista.clear();
      const listaVistas: Vista[] = [
        { etiqueta: "vista: órbita", valor: "orbita" },
        { etiqueta: "vista: planta", valor: "planta" },
      ];
      let minX = Number.POSITIVE_INFINITY;
      let maxX = Number.NEGATIVE_INFINITY;
      let minZ = Number.POSITIVE_INFINITY;
      let maxZ = Number.NEGATIVE_INFINITY;
      for (const hab of plano.habitaciones ?? []) {
        const [x0, z0, w, d] = hab.bbox;
        salasVista.set(hab.id, {
          centroX: x0 + w / 2,
          centroZ: z0 + d / 2,
          radio: Math.max(w, d) / 2,
        });
        listaVistas.push({ etiqueta: `sala ${hab.id}`, valor: `sala:${hab.id}` });
        minX = Math.min(minX, x0);
        maxX = Math.max(maxX, x0 + w);
        minZ = Math.min(minZ, z0);
        maxZ = Math.max(maxZ, z0 + d);
      }
      for (const ent of plano.entidades ?? []) {
        entidadesVista.set(ent.id, { x: ent.posicion[0], y: ent.posicion[1], z: ent.posicion[2] });
        listaVistas.push({
          etiqueta: `entidad ${ent.id} · ${ent.tipo}`,
          valor: `entidad:${ent.id}`,
        });
      }
      limitesPlano = Number.isFinite(minX)
        ? {
            centroX: (minX + maxX) / 2,
            centroZ: (minZ + maxZ) / 2,
            radio: Math.max(maxX - minX, maxZ - minZ) / 2 + 1.5,
          }
        : null;
      vistas.value = listaVistas;
      // Regenerar NO recoloca la cámara: en órbita te quedas exactamente
      // donde estabas; si estabas en un preset, se re-aplica sobre el plano
      // nuevo (ids de sala estables; una entidad desaparecida deja la cámara
      // quieta en vez de saltar al encuadre por defecto).
      if (vistaActiva.value === "planta") {
        aplicarVista("planta");
      } else if (vistaActiva.value.startsWith("sala:")) {
        aplicarVista(vistaActiva.value);
      } else if (
        vistaActiva.value.startsWith("entidad:") &&
        entidadesVista.has(vistaActiva.value.slice(8))
      ) {
        aplicarVista(vistaActiva.value);
      }

      const grupo = new THREE.Group();
      await Promise.allSettled(
        plano.colocaciones.map(async (col) => {
          // Capa para el modo construir: 0 suelos · 1 muros · 2 puertas/postes · 3 máquinas
          const etapa = capaDeModulo(col.modulo);
          const colocar = (raiz: Tres.Object3D) => {
            raiz.position.set(col.posicion[0], col.posicion[1], col.posicion[2]);
            raiz.rotation.y = col.yaw;
            raiz.traverse((o) => {
              if (o instanceof THREE.Mesh) o.userData.etapa = etapa;
            });
            grupo.add(raiz);
            // Luz práctica cálida en cada luminaria: el emisivo del difusor
            // solo se ve; esta luz es la que moja el hormigón y crea sombra.
            if (col.modulo === "luz") {
              const practica = new THREE.PointLight(0xffd2a1, 10, 7, 2);
              practica.position.set(col.posicion[0], col.posicion[1] - 0.25, col.posicion[2]);
              grupo.add(practica);
            }
          };
          try {
            const escena = await clonarPlantilla(`/models/${col.modulo}.glb`);
            escena.traverse((obj) => {
              if (!(obj instanceof THREE.Mesh)) return;
              obj.material = Array.isArray(obj.material)
                ? obj.material.map((m) => reemplazar(m, col.tinte))
                : reemplazar(obj.material, col.tinte);
            });
            colocar(escena);
          } catch {
            const fabricaPrimitiva = primitivas[col.modulo as keyof typeof primitivas];
            if (!fabricaPrimitiva) {
              console.warn(`[SceneViewer] módulo sin fallback: ${col.modulo}`);
              return;
            }
            colocar(fabricaPrimitiva());
          }
        }),
      );

      // Entidades: primero su GLB real (generador, bomba, cuadro, depósito);
      // si el módulo no está todavía, caja placeholder pivada a la base.
      const cargarEntidad = async (ent: EntidadPlano): Promise<Tres.Object3D> => {
        try {
          const escena = await clonarPlantilla(`/models/${ent.tipo}.glb`);
          escena.traverse((obj) => {
            if (!(obj instanceof THREE.Mesh)) return;
            obj.material = Array.isArray(obj.material)
              ? obj.material.map((m) => reemplazar(m))
              : reemplazar(obj.material);
          });
          return escena;
        } catch {
          const caja = cajasPorTipoEntidad[ent.tipo] ?? {
            color: 0x8f96a3,
            tam: [0.6, 0.6, 0.6] as [number, number, number],
          };
          const geo = new THREE.BoxGeometry(caja.tam[0], caja.tam[1], caja.tam[2]);
          geo.translate(0, caja.tam[1] / 2, 0);
          return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: caja.color }));
        }
      };
      await Promise.allSettled(
        (plano.entidades ?? []).map(async (ent) => {
          const raiz = await cargarEntidad(ent);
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
        liberarGrupo(grupo); // llegó tarde: nada de ensuciar la escena actual
        return;
      }

      // --- Volúmenes de agua: uno por sala, geometría de la bbox, altura
      // controlada luego por el nivel del backend (aplicarMundo). Arrancan
      // invisibles: el GET del sondeo les dará su sitio real. ---
      for (const hab of plano.habitaciones ?? []) {
        const [x0, z0, w, d] = hab.bbox;
        const geo = new THREE.BoxGeometry(w - 0.05, 1, d - 0.05);
        geo.translate(0, 0.5, 0); // pivote en la base: escalar y = subir agua
        const agua = new THREE.Mesh(geo, aguaMaterial);
        agua.position.set(x0 + w / 2, 0.03, z0 + d / 2);
        agua.scale.y = 0.001;
        agua.visible = false;
        aguas.set(hab.id, agua);
        grupo.add(agua);
      }

      // --- Techo/estructura (capa visual): losa de UNA cara visible desde
      // dentro (desde arriba se culla y no tapa la vista de pájaro) + vigas
      // metálicas. En `planta` se oculta el grupo entero. Las UVs se escalan
      // a metros para que el hormigón tesela igual que muros y suelos. ---
      const techos = new THREE.Group();
      techos.name = "techos";
      const materialTecho =
        materialesPorNombre.get("concrete-rough")?.() ??
        new THREE.MeshStandardMaterial({ color: 0x626870, roughness: 0.95 });
      materialTecho.color.setHex(0x8c9299);
      materialTecho.side = THREE.FrontSide;
      for (const hab of plano.habitaciones ?? []) {
        const [x0, z0, w, d] = hab.bbox;
        const geo = new THREE.PlaneGeometry(w, d);
        const { uv } = geo.attributes;
        for (let i = 0; i < uv.count; i++) {
          uv.setXY(i, uv.getX(i) * w, uv.getY(i) * d); // 1 UV = 1 m (ADR-0003)
        }
        geo.rotateX(Math.PI / 2); // normal -Y: visible desde abajo
        const losa = new THREE.Mesh(geo, materialTecho);
        losa.position.set(x0 + w / 2, 4.0, z0 + d / 2);
        losa.userData.etapa = 1;
        techos.add(losa);
      }
      techos.visible = vistaActiva.value !== "planta";
      grupo.add(techos);
      grupoTechos = techos;

      if (grupoPlano) {
        scene.remove(grupoPlano);
        liberarGrupo(grupoPlano);
      }
      grupoPlano = grupo;
      scene.add(grupo);
      estadoPlano.value = "listo";
      // Mundo nuevo en el motor: que el lazo compartido lo lea ya, sin esperar
      // el próximo sondeo (y activará su reloj de tick si estaba parado).
      void activarMundo();
    } catch (error) {
      if (cancelled || mia !== generacion) return;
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
  llamarVista = aplicarVista;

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
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    if (plantaMediaAncho !== null) {
      const aspecto = w / h;
      camaraPlanta.left = -plantaMediaAncho;
      camaraPlanta.right = plantaMediaAncho;
      camaraPlanta.top = plantaMediaAncho / aspecto;
      camaraPlanta.bottom = -plantaMediaAncho / aspecto;
      camaraPlanta.updateProjectionMatrix();
    }
    renderer.setSize(w, h);
  };
  const resizeObserver = new ResizeObserver(resize);
  resizeObserver.observe(el);

  renderer.setAnimationLoop(() => {
    controlesActivos.update();
    renderer.render(scene, camaraActiva);
  });

  teardown = () => {
    cancelled = true;
    generacion++; // invalida cualquier carga en vuelo
    detenerMundo(); // el lazo compartido no sobrevive a un visor muerto
    for (const c of cronos) globalThis.clearTimeout(c);
    cronos = [];
    renderer.setAnimationLoop(null);
    controls.dispose();
    controlesPlanta.dispose();
    resizeObserver.disconnect();
    scene.traverse((obj) => {
      if (obj instanceof THREE.Mesh || obj instanceof THREE.GridHelper) {
        obj.geometry.dispose();
        const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach((m) => m.dispose());
      }
    });
    for (const p of plantillasGLB.values()) {
      void p
        .then((g) => {
          g.traverse((obj) => {
            if (obj instanceof THREE.Mesh) {
              obj.geometry.dispose();
              const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
              mats.forEach((m) => m.dispose());
            }
          });
        })
        .catch(() => {});
    }
    plantillasGLB.clear();
    geometriasPlantilla.clear();
    entorno?.dispose(); // textura PMREM del entorno IBL
    texturas.forEach((t) => t.dispose()); // compartidas: liberar una vez, al final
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
