---
name: be-routing
description: >-
  Moves HTTP route registration into each backend feature handler. Use when
  creating, editing, or reviewing routes in backend/internal/server/server.go
  or backend/internal/feature/**/handler.go.
---

# Backend Routing

Applies to `backend/internal/server/server.go` and
`backend/internal/feature/**/handler.go`.

---

## 1. Core rule

**A feature owns its routes. The server only wires features together.**

- Every feature handler has exactly one exported route registrar:
  `RegisterRoutes`.
- `server.go` creates handlers and shared middleware, then calls
  `RegisterRoutes` once per feature. It does **not** enumerate feature routes.
- Every HTTP method function in `handler.go` becomes private. Only
  `RegisterRoutes` may call it.
- The only routes that stay directly in `server.go` are the health checks.

`RegisterRoutes` is the single public entry point for HTTP wiring, alongside
the existing `NewHandler` constructor.

---

## 2. `RegisterRoutes` signature

Use this exact signature for every feature, including features that ignore one
of the middleware arguments:

```go
func (h *Handler) RegisterRoutes(
	api fiber.Router,
	authReq fiber.Handler,
	adminOnly fiber.Handler,
)
```

Rules:

- Pass the already-built middleware from `server.go`. Never rebuild auth or
  role middleware inside a handler.
- Never import the `server` package from a feature — that creates an import
  cycle. Pass plain `fiber.Router` / `fiber.Handler` values instead.
- Keep the argument order `api`, `authReq`, `adminOnly`.

---

## 3. Handler layout

```go
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers the feature's HTTP routes.
func (h *Handler) RegisterRoutes(
	api fiber.Router,
	authReq fiber.Handler,
	adminOnly fiber.Handler,
) {
	api.Get("/projects/:id/rab", authReq, h.getProjectRab)
	api.Post("/projects/:id/rab", authReq, adminOnly, h.create)
	api.Put("/rab-items/:id", authReq, adminOnly, h.update)
	api.Delete("/rab-items/:id", authReq, adminOnly, h.delete)
}

func (h *Handler) getProjectRab(c fiber.Ctx) error { ... }
func (h *Handler) create(c fiber.Ctx) error { ... }
func (h *Handler) update(c fiber.Ctx) error { ... }
func (h *Handler) delete(c fiber.Ctx) error { ... }
```

Rules:

- Place `RegisterRoutes` directly after `NewHandler`, before the private HTTP
  methods.
- Rename existing HTTP methods by lowercasing the first letter:
  `List` → `list`, `GetProjectRab` → `getProjectRab`,
  `GetSummary` → `getSummary`, `VolumeExcel` → `volumeExcel`.
- Keep swagger annotations (`@id`, `@Summary`, `@Router`, `@Success`, …) on the
  renamed method. Do not change `@id` — generated clients depend on it.
- Keep `<Method>Req` / `<Method>Res` types per `be-request-response`. Making
  the HTTP method private does not change the request/response contract.
- Do not add helper methods to the exported surface. Everything except
  `Handler`, `NewHandler`, and `RegisterRoutes` is private.

---

## 4. `server.go` wiring

```go
// Feature handlers (Repository -> Service -> Handler)
groupHandler := group.NewHandler(group.NewService(db, group.NewRepository()))
rabHandler := rab.NewHandler(rab.NewService(db, rab.NewRepository(), volumeRepo))
...

// Protected routes
authReq := utils.AuthMiddleware(parseToken)
adminOnly := utils.RequireRole(domain.RoleAdmin)

groupHandler.RegisterRoutes(api, authReq, adminOnly)
rabHandler.RegisterRoutes(api, authReq, adminOnly)
...
```

Rules:

- Build middleware once in `server.go` and pass the same values to every
  feature.
- Register features in the same order as the old route blocks so the generated
  spec stays stable.
- Preserve exact paths and middleware order when moving a route. For example,
  `api.Post("/groups", authReq, adminOnly, groupHandler.Create)` becomes
  `api.Post("/groups", authReq, adminOnly, h.create)` inside
  `group.RegisterRoutes`.
- Auth routes (`/auth/login`, `/auth/refresh`, `/auth/logout`) also move into
  the auth handler's `RegisterRoutes`; they simply ignore `authReq` and
  `adminOnly`.
- Do not leave commented-out route blocks behind in `server.go`.

---

## 5. Tests

- Tests live in the same package as the handler, so they may call the private
  methods directly: replace `handler.List` with `handler.list`, etc.
- Prefer testing through `RegisterRoutes` when the test cares about paths or
  middleware; otherwise call the private method.
- Update handler tests that assert status codes if route registration moved
  but the path or middleware order changed by mistake.

---

## 6. Verification

Run after migrating a feature:

```powershell
gofmt -w backend/internal/feature/<feature>/handler.go backend/internal/server/server.go
cd backend && go build ./... && go test ./...
```

Regenerate Swagger/frontend client only if a swagger annotation actually
changed. A pure method rename with unchanged `@id` needs no regeneration.

---

## 7. Boundaries

- Never define feature routes in `server.go`.
- Never export an HTTP method from `handler.go`.
- Never recreate middleware inside a feature handler.
- Does not commit, push, or change the API contract unless a path or `@id`
  changes.
