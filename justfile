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

# ---- Assets (Blender → GLB) ----

# assets-build [nombre] — genera los assets con Blender headless (o solo uno:
# p. ej. `just assets-build test-cube`): construye el .blend, exporta y verifica
# el .glb (ADR-0003) y lo entrega a web/public/models/.
assets-build name="all":
	#!/usr/bin/env bash
	set -euo pipefail
	# La selección usa interpolación de just ({{ name }}), NO argumentos
	# posicionales: las recetas con shebang de esta versión de just no
	# entregan los parámetros como $1 al script.
	name="{{ name }}"
	mkdir -p assets/models web/public/models
	for gen in assets/blender/gen_*.py; do
		asset="$(basename "$gen" .py)"
		asset="${asset#gen_}"
		if [[ "$name" != "all" && "$asset" != "$name" ]]; then
			continue
		fi
		echo "==> ${asset}"
		blender --background --python "$gen" -- "assets/blender/${asset}.blend" "assets/models/${asset}.glb"
		cp "assets/models/${asset}.glb" "web/public/models/${asset}.glb"
	done
