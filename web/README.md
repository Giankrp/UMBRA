# web — visor Nuxt/Vue/Three.js

Frontend de UMBRA. No contiene reglas de simulación ni generación: consume el
plano y el estado del motor Go por HTTP y los representa en Three.js.

## Requisitos

- Node.js 24 y **pnpm 12** (exclusivo; no uses npm/yarn/bun).
- Motor Go escuchando en `127.0.0.1:8080`.
- `just` para las recetas de la raíz del repositorio.

## Desarrollo

```bash
# desde la raíz del repo
just web-install
just engine-dev    # terminal 1
just web-dev       # terminal 2
```

Abre <http://localhost:3000>. Nitro reenvía `/api/**` al motor Go; no hay
`.env` ni base de datos.

## Checks

```bash
just web-lint
just web-fmt-check
just web-build
```

La configuración de lint y formato vive en `.oxlintrc.json` y `.oxfmtrc.json`.
Comandos y convenciones completas: [`docs/DEVELOPMENT.md`](../docs/DEVELOPMENT.md).
