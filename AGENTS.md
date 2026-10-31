# AGENTS.md

## 1. Project overview

UMBRA: procedural 3D environment generator + environmental simulator for abandoned industrial facilities. Go engine holds the authoritative simulation state; Nuxt/Vue/Three.js handles orchestration, layout, controls, and visualization. Goal: a small, functional, polished MVP — not a general-purpose game engine.

## 2. Documentation

Canonical docs live in `docs/`:

- [PROJECT.md](docs/PROJECT.md) — vision, MVP scope, non-goals, success criteria.
- [ARCHITECTURE.md](docs/ARCHITECTURE.md) — components, responsibilities, boundaries, tech stack, data flow, open decisions.
- [PROCEDURAL-GENERATION.md](docs/PROCEDURAL-GENERATION.md) — room graphs, seeded randomness, layout, validation.
- [SIMULATION.md](docs/SIMULATION.md) — world state, systems, time steps, determinism, events.
- [API.md](docs/API.md) — canonical HTTP contract (schemas, validation, errors).
- [FRONTEND.md](docs/FRONTEND.md) — Nuxt/Vue/Three.js conventions, rendering lifecycle, sync.
- [3D-ASSETS.md](docs/3D-ASSETS.md) — Blender conventions, GLB exports, pivots, integration.
- [ROADMAP.md](docs/ROADMAP.md) — phases, priorities, acceptance criteria.
- [DEVELOPMENT.md](docs/DEVELOPMENT.md) — run/build/test automation (`just`).
- [decisions/](docs/decisions/README.md) — architecture decision records (ADRs).

Rules:

1. Read this file and inspect the repository before any task.
2. Read only the docs relevant to the current task; consult more when a change crosses subsystem boundaries.
3. Read `ARCHITECTURE.md` before changing boundaries, `API.md` before changing contracts, and the domain doc before changing its behavior.
4. Update docs when implementation makes them stale. On conflict, determine which side is outdated — do not silently rewrite working code to match stale docs.
5. Never duplicate specifications across documents; link to the canonical one.

### Task → document quick map

| Task involves... | Read |
|---|---|
| Choosing work, scope, or priorities | `PROJECT.md`, `ROADMAP.md` |
| Running or writing build/dev/test commands | `DEVELOPMENT.md` |
| Boundaries, responsibilities, dependencies, persistence | `ARCHITECTURE.md` (+ ADRs for durable decisions) |
| API contract, frontend/backend communication | `API.md` (+ `FRONTEND.md` consumer view) |
| Generation, layout, seeds, config, invariants | `PROCEDURAL-GENERATION.md` |
| Simulation rules, time steps, events | `SIMULATION.md` |
| UI, viewer, rendering lifecycle, visual sync | `FRONTEND.md` |
| Modeling, GLB export, asset integration | `3D-ASSETS.md` |
| Making a durable decision | record ADR in `decisions/` and update affected docs in the same change |

Cross-subsystem tasks: read all affected domain docs plus `ARCHITECTURE.md`.

## 3. Engineering principles

- Smallest coherent increment; simple, explicit, maintainable solutions.
- No speculative abstractions, premature generalization, or unneeded dependencies (prefer the standard library).
- Validate external input at system boundaries; handle errors explicitly.
- Test important and regression-prone logic; keep conventions consistent with existing code.
- Never claim behavior works without verifying it.
- Preserve working functionality unless the task requires changing it.

## 4. Architecture boundaries

| Component | Responsibility |
|---|---|
| Go engine | World state, simulation rules, entity transitions, events (source of truth). |
| TypeScript/Nuxt/Vue | Orchestration, procedural layout/assembly (as assigned by ARCHITECTURE.md), UI, API communication. |
| Three.js | Rendering, camera, lighting, materials, visual state. |
| Blender | Authoring and preparation of reusable assets. |

- The engine must not depend on frontend code; the frontend must not reimplement simulation rules; the rendered scene is a view of the world, never its source of truth.
- Do not move procedural generation between Go and TypeScript without documenting the decision.

## 5. Scope control

Priority order: dev environment → frontend/backend connection → visible 3D scene → modular room(s) → deterministic generation → electricity/pumps/leaks/water simulation → visual sync → tests/documentation/demo.

Do not introduce without demonstrated need: microservices, Kubernetes, message brokers, multiplayer, a general engine, physically accurate fluids, plugin frameworks, complex persistence, a generic building editor. Optional features must never delay the MVP core; consult `PROJECT.md`/`ROADMAP.md` before expanding scope.

## 6. Pair-programming workflow

Inspect repo and relevant docs → state outcome + concise plan → smallest coherent change → run tests/lint/type-check/build → fix failures caused by the change → review the diff → update docs if contracts/behavior/setup changed → report (changes, verification, unresolved issues, next step).

- Small, unambiguous changes: proceed directly.
- Significant architecture/contract/multi-subsystem changes: explain trade-offs and clarify genuine ambiguity first.
- Never implement the entire roadmap in one task.

## 7. Testing and verification

- Go: `gofmt -w .`, `go vet ./...`, `go test ./...`.
- Frontend: scripts in `package.json` (lint, type check, tests, build).

Update tests when changing simulation, generation, validation, or API logic. Distinguish explicitly between checks that passed, failed, or were not run — and why.

## 8. API and data contracts

API schemas and cross-subsystem data structures are explicit contracts (`docs/API.md` is canonical). Before changing a contract: inspect affected producers/consumers, update docs, code, and tests, and keep error/invalid-input handling consistent. Never silently break frontend/backend compatibility.

## 9. Determinism (generation + simulation)

Same configuration + seed + generator version (+ same state and step sequence) must produce identical results. No uncontrolled randomness or order-dependent behavior. Generated layouts must satisfy documented invariants: valid room references, valid connections, reachability.

## 10. Assets and rendering

- Modular, lightweight, reusable assets; Blender sources → GLB for browser delivery.
- A model is not integrated until scale, orientation, materials, and loading are verified in the real viewer.
- Three.js must initialize client-side only (Nuxt SSR) and free resources when its component is destroyed.

## 11. Dependency and architecture decisions

Before a significant dependency or pattern, justify: the problem it solves, whether stdlib/existing deps suffice, maintenance cost, and MVP proportionality. Record durable decisions as concise ADRs in `docs/decisions/` (context, decision, alternatives, consequences) — not for every minor detail.

## 12. Initial development instruction

If the repository is empty or partially initialized:

1. Inspect available tooling and repository contents (never assume setup is incomplete without looking).
2. Set up minimal Go + Nuxt: Go health endpoint, Nuxt page verifying backend availability.
3. Document how to run both applications.
4. Run the available checks and report before starting procedural generation or simulation work.
