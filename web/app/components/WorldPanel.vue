<script setup lang="ts">
// Panel de sistemas (Fase 5, paso 2): lista máquinas y acontecimientos reales
// del backend y permite encender/apagar (POST /api/entities/{id}/action). La
// UI solo refleja y actúa por HTTP — las reglas viven en Go (ADR-0001, y la
// norma estricta de FRONTEND.md: nada de estados inventados).
import type { MaquinaVista } from "~/composables/types";
import { useMundoCompartido } from "~/composables/useMundoCompartido";

const {
  acontecimientos,
  accion,
  accionando,
  alternarPausa,
  avanzarPaso,
  corriente,
  errorMundo,
  fugas,
  maquinas,
  pausado,
  reiniciar,
  salas,
  tiempoSimulado,
} = useMundoCompartido();

const abierto = ref(true);
const nombre = (id: string) => id.split("-")[1] ?? id;

// Solo las máquinas con acción definida en el contrato v0 (encender/apagar).
const accionables = computed(() =>
  maquinas.value.filter((m) => m.tipo === "bomba" || m.tipo === "generador"),
);

// La etiqueta del botón la decide el ESTADO del backend, nunca un estado local.
const puedeActuar = (m: MaquinaVista): boolean =>
  m.estado === "encendida" || m.estado === "apagada";

const etiquetaAccion = (m: MaquinaVista): string => {
  if (m.estado === "encendida") return "apagar";
  if (m.estado === "rota") return "rota";
  return "encender";
};

const pedirAccion = (m: MaquinaVista) => {
  void accion(m.id, m.estado === "encendida" ? "apagar" : "encender");
};

// El historial llega en orden cronológico (FIFO del motor); la lista técnica
// se lee más útil con lo más reciente arriba.
const recientes = computed(() => acontecimientos.value.toReversed());

const claseEvento = (codigo: string): string => {
  if (codigo === "maquina-averiada") return "ep-averia";
  if (codigo.startsWith("sala-")) return "ep-agua";
  return "ep-maq";
};
</script>

