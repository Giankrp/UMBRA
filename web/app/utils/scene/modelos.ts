// Catálogo de primitivas de respaldo (docs/FRONTEND.md, ADR-0003) y caché de
// plantillas GLB compartidas entre salas y regeneraciones.
import type * as Tres from "three";
import type { ColocacionPlano, EntidadPlano, HabitacionPlano } from "~/composables/types";
import type { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { logger } from "~/utils/logger";

// Respaldo por tipo de entidad: esta caja solo aparece si el GLB falla;
// conserva el pivote de los módulos (base en y=0, ADR-0003).
const cajasPorTipoEntidad: Record<string, { tam: [number, number, number]; color: number }> = {
  bomba: { color: 0x46708a, tam: [0.6, 0.8, 0.6] },
  "cuadro-electrico": { color: 0x3f6b4f, tam: [0.8, 1.6, 0.4] },
  deposito: { color: 0x6b5d4f, tam: [1.0, 1.2, 1.0] },
  fuga: { color: 0x39657a, tam: [0.5, 1.1, 0.5] },
  generador: { color: 0x5d6673, tam: [1.2, 1.0, 0.8] },
};

// Capa de revelado para el modo construir por tipo de módulo.
export const capaDeModulo = (modulo: string): number => {
  if (modulo === "floor") return 0;
  if (modulo === "wall-straight") return 1;
  return 2; // puertas y postes: estructura de huecos
};

export const crearGestorModelos = (
  THREE: typeof Tres,
  cargador: GLTFLoader,
  reemplazar: (m: Tres.Material, tinte?: [number, number, number]) => Tres.Material,
) => {
  const primitivas: Record<string, () => Tres.Mesh> = {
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

  const cargarColocacion = async (col: ColocacionPlano): Promise<Tres.Object3D | null> => {
    try {
      const escena = await clonarPlantilla(`/models/${col.modulo}.glb`);
      escena.traverse((obj) => {
        if (!(obj instanceof THREE.Mesh)) return;
        obj.material = Array.isArray(obj.material)
          ? obj.material.map((m) => reemplazar(m, col.tinte))
          : reemplazar(obj.material, col.tinte);
      });
      return escena;
    } catch {
      const fabricaPrimitiva = primitivas[col.modulo];
      if (!fabricaPrimitiva) {
        logger.warn("módulo sin fallback", { modulo: col.modulo });
        return null;
      }
      return fabricaPrimitiva();
    }
  };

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

  // Crea volúmenes de agua (base en y=0) y losas de techo con UVs métricas por sala.
  // `aguaMaterial` se crea por plano (igual que `materialTecho`) para que
  // `liberarGrupo` pueda disponer todo el grupo saliente sin invalidar el nuevo.
  const agregarCapasHabitaciones = (
    grupo: Tres.Group,
    habitaciones: HabitacionPlano[],
    materialTecho: Tres.Material,
  ) => {
    const aguaMaterial = new THREE.MeshStandardMaterial({
      color: 0x2f6f8f,
      metalness: 0.05,
      opacity: 0.62,
      roughness: 0.12,
      transparent: true,
    });
    const aguas = new Map<string, Tres.Mesh>();
    const techos = new THREE.Group();
    techos.name = "techos";

    for (const hab of habitaciones) {
      const [x0, z0, w, d] = hab.bbox;
      const geoAgua = new THREE.BoxGeometry(w - 0.05, 1, d - 0.05);
      geoAgua.translate(0, 0.5, 0); // pivote en la base: escalar y = subir agua
      const agua = new THREE.Mesh(geoAgua, aguaMaterial);
      agua.position.set(x0 + w / 2, 0.03, z0 + d / 2);
      agua.scale.y = 0.001;
      agua.visible = false;
      aguas.set(hab.id, agua);
      grupo.add(agua);

      const geoTecho = new THREE.PlaneGeometry(w, d);
      const { uv } = geoTecho.attributes;
      for (let i = 0; i < uv.count; i++) {
        uv.setXY(i, uv.getX(i) * w, uv.getY(i) * d); // 1 UV = 1 m (ADR-0003)
      }
      geoTecho.rotateX(Math.PI / 2); // normal -Y: visible desde abajo
      const losa = new THREE.Mesh(geoTecho, materialTecho);
      losa.position.set(x0 + w / 2, 4.0, z0 + d / 2);
      losa.userData.etapa = 1;
      techos.add(losa);
    }

    grupo.add(techos);
    return { aguas, techos };
  };

  // Libera materiales de instancia y geometrías dinámicas (agua, primitivas),
  // conservando las geometrías de plantilla GLB para futuras regeneraciones.
  const liberarGrupo = (grupo: Tres.Group) => {
    grupo.traverse((obj) => {
      if (obj instanceof THREE.Mesh) {
        if (!geometriasPlantilla.has(obj.geometry)) obj.geometry.dispose();
        const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
        mats.forEach((m) => m.dispose());
      }
    });
  };

  const dispose = () => {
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
  };

  return {
    agregarCapasHabitaciones,
    cargarColocacion,
    cargarEntidad,
    dispose,
    liberarGrupo,
  };
};
