---
name: be-service-params
description: >-
  Enforces struct-based parameters for exported methods in Go backend services
  (backend/internal/feature/**/service.go). Use when creating, editing, or
  reviewing a service method or any of its callers.
---

# Backend Service Params

Applies to `backend/internal/feature/**/service.go` and every caller: handlers,
tests, and other services.

---

## 1. Core rule

**Every exported method in `service.go` that takes params takes exactly one
params struct.** This applies to all exported methods — not just `List`. No
bare scalar arguments and no multiple positional arguments. A method that needs
no params stays parameterless.

The parameter is always named `params`, never `input`, `in`, or `args`.

```go
// ✅ CORRECT — every exported method follows the same shape
func (s *Service) List(params ListParams) ([]ProjectDTO, int64, error)
func (s *Service) Get(params GetParams) (*ProjectDTO, error)
func (s *Service) Create(params CreateParams) (*ProjectDTO, error)
func (s *Service) Update(params UpdateParams) (*ProjectDTO, error)
func (s *Service) Delete(params DeleteParams) error

// ❌ FORBIDDEN — scalar or positional params, or wrong parameter name
func (s *Service) List(q string, page, perPage int) ([]ProjectDTO, int64, error)
func (s *Service) Get(id uint) (*ProjectDTO, error)
func (s *Service) List(input ListParams) ([]ProjectDTO, int64, error)
```

The caller builds the struct; the service reads named fields from it.

Unexported helpers (`resolveSection`, `resolveCategory`, `calcQuantities`, …)
are exempt — they may keep plain scalar arguments.

---

## 2. Naming

Use `<MethodName>Params`, never `DTO`, `Input`, or `Args`.

| Method | Params struct |
| :--- | :--- |
| `List` | `ListParams` |
| `Get` | `GetParams` |
| `GetProjectRab` | `GetProjectRabParams` |

Fields use full descriptive names and mirror the repository's option struct
where the concept is the same:

- `Keyword` — never `Q` or `Query`
- `Page`, `PageSize` — never `PerPage`
- `ID` / `ProjectID` — never `Id`

Concrete examples for methods other than `List`:

```go
type GetParams struct {
	ID uint
}

type CreateParams struct {
	Body CreateProjectInput
}

type UpdateParams struct {
	ID   uint
	Body UpdateProjectInput
}

type DeleteParams struct {
	ID uint
}

type GetProjectRabParams struct {
	ProjectID uint
	Keyword   string
}
```

No JSON tags: these structs are service params, not serialized responses.

---

## 3. Where to define

- Feature-specific params structs are declared in `service.go`, **directly above
  the method that uses them** — not in `dto.go`. `dto.go` stays reserved for
  DTOs and request body inputs (`Create<X>Input`, `Update<X>Input`).
- Params reused by several features go in `backend/internal/crud` (the package
  that already owns the generic `Repository` contract). Example:
  `crud.PaginationParams`.

---

## 4. Optional params use one nullable unit

When a group of fields is optional, wrap them in a single pointer field. Never
use two independent pointers for one concept.

```go
// internal/crud/pagination.go
type PaginationParams struct {
	Page     int
	PageSize int
}

func (p PaginationParams) Normalize() PaginationParams {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 || p.PageSize > 100 {
		p.PageSize = 25
	}
	return p
}

// <feature>/service.go — directly above List
type ListParams struct {
	Keyword    string
	Pagination *crud.PaginationParams // nil = no pagination, return all rows
}
```

Repository layer must express "no pagination" explicitly (for example via
`ListOptions.Paginate`), not through a magic zero value. `Count` ignores
pagination fields.

---

## 5. HTTP request bodies

When a service method handles an HTTP request body (create, update, etc.), the
body struct goes **inside** the params struct as a `Body` field. The method
never takes the body as a separate argument.

```go
// <feature>/service.go — directly above Create
type CreateParams struct {
	ProjectID uint               // path param
	Body      CreateProjectInput // HTTP request body
}

func (s *Service) Create(params CreateParams) (*ProjectDTO, error) {
	input := params.Body
	// ...
}
```

Path IDs and query values are siblings of `Body` in the same params struct.
Keep the `<Method>Params` wrapper even when the body is the only input — do not
pass `CreateProjectInput` directly as the sole argument, so new inputs can be
added later without changing the signature.

---

## 6. Formatting

Struct literals are keyed, one field per line, each line ending with a comma.
Multi-line signatures are preferred whenever the parameter list is long.

```go
func (s *Service) List(params ListParams) ([]ProjectDTO, int64, error) {
	opts := ListOptions{
		Keyword: strings.TrimSpace(params.Keyword),
	}
	if params.Pagination != nil {
		p := params.Pagination.Normalize()
		opts.Paginate = true
		opts.Page = p.Page
		opts.PerPage = p.PageSize
	}
	// ...
}
```

```go
data, total, err := h.svc.List(ListParams{
	Keyword: keyword,
	Pagination: &crud.PaginationParams{
		Page:     page,
		PageSize: pageSize,
	},
})
```

Run `gofmt` on every touched Go file.

---

## 7. Callers and API contract

- The handler constructs the params struct and passes it to the service.
- HTTP query names map to fields: `keyword` → `Keyword`, `page` → `Page`,
  `page_size` → `PageSize`.
- When an HTTP query name changes, update the Swagger `@Param` annotation,
  regenerate `backend/docs`, run `npm run api` in `frontend/`, and update all
  generated-client call sites.
- Tests construct `ListParams{...}` instead of positional arguments.

---

## 8. Scope

This rule covers exported methods in `service.go`. Unexported helpers are
exempt. Repository option structs (`FindOptions`, `ListOptions`) are query
contracts and keep their own naming and shape.
