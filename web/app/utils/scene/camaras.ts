// Capa de cámaras y presets de vista sobre la misma escena (docs/FRONTEND.md):
// órbita perspectiva, planta ortográfica cenital, salas y entidades derivadas
// de las bboxes/posiciones del plano sin coordenadas hardcodeadas.
import type * as Tres from "three";
import type { PlanoGenerado, VistaCamara } from "~/composables/types";
import type { OrbitControls as OrbitControlsTipo } from "three/addons/controls/OrbitControls.js";

export const crearRigCamaras = (
  THREE: typeof Tres,
  OrbitControls: typeof OrbitControlsTipo,
  lienzo: { domElement: HTMLElement; el: HTMLElement },
) => {
  const { domElement, el } = lienzo;
  const camera = new THREE.PerspectiveCamera(
    50,
    Math.max(el.clientWidth, 1) / Math.max(el.clientHeight, 1),
    0.1,
    100,
  );
  camera.position.set(6.5, 4.2, 8.2);

  const controls = new OrbitControls(camera, domElement);
  controls.target.set(0, 1.4, 0);
  controls.enableDamping = true;
  controls.update();

  // Cámara ortográfica cenital (`planta`): misma escena, otro encuadre.
  const camaraPlanta = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 200);
  camaraPlanta.up.set(0, 0, -1); // norte del plano = arriba en pantalla
  const controlesPlanta = new OrbitControls(camaraPlanta, domElement);
  controlesPlanta.enableDamping = true;
  controlesPlanta.enableRotate = false; // cenital puro: solo pan y zoom
  controlesPlanta.enabled = false;

  let camaraActiva: Tres.Camera = camera;
  let controlesActivos: InstanceType<typeof OrbitControls> = controls;
  let plantaMediaAncho: number | null = null;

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

  const actualizarObjetivosPlano = (plano: PlanoGenerado, vistaActiva: string): VistaCamara[] => {
    salasVista.clear();
    entidadesVista.clear();
    const listaVistas: VistaCamara[] = [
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

    // Regenerar NO recoloca la cámara en órbita; re-aplica presets activos.
    if (vistaActiva === "planta") {
      aplicarVista("planta");
    } else if (vistaActiva.startsWith("sala:")) {
      aplicarVista(vistaActiva);
    } else if (vistaActiva.startsWith("entidad:") && entidadesVista.has(vistaActiva.slice(8))) {
      aplicarVista(vistaActiva);
    }

    return listaVistas;
  };

  const setGrupoTechos = (techos: Tres.Group, vistaActiva: string) => {
    techos.visible = vistaActiva !== "planta";
    grupoTechos = techos;
  };

  const resize = (w: number, h: number) => {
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
  };

  const render = (renderer: Tres.WebGLRenderer, scene: Tres.Scene) => {
    controlesActivos.update();
    renderer.render(scene, camaraActiva);
  };

  const dispose = () => {
    controls.dispose();
    controlesPlanta.dispose();
  };

  return {
    actualizarObjetivosPlano,
    aplicarVista,
    dispose,
    render,
    resize,
    setGrupoTechos,
  };
};
