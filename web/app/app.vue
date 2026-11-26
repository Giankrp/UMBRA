<script setup lang="ts">
import { logger } from "~/utils/logger";

// Estado del motor reflejado desde el límite real: GET /api/health.
// Regla de FRONTEND.md: la UI solo refleja el estado real y se degrada con
// un mensaje claro si el motor no responde — nada de estados inventados.
type EstadoMotor = "comprobando" | "conectado" | "no-disponible";
const estadoMotor = ref<EstadoMotor>("comprobando");
// Degradación en superficie (FRONTEND.md): si las texturas del visor no
// cargan, el material de fallback es visible pero conviene saberlo sin abrir
// la consola. El visor lo anota con un evento del DOM que aquí se muestra.
const avisoMateriales = ref<string | null>(null);

onMounted(async () => {
  globalThis.addEventListener("umbra:materiales-precarios", (event) => {
    avisoMateriales.value = String((event as CustomEvent).detail ?? "");
  });
  try {
    const resp = await fetch("/api/health", { signal: AbortSignal.timeout(2000) });
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    estadoMotor.value = "conectado";
    logger.debug("motor conectado");
  } catch (error) {
    estadoMotor.value = "no-disponible";
    logger.warn("motor no disponible", {
      error: error instanceof Error ? error.message : String(error),
    });
  }
});
</script>

<template>
  <div class="umbra-shell">
    <header class="umbra-bar">
      <span class="umbra-title">UMBRA</span>
      <span class="umbra-status" :data-estado="estadoMotor">
        <span class="umbra-dot" aria-hidden="true" />
        {{
          estadoMotor === "conectado"
            ? "motor conectado"
            : estadoMotor === "no-disponible"
              ? "motor no disponible"
              : "comprobando motor…"
        }}
      </span>
      <span v-if="avisoMateriales" class="umbra-aviso">visor: {{ avisoMateriales }}</span>
      <span class="umbra-hint">fase 6 · pulido y publicación</span>
    </header>
    <main class="umbra-main">
      <ClientOnly>
        <SceneViewer />
        <WorldPanel />
      </ClientOnly>
    </main>
  </div>
</template>

<style>
html,
body,
#__nuxt {
  margin: 0;
  height: 100%;
  background: #050909;
}
.umbra-shell {
  display: grid;
  grid-template-rows: auto 1fr;
  height: 100vh;
}
.umbra-bar {
  display: flex;
  align-items: baseline;
  gap: 0.75rem;
  padding: 0.6rem 1rem;
  background: #10141a;
  border-bottom: 1px solid #232a33;
  color: #d8dee7;
  font:
    600 0.95rem/1.2 system-ui,
    sans-serif;
  letter-spacing: 0.08em;
}
.umbra-status {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font:
    500 0.8rem/1.2 system-ui,
    sans-serif;
  color: #7d8794;
  letter-spacing: normal;
}
.umbra-dot {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 50%;
  background: #6b7480;
}
.umbra-status[data-estado="conectado"] .umbra-dot {
  background: #46c78a;
}
.umbra-status[data-estado="no-disponible"] .umbra-dot {
  background: #e06666;
}
.umbra-hint {
  font:
    400 0.8rem/1.2 system-ui,
    sans-serif;
  color: #7d8794;
  letter-spacing: normal;
}
.umbra-aviso {
  font:
    400 0.8rem/1.2 system-ui,
    sans-serif;
  color: #c7a346; /* ámbar: no es un error, es una degradación visible */
  letter-spacing: normal;
}
.umbra-main {
  position: relative;
  overflow: hidden;
}
</style>
