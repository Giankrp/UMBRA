import { LogLevels, consola } from "consola";

// Logger único del visor: niveles y formato consistentes en cliente.
// En producción se silencian info/debug; warnings y errores siguen visibles.
export const logger = consola.withTag("umbra");
if (import.meta.env.PROD) logger.level = LogLevels.warn;
