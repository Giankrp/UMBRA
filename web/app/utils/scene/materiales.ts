// Materiales texturizados por nombre (docs/decisions/0005-*.md) y deterioro
// visual en shader (docs/FRONTEND.md). Solo importa tipos de three para no
// evaluar WebGL en SSR; recibe la instancia THREE cargada en cliente.
import type * as Tres from "three";

import { logger } from "~/utils/logger";

// Emisión del piloto según el estado que reporta el backend (la decisión de
// intensidad es visual del frontend; el ESTADO es del motor). Una máquina
// "encendida" sin corriente pierde el brillo: se ve la intención sin poder.
export const intensidadDeEstado = (estado: string, hayCorriente: boolean): number => {
  if (estado === "encendida" && hayCorriente) return 2.4;
  if (estado === "rota") return 1.5;
  if (estado === "encendida") return 0.8; // pedida pero sin red
  return 0.2;
};

export const crearBancoMateriales = async (
  THREE: typeof Tres,
  renderer: Tres.WebGLRenderer,
  uniformeDeterioro: { value: number },
) => {
  const materialesPorNombre = new Map<string, () => Tres.MeshStandardMaterial>();
  const texturas: Tres.Texture[] = [];
  const cargadorTexturas = new THREE.TextureLoader();
  const anisotropiaMax = renderer.capabilities.getMaxAnisotropy();

  const prepararTexturas = (lista: Tres.Texture[], albedo: Tres.Texture) => {
    texturas.push(...lista);
    for (const textura of lista) {
      textura.wrapS = THREE.RepeatWrapping;
      textura.wrapT = THREE.RepeatWrapping;
      textura.anisotropy = anisotropiaMax;
    }
    albedo.colorSpace = THREE.SRGBColorSpace; // normal y roughness quedan lineales
  };

  const cargarTrio = async (carpeta: string) => {
    const [albedo, normal, rugosidad] = await Promise.all([
      cargadorTexturas.loadAsync(`/textures/${carpeta}/albedo.jpg`),
      cargadorTexturas.loadAsync(`/textures/${carpeta}/normal.jpg`),
      cargadorTexturas.loadAsync(`/textures/${carpeta}/roughness.jpg`),
    ]);
    prepararTexturas([albedo, normal, rugosidad], albedo);
    return { albedo, normal, rugosidad };
  };

  try {
    const concreto = await cargarTrio("concrete-rough");
    materialesPorNombre.set(
      "concrete-rough",
      () =>
        new THREE.MeshStandardMaterial({
          map: concreto.albedo,
          normalMap: concreto.normal,
          roughness: 1.0, // multiplicador: el mapa ya codifica la rugosidad
          roughnessMap: concreto.rugosidad,
        }),
    );

    // Set de acero oxidado para acentos narrativos (`steel-rough`, CC0 Poly Haven).
    const oxido = await cargarTrio("steel-rough");
    materialesPorNombre.set(
      "steel-rough",
      () =>
        new THREE.MeshStandardMaterial({
          map: oxido.albedo,
          metalness: 0.8,
          normalMap: oxido.normal,
          roughness: 1.0,
          roughnessMap: oxido.rugosidad,
        }),
    );

    // Acero estructural desgastado (`metal-plate`, CC0 ambientCG MetalPlates002):
    // carcasa de maquinaria, bridas y bastidores.
    const placa = await cargarTrio("metal-plate");
    materialesPorNombre.set(
      "metal-plate",
      () =>
        new THREE.MeshStandardMaterial({
          map: placa.albedo,
          metalness: 0.85,
          normalMap: placa.normal,
          roughness: 1.0,
          roughnessMap: placa.rugosidad,
        }),
    );

    // Marco metálico de `wall-door` (`steel-frame`, ADR-0003) y guardas amarillas (`safety-yellow`).
    const marco = await cargarTrio("steel-frame");
    materialesPorNombre.set(
      "steel-frame",
      () =>
        new THREE.MeshStandardMaterial({
          map: marco.albedo,
          metalness: 0.85,
          normalMap: marco.normal,
          roughness: 1.0,
          roughnessMap: marco.rugosidad,
        }),
    );

    const amarillo = await cargarTrio("safety-yellow");
    materialesPorNombre.set(
      "safety-yellow",
      () =>
        new THREE.MeshStandardMaterial({
          map: amarillo.albedo,
          metalness: 0.1,
          normalMap: amarillo.normal,
          roughness: 1.0,
          roughnessMap: amarillo.rugosidad,
        }),
    );

    // Chapa pintada envejecida (`painted-steel`) mezclada en fragment shader
    // con su variante limpia (`painted-clean`) según `factorDeterioro`.
    const pintura = await cargarTrio("painted-steel");
    const [pinturaLimpia, pinturaLimpiaRugosidad] = await Promise.all([
      cargadorTexturas.loadAsync("/textures/painted-clean/albedo.jpg"),
      cargadorTexturas.loadAsync("/textures/painted-clean/roughness.jpg"),
    ]);
    prepararTexturas([pinturaLimpia, pinturaLimpiaRugosidad], pinturaLimpia);

    materialesPorNombre.set("painted-steel", () => {
      const material = new THREE.MeshStandardMaterial({
        map: pintura.albedo,
        metalness: 0.05,
        normalMap: pintura.normal,
        roughness: 1.0,
        roughnessMap: pintura.rugosidad,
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
    logger.warn("texturas no disponibles; se conservan los materiales planos del GLB", {
      error: error instanceof Error ? error.message : String(error),
    });
  }

  // Sustituye el material del GLB por su set PBR compartido conservando tinte,
  // esmaltado de chapa pintada y vertexColors (AO horneado en COLOR_0).
  const reemplazar = (m: Tres.Material, tinte?: [number, number, number]): Tres.Material => {
    const fabrica = materialesPorNombre.get(m.name);
    if (!fabrica) return m;
    const colorBase = m instanceof THREE.MeshStandardMaterial ? m.color.clone() : undefined;
    m.dispose();
    const material = fabrica();
    if (tinte) {
      material.color.setRGB(tinte[0], tinte[1], tinte[2]);
    } else if (m.name === "painted-steel" && colorBase) {
      material.color.copy(colorBase).convertLinearToSRGB();
    }
    if (m instanceof THREE.MeshStandardMaterial) {
      material.vertexColors = m.vertexColors;
    }
    return material;
  };

  const crearMaterialTecho = (): Tres.MeshStandardMaterial => {
    const materialTecho =
      materialesPorNombre.get("concrete-rough")?.() ??
      new THREE.MeshStandardMaterial({ color: 0x626870, roughness: 0.95 });
    materialTecho.color.setHex(0x8c9299);
    materialTecho.side = THREE.FrontSide;
    return materialTecho;
  };

  return {
    crearMaterialTecho,
    dispose: () => {
      texturas.forEach((t) => t.dispose());
    },
    reemplazar,
  };
};
