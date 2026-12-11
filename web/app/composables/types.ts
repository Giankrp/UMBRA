// Tipos del mundo en vista (GET /api/world, docs/API.md): comparten visor y
// panel. El contrato vive en el backend — aquí solo la forma de leerlo.

export interface SalaVista {
  danios?: string[]; // opcional: daños estáticos de partida por sala
  deterioroInicial?: number; // opcional: un motor anterior a v0.3 no lo envía
  humedad?: number; // opcional: un motor anterior a v0.2 no la envía
  id: string;
  nivelAgua: number;
}

export interface MaquinaVista {
  desgaste?: number; // opcional: un motor anterior a v0.3 no lo envía
  estado: string;
  id: string;
  sala: string;
  tipo: string;
}

export interface AcontecimientoVista {
  codigo: string;
  maquina?: string;
  mensaje?: string;
  sala?: string;
  tiempo: number;
}

export interface MundoVista {
  acontecimientos: AcontecimientoVista[];
  corriente: boolean;
  maquinas: MaquinaVista[];
  salas: SalaVista[];
  tiempoSimulado: number;
}

// Tipos del plano generado (POST /api/world/generate, docs/API.md).
export interface ColocacionPlano {
  habitacion: string;
  material?: string;
  modulo: string;
  posicion: [number, number, number];
  tinte?: [number, number, number];
  yaw: number;
}

export interface EntidadPlano {
  habitacion: string;
  id: string;
  tipo: string;
  posicion: [number, number, number];
  yaw: number;
}

export interface HabitacionPlano {
  bbox: [number, number, number, number]; // [x0, z0, w, d] metros
  danios?: string[];
  deterioroInicial?: number;
  id: string;
  tipo: string;
}

export interface PlanoGenerado {
  colocaciones: ColocacionPlano[];
  config?: { deterioro?: number; edad?: number; humedad?: number };
  entidades?: EntidadPlano[];
  habitaciones?: HabitacionPlano[];
}

export interface VistaCamara {
  etiqueta: string;
  valor: string;
}
