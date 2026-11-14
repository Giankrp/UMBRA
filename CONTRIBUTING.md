# Contribuir a UMBRA

Gracias por querer contribuir. UMBRA es un MVP abierto: buscamos cambios pequeños, verificables y bien documentados, no reescrituras masivas.

## Antes de escribir código

- Lee [`AGENTS.md`](AGENTS.md) y el documento de dominio que corresponda:
  - arquitectura o límites → [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md);
  - generación, semilla o layout → [`docs/PROCEDURAL-GENERATION.md`](docs/PROCEDURAL-GENERATION.md);
  - reglas, ticks o estado → [`docs/SIMULATION.md`](docs/SIMULATION.md);
  - contrato HTTP → [`docs/API.md`](docs/API.md);
  - visor, cámara o materiales → [`docs/FRONTEND.md`](docs/FRONTEND.md);
  - Blender, GLB o texturas → [`docs/3D-ASSETS.md`](docs/3D-ASSETS.md).
- Para cambios grandes, abre primero un issue o un ADR. No mezcles un refactor amplio con una feature.
- Respeta el [código de conducta](CODE_OF_CONDUCT.md).

## Setup

El quick start está en el [README](README.md) y los comandos canónicos en [`docs/DEVELOPMENT.md`](docs/DEVELOPMENT.md).

Resumen:

```bash
just web-install
# terminal 1
just engine-dev
# terminal 2
just web-dev
```

Para `just check` necesitas `gofumpt` y `golangci-lint` (versiones en el README). Para assets, Blender 5.2.

## Flujo de trabajo

1. Abre un issue o comenta el existente; explica el problema y el alcance.
2. Crea una rama: `feat/...`, `fix/...`, `docs/...` o `assets/...`.
3. Haz commits pequeños, con una sola intención cada uno.
4. Añade o actualiza tests y documentación en el mismo cambio.
5. Abre un PR con contexto, capturas si es visual y los checks ejecutados.

## Reglas de arquitectura

- **Go es la autoridad** del mundo y de la simulación. El frontend no reimplementa reglas ni inventa estado ([ADR-0001](docs/decisions/0001-go-authoritative-simulation.md)).
- **La API es un contrato**: si cambias una forma JSON, actualiza [`docs/API.md`](docs/API.md), el handler, las vistas y los tests.
- **Determinismo**: misma configuración + semilla + versión + secuencia de pasos → mismo resultado. Nada de reloj de pared ni aleatoriedad sin semilla.
- **Decisiones durables** → ADR en [`docs/decisions/`](docs/decisions/README.md), no solo un comentario.
- **Assets**: el `.blend` es la fuente de verdad ([ADR-0007](docs/decisions/0007-blend-fuente-de-verdad-assets.md)). No revivas los `gen_*.py` archivados; usa `just assets-export`, `assets-verify` y `assets-bake-ao`.

## Calidad

Antes de pedir revisión:

```bash
just check
just web-build
just assets-verify all   # solo si tocaste assets
```

- Go: `gofumpt`, `go vet`, `golangci-lint` y tests.
- Web: `oxlint` y `oxfmt --check`.
- No debilites un test para hacer pasar el código; corrige el comportamiento o justifica el cambio.
- Si falla algo fuera de tu alcance, dilo en el PR; no lo arregles de pasada.

## Commits

- Mensajes imperativos y con alcance: `engine: ...`, `viewer: ...`, `assets: ...`, `docs: ...`.
- Explica el **por qué** en el cuerpo si el cambio no es obvio.
- No incluyas `node_modules`, `.output`, `.nuxt`, binarios de build ni secretos.
- No commitees el vídeo ni capturas pesadas; enlaza el vídeo y usa imágenes comprimidas en `docs/assets/`.

## Checklist de PR

- [ ] `just check` pasa.
- [ ] `just web-build` pasa.
- [ ] Hay tests para la lógica nueva o modificada.
- [ ] Documentación/ADR/API actualizados si cambia el contrato o el comportamiento.
- [ ] Assets verificados con `just assets-verify` si aplica.
- [ ] Capturas o clip para cambios visuales.
- [ ] Sin secretos, datos personales ni binarios generados.
- [ ] Acepto que la contribución se distribuye bajo la licencia MIT.

## Seguridad

No abras un issue público para vulnerabilidades. Sigue [`SECURITY.md`](SECURITY.md).

## Licencia

Al contribuir aceptas que tu aportación se publique bajo la licencia [MIT](LICENSE).
