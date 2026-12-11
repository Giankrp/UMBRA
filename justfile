# UMBRA — tareas de desarrollo (raíz)
#
# Ejecutar `just --list` para ver todas las recetas.
# Comandos documentados en docs/DEVELOPMENT.md.

# Muestra todas las recetas disponibles.
default:
	@just --list

# ---- Engine (Go) ----

# engine-fmt — formatea todo el código Go (gofmt).
[working-directory: 'engine']
engine-fmt:
	gofmt -w .

# engine-lint — formato verificado (gofumpt), go vet y golangci-lint.
[working-directory: 'engine']
engine-lint:
	test -z "$(gofumpt -l .)" || { echo 'gofumpt pendiente en:'; gofumpt -l .; exit 1; }
	go vet ./...
	golangci-lint run ./...

# engine-test — tests unitarios del motor.
[working-directory: 'engine']
engine-test:
	go test ./...

# engine-build — binario del motor en engine/bin/.
[working-directory: 'engine']
engine-build:
	mkdir -p bin
	go build -o bin/umbra ./cmd/umbra

# engine-dev — arranca el motor (placeholder real hasta el servidor HTTP de Fase 1).
[working-directory: 'engine']
engine-dev:
	go run ./cmd/umbra

# ---- Web (Nuxt) ----

# web-install — instala dependencias del frontend (una sola vez).
[working-directory: 'web']
web-install:
	pnpm install

# web-dev — servidor de desarrollo de Nuxt.
[working-directory: 'web']
web-dev:
	pnpm run dev

# web-build — build de producción de la web.
[working-directory: 'web']
web-build:
	pnpm run build

# web-lint — oxlint sobre el código del frontend.
[working-directory: 'web']
web-lint:
	pnpm run lint

# web-fmt — formatea el frontend (oxfmt, escribe en sitio).
[working-directory: 'web']
web-fmt:
	pnpm run fmt

# web-fmt-check — verificación de formato del frontend (no escribe).
[working-directory: 'web']
web-fmt-check:
	pnpm run fmt:check

# check — comprobaciones rápidas: formato+vet+tests del motor y lint+formato de la web.
check: engine-lint engine-test web-lint web-fmt-check

# demo — compila producción (motor + web) y arranca ambos en http://localhost:3000.
demo: engine-build web-build
	#!/usr/bin/env bash
	set -euo pipefail
	./engine/bin/umbra -addr 127.0.0.1:8080 &
	pid=$!
	trap 'kill "$pid" 2>/dev/null || true' EXIT INT TERM
	PORT=3000 node web/.output/server/index.mjs

# ---- Assets (Blender → GLB) ----

# assets-export [nombre|all] — exporta cada .blend a .glb, lo valida contra
# asset-contracts.json (ADR-0003/ADR-0007) y lo entrega a web/public/models/.
assets-export name="all":
	#!/usr/bin/env bash
	set -euo pipefail
	# La selección usa interpolación de just ({{ name }}), NO argumentos
	# posicionales: las recetas con shebang de esta versión de just no
	# entregan los parámetros como $1 al script.
	name="{{ name }}"
	if [[ "$name" != "all" && ! -f "assets/blender/${name}.blend" ]]; then
		echo "no existe assets/blender/${name}.blend" >&2
		exit 1
	fi
	mkdir -p assets/models web/public/models
	for blend in assets/blender/*.blend; do
		asset="$(basename "$blend" .blend)"
		if [[ "$name" != "all" && "$asset" != "$name" ]]; then
			continue
		fi
		echo "==> ${asset}"
		blender --background "$blend" --python assets/blender/export_glb.py -- "assets/models/${asset}.glb"
		cp "assets/models/${asset}.glb" "web/public/models/${asset}.glb"
	done

# assets-verify [nombre|all] — comprueba los .glb contra el contrato, sin exportar.
assets-verify name="all":
	blender --background --python assets/blender/verify_assets.py -- {{ name }}

# assets-bake-ao [nombre|all] — re-hornea AO en COLOR_0 de los .blend editados
# fuera del pipeline (GUI/MCP) y guarda el .blend; después hay que exportar.
assets-bake-ao name="all":
	#!/usr/bin/env bash
	set -euo pipefail
	name="{{ name }}"
	if [[ "$name" != "all" && ! -f "assets/blender/${name}.blend" ]]; then
		echo "no existe assets/blender/${name}.blend" >&2
		exit 1
	fi
	for blend in assets/blender/*.blend; do
		asset="$(basename "$blend" .blend)"
		if [[ "$name" != "all" && "$asset" != "$name" ]]; then
			continue
		fi
		echo "==> ${asset}"
		blender --background "$blend" --python assets/blender/bake_ao.py
	done
