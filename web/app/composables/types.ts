// Tipos del mundo en vista (GET /api/world, docs/API.md): comparten visor y
// panel. El contrato vive en el backend — aquí solo la forma de leerlo.

export interface SalaVista {
  humedad?: number; // opcional: un motor anterior a v0.2 no la envía
  id: string;
  nivelAgua: number;
}

export interface MaquinaVista {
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
