<script setup lang="ts">
// Visor 3D de UMBRA (Fase 2, Paso 5) — habitación completa con módulos GLB y
// materiales texturizados por nombre.
// Reglas aplicadas (docs/FRONTEND.md): inicialización solo en cliente, un único
// renderer, dispose completo de recursos al desmontar y fallback a primitivas
// cuando un modelo no está disponible.
// `ref`, `onMounted`, `onBeforeUnmount` y `<SceneViewer />` llegan
// auto-importados por Nuxt — no se declaran a mano.
// `Tres` es solo de TIPOS (import type: cero runtime, seguro en SSR); los
// módulos reales de three se importan dinámicamente dentro de onMounted.
import type * as Tres from "three";

const container = ref<HTMLDivElement | null>(null);

let teardown: (() => void) | null = null;
let cancelled = false;

onMounted(async () => {
  const el = container.value;
  if (!el) return;

  // Importación dinámica: three no se evalúa ni se descarga en el servidor
  // (SSR); solo en el cliente al montar elvisor.
  const THREE = await import("three");
  const { OrbitControls } = await import("three/addons/controls/OrbitControls.js");
  const { GLTFLoader } = await import("three/addons/loaders/GLTFLoader.js");

  // El componente pudo desmontarse mientras se resolvían los módulos.
  if (cancelled || !el.isConnected) return;

  const renderer = new THREE.WebGLRenderer({ antialias: true });
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
  renderer.setSize(el.clientWidth, Math.max(el.clientHeight, 1));
  el.appendChild(renderer.domElement);

  const scene = new THREE.Scene();
  scene.background = new THREE.Color(0x0b0e12);

  const camera = new THREE.PerspectiveCamera(
    50,
    el.clientWidth / Math.max(el.clientHeight, 1),
    0.1,
    100,
  );
  camera.position.set(6.5, 4.2, 8.2);

  const controls = new OrbitControls(camera, renderer.domElement);
  controls.target.set(0, 1.4, 0);
  controls.enableDamping = true;
  controls.update();

  scene.add(new THREE.HemisphereLight(0xa8b6c8, 0x1c2129, 2.2));
  const keyLight = new THREE.DirectionalLight(0xffffff, 2.0);
  keyLight.position.set(3, 5, 2);
  scene.add(keyLight);

  // --- Materiales texturizados por nombre (Fase 2, Paso 5) ---
  // Los GLB viajan con materiales planos; sus NOMBRES (ADR-0003) son la chave:
  // si existe un set en /textures/<nombre>/, cada malla recibe un
  // MeshStandardMaterial con albedo + normal + roughness. El albedo es sRGB
  // (color percibido); normal y roughness son datos lineales. Si el set no
  // carga, se conservan los materiales planos del GLB — degradación clara,
  // nunca escena rota (FRONTEND.md). Cada malla recibe SU instancia del
  // material (compartiendo las texturas): es el desacoplamiento que el tinte
  // por instancia necesitará en el paso 6.
  const materialesPorNombre = new Map<string, () => Tres.MeshStandardMaterial>();
  try {
    const cargadorTexturas = new THREE.TextureLoader();
    const [albedo, normal, rugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/concrete-rough/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/concrete-rough/normal.jpg"),
      cargadorTexturas.loadAsync("/textures/concrete-rough/roughness.jpg"),
    ]);
    for (const textura of [albedo, normal, rugosidad]) {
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
  } catch (error) {
    // Degradación explícita (FRONTEND.md): el fallo se sabe en la superficie,
    // no solo en la consola — el visor anota el estado vía el indicador de
    // salud del motor en app.vue (el material plano del GLB sigue visible).
    globalThis.dispatchEvent(
      new CustomEvent("umbra:materiales-precarios", {
        detail: `texturas no cargadas: ${error instanceof Error ? error.message : String(error)}`,
      }),
    );
    console.warn(
      `[SceneViewer] /textures/ no disponible (${error instanceof Error ? error.message : String(error)}); se conservan los materiales planos del GLB.`,
    );
  }

  // --- Habitación de 4 × 4 m sobre la retícula, abierta a cámara ---
  // Un GLB por módulo, colocado solo con posición + giro yaw (ADR-0003): cero
  // escalas u offsets por pieza. Convención de ensamblaje sobre retícula (docs/
  // PROCEDURAL-GENERATION.md): el interior de la habitación queda enrasado a la
  // línea de retícula, el muro se apoya 0,2 m hacia fuera (cara interior sobre
  // el borde) y cada vértice exterior con muro recibe el poste `corner-outer`
  // (0,2 × 0,2 × 4 m). La cara abierta (+z, hacia la cámara) no lleva muro.
  // Fallback obligatorio (docs/FRONTEND.md): si un GLB no carga, una primitiva
  // de código equivalente (mismo pivote) ocupa su sitio.

  const primitivas = {
    "corner-outer": () => {
      // Poste de esquina exterior 0,2 × 0,2 × 4 m; pivote en su base.
      const geo = new THREE.BoxGeometry(0.2, 4, 0.2);
      geo.translate(0, 2, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x75716b }));
    },
    floor: () => {
      // Losa 4 × 4 × 0,2 m; pivote en el centro de su cara superior: top en
      // y=0 (nivel de suelo), losa colgando hasta y=-0,2 (ADR-0003).
      const geo = new THREE.BoxGeometry(4, 0.2, 4);
      geo.translate(0, -0.1, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x6f6b66 }));
    },
    "test-cube": () => {
      const geo = new THREE.BoxGeometry(1, 1, 1);
      geo.translate(0, 0.5, 0);
      return new THREE.Mesh(geo, new THREE.MeshStandardMaterial({ color: 0x8f96a3 }));
    },
    "wall-door": () => {
      // Pared 4 × 4 × 0,2 con hueco de puerta 1,2 × 2,2 m centrado (ADR-0003).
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

  // Tinte por instancia (Fase 2, Paso 6): multiplicador RGB sobre el material
  // texturizado de cada pieza — mismos mapas, aspecto distinto. Valores fijos
  // de demostración; en la Fase 3 los sorteará el PRNG del generador según el
  // deterioro/edad de la instalación (docs/PROCEDURAL-GENERATION.md).
  const piezas: {
    nombre: keyof typeof primitivas;
    posicion: [number, number, number];
    tinte?: [number, number, number];
    yaw: number;
  }[] = [
    { nombre: "floor", posicion: [0, 0, 0], yaw: 0 },
    {
      nombre: "wall-straight",
      posicion: [-2.1, 0, 0],
      tinte: [0.9, 0.87, 0.84],
      yaw: Math.PI / 2,
    },
    {
      nombre: "wall-straight",
      posicion: [2.1, 0, 0],
      tinte: [1.0, 1.04, 1.08],
      yaw: Math.PI / 2,
    },
    { nombre: "wall-door", posicion: [0, 0, -2.1], yaw: 0 },
    {
      nombre: "corner-outer",
      posicion: [-2.1, 0, -2.1],
      tinte: [0.88, 0.88, 0.88],
      yaw: 0,
    },
    {
      nombre: "corner-outer",
      posicion: [2.1, 0, -2.1],
      tinte: [1.06, 1.02, 0.98],
      yaw: 0,
    },
    { nombre: "test-cube", posicion: [-1, 0, 0], yaw: 0 },
  ];

  const cargador = new GLTFLoader();
  for (const pieza of piezas) {
    cargador.load(
      `/models/${pieza.nombre}.glb`,
      (gltf) => {
        // El componente pudo desmontarse mientras se descargaba el modelo.
        if (cancelled || !el.isConnected) return;
        // Swap por nombre: solo los materiales con set de texturas (p. ej.
        // "concrete-rough"); el resto (p. ej. "steel-frame") conserva el
        // material plano que venía en el GLB. El tinte de la pieza se aplica
        // al material cambiado: multiplicador RGB sobre el albedo.
        const reemplazar = (m: Tres.Material): Tres.Material => {
          const fabrica = materialesPorNombre.get(m.name);
          if (!fabrica) return m;
          m.dispose();
          const material = fabrica();
          if (pieza.tinte) {
            material.color.setRGB(pieza.tinte[0], pieza.tinte[1], pieza.tinte[2]);
          }
          return material;
        };
        gltf.scene.traverse((obj) => {
          if (!(obj instanceof THREE.Mesh)) return;
          obj.material = Array.isArray(obj.material)
            ? obj.material.map(reemplazar)
            : reemplazar(obj.material);
        });
        gltf.scene.position.set(pieza.posicion[0], pieza.posicion[1], pieza.posicion[2]);
        gltf.scene.rotation.y = pieza.yaw;
        scene.add(gltf.scene);
      },
      undefined,
      () => {
        if (cancelled || !el.isConnected) return;
        console.warn(
          `[SceneViewer] /models/${pieza.nombre}.glb no disponible; usando primitiva de código.`,
        );
        const primitiva = primitivas[pieza.nombre]();
        primitiva.position.set(pieza.posicion[0], pieza.posicion[1], pieza.posicion[2]);
        primitiva.rotation.y = pieza.yaw;
        scene.add(primitiva);
      },
    );
  }

  // Rejilla de referencia de escala: 10 m con celdas de 1 m (ADR-0003). Bajo el
  // canto de la losa (-0,25 < -0,2): a 1 mm de la cara superior del suelo las
  // líneas sangraban a través por precisión del depth buffer.
  const grid = new THREE.GridHelper(10, 10, 0x39424d, 0x252b33);
  grid.position.y = -0.25;
  scene.add(grid);

  const resize = () => {
    const w = el.clientWidth;
    const h = Math.max(el.clientHeight, 1);
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    renderer.setSize(w, h);
  };
  const resizeObserver = new ResizeObserver(resize);
  resizeObserver.observe(el);

  renderer.setAnimationLoop(() => {
    controls.update();
    renderer.render(scene, camera);
  });

  teardown = () => {
    renderer.setAnimationLoop(null);
    controls.dispose();
    resizeObserver.disconnect();
    scene.traverse((obj) => {
      if (obj instanceof THREE.Mesh || obj instanceof THREE.GridHelper) {
        obj.geometry.dispose();
        const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach((m) => {
          Object.values(m).forEach((value) => {
            if (value instanceof THREE.Texture) value.dispose();
          });
          m.dispose();
        });
      }
    });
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
  <div ref="container" class="scene-viewer" aria-label="Visor 3D de UMBRA" />
</template>

<style scoped>
.scene-viewer {
  position: absolute;
  inset: 0;
}
.scene-viewer canvas {
  display: block;
}
</style>
