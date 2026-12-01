# CONTEXT: project vocabulary

Add a term the moment it is resolved. Use these words exactly in code, docs and UI. Replace the examples.

| Term | Meaning | Not to be confused with |
|---|---|---|
| Requirement (`REQ-###`) | One testable statement in `docs/requirements/`. `REQ-000` is reserved for platform plumbing (health check, config, logging) that has no user-facing requirement | Ticket, task |
| Mockup (`MK-###`) | An approved screen design in `docs/design/mockups/` | Wireframe sketch, screenshot of the finished app |
| Contract | `docs/api/openapi.yaml` | Go structs, TS types (both are generated or derived from it) |
| Module (backend) | A folder under `backend/internal/<name>` with its own handler, service, repository | Go package in general |
| Feature (frontend) | A folder under `frontend/src/lib/features/<name>` | A route |
| Migration | Versioned SQL file in `backend/db/migrations/` | Ad-hoc SQL run by hand |
| Delivery Gate | The antislop PASS/FAIL report | `make verify` (both are required) |

## Domain terms

| Term | Meaning | Not to be confused with |
|---|---|---|
| Session | A server-side row identified by a random id held in an HttpOnly cookie | JWT, access token |
| Identity | A (provider, subject) pair proving a user's sign-in, e.g. Google `sub` | User, account email |
| Principal | The authenticated user id and role passed to services | The HTTP request, the user row |
| Single-tenant | One organization's data per deployment; no `tenant_id` column | Multi-tenant (needs a new ADR and migration) |
