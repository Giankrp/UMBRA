// https://nuxt.com/docs/api/configuration/nuxt-config
// Misma-origen por diseño: el navegador solo conoce /api/... (URLs relativas,
// cero CORS). Nitro reenvía al motor con la MISMA regla en desarrollo y en
// producción — no hay configuración solo-de-desarrollo.
export default defineNuxtConfig({
  compatibilityDate: "2025-07-15",
  devtools: { enabled: true },
  routeRules: {
    // Reenvío 1:1. Nitro (runtime/internal/route-rules.mjs) con target `/**`
    // recorta el prefijo de la regla (_proxyStripBase) y re-ensambla el resto:
    // declarar `/api/**` en el target mantiene el path idéntico en ambos lados
    // (nada de reescrituras ocultas), para cualquier endpoint futuro.
    "/api/**": { proxy: "http://127.0.0.1:8080/api/**" },
  },
  vite: {
    build: {
      // Three.js se importa dinámicamente solo en cliente (SceneViewer.vue);
      // su núcleo WebGL supera el umbral por defecto de 500 kB aunque ya está
      // separado del bundle inicial (169 kB).
      chunkSizeWarningLimit: 800,
    },
  },
});