<template>
  <aside class="sys-panel">
    <header class="sys-head">
      <span class="sys-title">sistemas</span>
      <span
        :class="['sys-red', corriente ? 'con-red' : 'sin-red']"
        title="corriente del complejo (regla del motor)"
      >
        {{ corriente ? "⚡ red" : "sin red" }}
      </span>
      <span class="sys-reloj">t+{{ tiempoSimulado }} s</span>
      <button type="button" :aria-expanded="abierto" @click="abierto = !abierto">
        {{ abierto ? "—" : "+" }}
      </button>
    </header>
    <div v-show="abierto" class="sys-controles">
      <button
        type="button"
        :title="pausado ? 'reanudar simulación' : 'pausar simulación'"
        @click="alternarPausa"
      >
        {{ pausado ? "▶ reanudar" : "⏸ pausar" }}
      </button>
      <button
        type="button"
        title="avanzar 10 s simulados (solo en pausa)"
        :disabled="!pausado"
        @click="avanzarPaso"
      >
        ⏭ paso
      </button>
      <button
        type="button"
        title="reiniciar simulación sin regenerar el edificio"
        @click="reiniciar"
      >
        ↺ reiniciar
      </button>
      <span class="sys-modo" :data-pausa="pausado">
        {{ pausado ? "reloj en pausa" : "reloj en marcha" }}
      </span>
    </div>
    <div v-show="abierto" class="sys-body">
      <p v-if="errorMundo" class="sys-error">{{ errorMundo }}</p>
      <section>
        <h3>agua / humedad por sala</h3>
        <ul class="sys-salas">
          <li v-for="s in salas" :key="s.id" class="sys-sala-item">
            <div class="sys-sala-row">
              <span class="sys-id">{{ nombre(s.id) }}</span>
              <span class="sys-barra" role="presentation">
                <span class="sys-nivel" :style="{ width: `${Math.round(s.nivelAgua * 100)}%` }" />
              </span>
              <span class="sys-num">{{ Math.round(s.nivelAgua * 100) }}%</span>
              <span class="sys-hum" :title="`humedad ${Math.round((s.humedad ?? 0) * 100)}%`">
                h{{ Math.round((s.humedad ?? 0) * 100) }}%
              </span>
              <span
                class="sys-det"
                :title="`deterioro inicial ${Math.round((s.deterioroInicial ?? 0) * 100)}%`"
              >
                d{{ Math.round((s.deterioroInicial ?? 0) * 100) }}%
              </span>
            </div>
            <div v-if="s.danios && s.danios.length > 0" class="sys-danios">
              <span v-for="d in s.danios" :key="d" class="sys-chip">{{ d }}</span>
            </div>
          </li>
        </ul>
      </section>
      <section v-if="fugas.length > 0">
        <h3>fugas activas</h3>
        <ul class="sys-maq">
          <li v-for="f in fugas" :key="f.id">
            <span class="sys-id">{{ nombre(f.id) }}</span>
            <span class="sys-tipo">{{ f.tipo }}</span>
            <span class="sys-estado" data-estado="rota">riega {{ nombre(f.sala) }}</span>
          </li>
        </ul>
      </section>
      <section>
        <h3>máquinas</h3>
        <ul class="sys-maq">
          <li v-for="m in accionables" :key="m.id">
            <span class="sys-id">{{ nombre(m.id) }}</span>
            <span class="sys-tipo">{{ m.tipo }}</span>
            <span class="sys-desgaste" :title="`desgaste ${Math.round((m.desgaste ?? 0) * 100)}%`">
              d{{ Math.round((m.desgaste ?? 0) * 100) }}%
            </span>
            <span class="sys-estado" :data-estado="m.estado">{{ m.estado }}</span>
            <button
              type="button"
              :disabled="!puedeActuar(m) || Boolean(accionando[m.id])"
              :title="`sala ${m.sala}`"
              @click="pedirAccion(m)"
            >
              {{ accionando[m.id] ? "…" : etiquetaAccion(m) }}
            </button>
          </li>
          <li v-if="accionables.length === 0" class="sys-vacio">sin generadores ni bombas</li>
        </ul>
      </section>
      <section>
        <h3>acontecimientos</h3>
        <ol class="sys-events">
          <li v-for="(a, i) in recientes" :key="`${a.tiempo}-${a.codigo}-${i}`">
            <span class="sys-t">t+{{ a.tiempo }}</span>
            <span :class="['sys-ep', claseEvento(a.codigo)]">{{ a.codigo }}</span>
            <span class="sys-ref">
              {{
                [a.sala && nombre(a.sala), a.maquina && nombre(a.maquina)]
                  .filter(Boolean)
                  .join(" · ")
              }}
            </span>
          </li>
          <li v-if="recientes.length === 0" class="sys-vacio">nada registrado aún</li>
        </ol>
      </section>
    </div>
  </aside>
</template>

