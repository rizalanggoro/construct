---
name: be-request-response
description: >-
  Enforces per-handler request-body and response structs in Go backend
  features (backend/internal/feature/**/handler.go). These replace DTO types:
  <Method>Req in request.go, <Method>Res in response.go. Use when creating,
  editing, or reviewing a handler or its HTTP body/response.
---

# Backend Handler Req & Res

Applies to `backend/internal/feature/**/handler.go` and every handler method
in that package. This skill covers **only** the HTTP request body and the HTTP
response. Query and path values are handled by `be-service-params`.

---

## 1. Core rule

Every exported handler method gets its own request-body and response structs —
even when two methods would have identical shapes. Never reuse or alias another
method's struct to avoid duplication.

| Struct | Source | When to create |
| :--- | :--- | :--- |
| `<Method>Req` | HTTP request body fields sent by the frontend | only when the method reads a body |
| `<Method>Res` | JSON response | always |

`<Method>Req` holds the **flat fields of the JSON payload** — no `Body` wrapper,
no nested input struct. Query strings (`?keyword`, `?page`, `?page_size`) and
path IDs are not part of this skill.

These structs **replace DTO types**. Do not define `<X>DTO` or
`Create<X>Input` types for handler input/output — use `<Method>Req` and
`<Method>Res` instead. `dto.go` is removed; mapping from domain values to the
response shape belongs in `response.go` as helpers such as `toListRes`.
Services may return domain values or their own params structs; the handler maps
them into `<Method>Res` at the HTTP boundary.

```go
// ✅ CORRECT
func (h *Handler) Create(c fiber.Ctx) error  // CreateReq + CreateRes
func (h *Handler) List(c fiber.Ctx) error    // ListRes only (no body)
func (h *Handler) Me(c fiber.Ctx) error      // MeRes only

// ❌ FORBIDDEN
func (h *Handler) Create(c fiber.Ctx) error  // reuses other method's Req/Res
```

---

## 2. Naming

Use the **exact handler method name** as prefix:

| Handler method | Req | Res |
| :--- | :--- | :--- |
| `List` | — | `ListRes` |
| `Get` | — | `GetRes` |
| `Create` | `CreateReq` | `CreateRes` |
| `Update` | `UpdateReq` | `UpdateRes` |
| `GetProjectRab` | — | `GetProjectRabRes` |

Never `ListRequest`, `ListResponse`, `ListDTO`, or `ListInput`.

Names are scoped to the feature package: `project.CreateReq` and
`group.CreateReq` are distinct types and never collide. Do not use dot
imports — they collapse package scopes and would create real conflicts.

---

## 3. Where to define

- `<Method>Req` goes in `<feature>/request.go`.
- `<Method>Res` (and its `to<Method>Res` helpers) goes in `<feature>/response.go`.
- `handler.go` declares neither. There is no `dto.go` — DTO types are replaced by Req/Res.

Example layout:

```text
backend/internal/feature/project/
├── handler.go
├── request.go    # CreateReq, UpdateReq, ...
├── response.go   # ListRes, GetRes, CreateRes, toListRes, ...
├── service.go
└── repo.go
```

---

## 4. Fields

**Req** — the flat JSON fields the frontend sends, with JSON tags. Do not wrap
them in a `Body` field and do not put query/page/path fields here.

```go
type CreateReq struct {
	Name               string  `json:"name"`
	Section            string  `json:"section"`
	Plant              string  `json:"plant"`
	ImplementationPlan *string `json:"implementation_plan,omitempty"`
	Budget             string  `json:"budget"`
	Note               string  `json:"note"`
}

type UpdateReq struct {
	Name   *string `json:"name,omitempty"`
	Status *string `json:"status,omitempty"`
}
```

**Res** — JSON payload; tags allowed because this shapes the API response.
`Data` may be a single domain value or a list of domain values. Add any extra
fields the domain does not cover (count, total, …) directly on the response —
no generic `Meta` wrapper.

```go
type GetRes struct {
	Data Project `json:"data"` // single domain
}

type ListRes struct {
	Data  []Project `json:"data"`  // list of domain
	Total int64     `json:"total"` // extra field, not part of domain
	Count int       `json:"count"`
}

type DeleteRes struct {
	Message string `json:"message"`
}
```

One field per line with a trailing comma. Run `gofmt`.

---

## 5. Handler flow

1. Bind the body straight into `<Method>Req`.
2. Read query/path into the service params struct (see `be-service-params`).
3. Pass `Req` as the service body input — no separate DTO type — and call the service.
4. Wrap the service result into `<Method>Res` and return `c.JSON(res)`.

```go
func (h *Handler) Create(c fiber.Ctx) error {
	req := CreateReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	result, err := h.svc.Create(CreateParams{Body: req})
	if err != nil {
		return httperr.Internal(c, "Failed to create")
	}
	return c.JSON(toCreateRes(result))
}
```

Swagger `@Success` must reference the method's own response:
`// @Success 200 {object} CreateRes`. When a response type name changes,
regenerate `backend/docs` (swag) and the frontend API client (`npm run api`).

---

## 6. Scope

This rule covers exported handler methods in `handler.go`. Private helpers are
exempt. The generated API contract keeps the same JSON shape even though Go
now has one struct pair per method.
