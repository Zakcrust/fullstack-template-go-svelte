# <PROJECT>

A project template for a Go API and a SvelteKit web app, built spec-first and designed to be driven by an AI coding agent. Requirements, mockups, database design, diagrams and the API contract are written down before the code, and the agent follows fixed workflows to produce them.

Agents read [`AGENTS.md`](AGENTS.md). This file is the guide for people.

## What you get

| Area | Choice |
|---|---|
| Backend | Go, standard `net/http`, PostgreSQL, `pgx` + `sqlc`, `goose` migrations |
| Frontend | SvelteKit, Svelte 5 (runes), TypeScript, Tailwind CSS v4 |
| API contract | OpenAPI 3.1 in `docs/api/openapi.yaml`, rendered with Stoplight Elements, linted with Spectral |
| Database docs | Mermaid ERD, data dictionary, DDL snapshot generated from migrations |
| Diagrams | Mermaid: C4 context and container, sequence and state templates |
| UI quality | [antislop](https://github.com/miqdadbadjuber/anti-slop) skills vendored in `.agents/skills/` (MIT) |
| Auth (starter) | Username/password and Google sign-in, server-side sessions, single-tenant. See `docs/adr/0002-auth-model.md` and `REQ-001` |

## Prerequisites

- Go 1.24 or newer
- Node.js 22 and npm
- Docker (for local PostgreSQL)
- `make`, `git`, `python3` (used by `make docs-serve`)

## Start a project

1. Copy this folder, then rename the placeholders:
   ```bash
   make init NAME=myapp
   ```
2. Install dependencies and tools, then start the database:
   ```bash
   make setup        # also creates .env from .env.example and enables git hooks
   make db-up
   make migrate-up
   ```
3. Run it:
   ```bash
   make dev          # API on :8080, web on :5173
   make docs-serve   # API reference on http://localhost:8081
   ```
4. Open your AI agent in this folder and tell it what you want to build. It reads `AGENTS.md` and starts with the design interview (see below).

`make help` lists every target.

## How work flows

```
mockup (only if a screen has no approved mockup)
   ↓
01-spec → 02-backend → 03-frontend → 04-verify
```

Each step is a file in `.agents/workflows/`. Ask the agent to "run the spec workflow" and so on, or let it pick the next step.

| Step | You get |
|---|---|
| `mockup` | `DESIGN.md` (visual direction) and approved HTML mockups `MK-###` in `docs/design/mockups/` |
| `01-spec` | A requirement `REQ-###` in `docs/requirements/` with acceptance criteria and mockup references |
| `02-backend` | ERD, migration, DDL snapshot, data dictionary, diagrams, OpenAPI changes, then Go code and tests |
| `03-frontend` | Svelte code built from the mockup and the generated API types, with tests |
| `04-verify` | `make verify` output, traceability check, screenshots, antislop report |

Backend and frontend can run in parallel once `openapi.yaml` is merged. The agent stops for your approval on requirements, mockups, and any hard-to-reverse decision.

### First thing to do on a real project

`DESIGN.md` is empty on purpose (`STATUS: TEMPLATE`). Before any UI work the agent will ask you for the product, audience, three tone words, references and brand constraints, then write `DESIGN.md`. It will not choose a style for you. Give it any logo, colors or fonts you must keep.

Then decide about the starter auth requirement: keep `REQ-001` and `docs/design/mockups/_briefs/auth.md`, adapt them, or delete them.

## Repository layout

```
AGENTS.md                 router for agents: rules, commands, index
DESIGN.md                 visual direction (template until a project starts)
CONTEXT.md                project vocabulary
.agents/
  docs/                   topic docs: stack, architecture, backend, frontend, docs standards, workflow, extending
  workflows/              mockup, 01-spec, 02-backend, 03-frontend, 04-verify
  skills/                 antislop skills
backend/                  Go API: cmd/, internal/<module>/, db/migrations, db/queries
frontend/                 SvelteKit: routes/, lib/features/<name>, lib/shared, lib/api
docs/
  requirements/           REQ-###
  design/mockups/         MK-### and INDEX.md
  database/               erd.md, data-dictionary.md, schema.sql (generated)
  diagrams/               c4, sequence, state
  api/                    openapi.yaml, index.html (Stoplight Elements)
  adr/                    architecture decision records
scripts/  Makefile  docker-compose.yml  .env.example
```

## Commands

| Command | Does |
|---|---|
| `make setup` | Install Go and npm dependencies, goose, sqlc, golangci-lint, git hooks |
| `make dev` | Run API and web together |
| `make db-up` / `db-down` | Start or stop PostgreSQL |
| `make migrate-up` / `migrate-down` | Apply or roll back migrations |
| `make migrate-new NAME=add_orders` | Create a migration |
| `make gen` | Generate sqlc code and the TypeScript API types from `openapi.yaml` |
| `make db-ddl` | Dump the schema to `docs/database/schema.sql` |
| `make docs-lint` | Lint `openapi.yaml` with Spectral |
| `make docs-serve` | Serve the API reference at :8081 |
| `make mockups-index` | Rebuild `docs/design/mockups/INDEX.md` |
| `make skills-update` | Refresh the vendored antislop skills |
| `make prod-build` / `prod-migrate` / `prod-up` | Build, migrate and start the UAT/production container (see below) |
| `make verify` | Generated-code check, lint, tests, API lint, schema drift check |

## Rules the agent follows

The full list is in `AGENTS.md`. In short:

- No feature code without a requirement, and no screen without an approved mockup.
- `openapi.yaml` changes first, then code. The generated `schema.d.ts` is never edited by hand.
- Database changes only through migrations, with the ERD and data dictionary updated in the same change.
- Backend layers: handler → service → repository. Frontend layers: routes → features → shared.
- Nothing is invented. Unknowns are marked `TBD-critical`, `TBD-important` or `TBD-optional` and raised with you.
- "Done" means `make verify` output is shown, not claimed.

These are defaults. You can change any of them: tell the agent, and it will edit the rule and record an ADR when the change is hard to reverse. `.agents/docs/extending.md` lists what is already flexible and what the template does not cover yet (realtime, background jobs, uploads, i18n, multi-tenant, other databases).

## Configuration

Copy `.env.example` to `.env` (done by `make setup`). Only variable names are committed. The Google sign-in and first-admin variables are empty by default:

| Variable | Purpose |
|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` | Google sign-in. Left empty, the Google option stays off. |
| `ADMIN_USERNAME`, `ADMIN_PASSWORD` | Seeds the first admin at startup if that user does not exist. Remove the password after first start. |

The backend does not read the auth variables until `REQ-001` is implemented.

## Deploying to UAT or production

Local development is unchanged. For UAT or production, run the backend as a container with `docker-compose.prod.yml`:

```bash
cp .env.prod.example .env.prod      # use .env.uat for UAT; both are git-ignored
# fill in DATABASE_URL, API_IMAGE, API_TAG, ...
make prod-build ENV_FILE=.env.prod
make prod-migrate ENV_FILE=.env.prod
make prod-up ENV_FILE=.env.prod     # WITH_DB=1 adds a bundled, unpublished PostgreSQL
                                    # WITH_WEB=1 (build and up) adds the SvelteKit container
```

The images are distroless, non-root and read-only, with health checks, and they listen on `127.0.0.1` (`API_PORT`, `WEB_PORT`) so a reverse proxy can sit in front. Migrations ship in their own image. Full guide, release order and the list of things not covered yet: `.agents/docs/deployment.md`.

## Viewing the API reference

`make docs-serve` serves `docs/api/` and renders `openapi.yaml` with Stoplight Elements. The page loads the Elements script from unpkg, so it needs internet access.

## Changing the template

- Different CSS, database, router or tenancy model: see `.agents/docs/extending.md` and `docs/adr/`.
- Update antislop: `make skills-update`, then review the diff.
- Keep `AGENTS.md` short. Put detail in `.agents/docs/`.

## Known gaps

- The Go code passes `go vet` and `go test` (run in a Go 1.24 container) and the production container was run end to end with a bundled database. The dev flow (`make setup`, host-run migrations, `golangci-lint`, a full `make verify`) has not been run. Run `make setup && make db-up && make migrate-up && make verify` once and fix anything that fails.
- Go library choices for auth (argon2id, OIDC client, rate limiter) are not made yet.

## Licenses

The antislop skills in `.agents/skills/` are MIT licensed (`.agents/skills/ANTISLOP-LICENSE`). Add your own license for the rest.