<style scoped>
.sys-panel {
  position: absolute;
  top: 0.6rem;
  right: 0.6rem;
  z-index: 5;
  width: 19.5rem;
  background: rgba(5, 9, 9, 0.78);
  border: 1px solid #232a33;
  border-radius: 0.5rem;
  color: #d8dee7;
  font:
    500 0.78rem/1.3 system-ui,
    sans-serif;
}
.sys-head {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.35rem 0.6rem;
}
.sys-head > * {
  flex-shrink: 0;
  white-space: nowrap;
}
.sys-title {
  letter-spacing: 0.08em;
  font-weight: 600;
}
.sys-reloj {
  margin-left: auto;
  color: #7d8794;
}
.sys-pausa {
  color: #c7a346;
  font-size: 0.7rem;
  letter-spacing: 0.05em;
}
.sys-red {
  font-family: ui-monospace, monospace;
  font-size: 0.7rem;
}
.sys-red.con-red {
  color: #46c78a;
}
.sys-red.sin-red {
  color: #e06666;
}
.sys-head button {
  padding: 0 0.45rem;
  background: #1b2430;
  border: 1px solid #2c3540;
  border-radius: 0.35rem;
  color: #d8dee7;
  cursor: pointer;
  font: inherit;
}
.sys-controles {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0 0.6rem 0.5rem;
}
.sys-controles button {
  padding: 0.15rem 0.5rem;
  background: #1b2430;
  border: 1px solid #2c3540;
  border-radius: 0.35rem;
  color: #d8dee7;
  font: inherit;
  cursor: pointer;
}
.sys-controles button:disabled {
  opacity: 0.5;
  cursor: default;
}
.sys-modo {
  margin-left: auto;
  color: #7d8794;
  font-size: 0.72rem;
}
.sys-modo[data-pausa="true"] {
  color: #c7a346;
}
.sys-body {
  display: grid;
  gap: 0.6rem;
  padding: 0 0.6rem 0.6rem;
  max-height: calc(100vh - 8rem);
  overflow-y: auto;
}
.sys-body h3 {
  margin: 0 0 0.3rem;
  font-size: 0.68rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  color: #7d8794;
  text-transform: uppercase;
}
.sys-body ul,
.sys-body ol {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 0.25rem;
}
.sys-sala-item {
  display: grid;
  gap: 0.15rem;
}
.sys-sala-row,
.sys-maq li {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}
.sys-danios {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
  padding-left: 2.05rem;
}
.sys-chip {
  padding: 0.04rem 0.35rem;
  background: #141a22;
  border: 1px solid #2c3540;
  border-radius: 0.25rem;
  color: #9a8f6a;
  font-size: 0.65rem;
}
.sys-id {
  font-family: ui-monospace, monospace;
  min-width: 1.6rem;
}
.sys-barra {
  flex: 1;
  height: 0.45rem;
  background: #10141a;
  border: 1px solid #2c3540;
  border-radius: 999px;
  overflow: hidden;
}
.sys-nivel {
  display: block;
  height: 100%;
  background: #2f6f8f; /* el mismo azul del agua en la escena */
}
.sys-num {
  min-width: 2.4rem;
  text-align: right;
  color: #9aa5b1;
}
.sys-hum {
  min-width: 2.3rem;
  text-align: right;
  color: #7fb0c4;
  font-size: 0.7rem;
}
.sys-det {
  min-width: 2.3rem;
  text-align: right;
  color: #9a8f6a;
  font-size: 0.7rem;
}
.sys-desgaste {
  min-width: 2.2rem;
  text-align: right;
  color: #c7a346;
  font-size: 0.7rem;
}
.sys-tipo {
  color: #9aa5b1;
}
.sys-estado {
  margin-left: auto;
}
.sys-estado[data-estado="encendida"] {
  color: #46c78a;
}
.sys-estado[data-estado="apagada"] {
  color: #7d8794;
}
.sys-estado[data-estado="rota"] {
  color: #e06666;
}
.sys-maq button {
  padding: 0.12rem 0.5rem;
  background: #1b2430;
  border: 1px solid #2c3540;
  border-radius: 0.35rem;
  color: #d8dee7;
  cursor: pointer;
  font: inherit;
}
.sys-maq button:disabled {
  opacity: 0.5;
  cursor: default;
}
.sys-events li {
  display: flex;
  gap: 0.45rem;
  align-items: baseline;
}
.sys-t {
  color: #7d8794;
  font-family: ui-monospace, monospace;
  min-width: 3.2rem;
}
.sys-ep {
  font-family: ui-monospace, monospace;
}
.ep-agua {
  color: #2f9fbf;
}
.ep-maq {
  color: #46c78a;
}
.ep-averia {
  color: #e06666;
}
.sys-ref {
  color: #9aa5b1;
  margin-left: auto;
}
.sys-vacio {
  color: #7d8794;
  font-style: italic;
}
.sys-error {
  margin: 0;
  padding: 0.3rem 0.5rem;
  background: rgba(224, 102, 102, 0.12);
  border: 1px solid #6b3030;
  border-radius: 0.35rem;
  color: #e06666;
}
</style>
