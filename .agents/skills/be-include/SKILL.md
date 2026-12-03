---
name: be-include
description: >-
  Adds optional related-data loading to backend list endpoints through the
  `?includes=...` query parameter. Use when creating or reviewing an endpoint
  that needs optional relations (for example a user's workspace), spanning
  handler, service, repository options, domain/model mapping, and the frontend
  client.
---

# Backend Includes

Applies to `backend/internal/feature/**/{handler,service,repo}.go`,
`backend/internal/domain/**`, `backend/internal/model/**`, and the generated
frontend client under `frontend/src/api/`.

---

## 1. Core rule

Optional relations are requested by the client with a **repeatable /
comma-separated** query parameter:

```text
GET /users?includes=workspace
GET /users?includes=workspace&includes=role
GET /users?includes=workspace,role
```

The array only exists at the HTTP/service boundary. The service translates it
into concrete repository options:

```text
handler ([]string)  ->  service (whitelist -> flags)  ->  repository ListOptions (bool flags)  ->  GORM Preload
```

Unknown names are ignored by the service. The repository never parses strings
and never sees the raw `includes` array. Never add a second repository interface
solely to load relations.

---

## 2. Handler

- Parse with `httpquery.ParseIncludes(c)` from
  `backend/internal/platform/httpquery`. Do **not** redefine a parser inside a
  feature handler, and do **not** put it in `backend/utils` (utils imports auth,
  which would create a cycle with user/workspace features).
- Declare the Swagger param:

```go
// @Param includes query []string false "Related data to include (e.g. workspace)" collectionFormat(multi)
```

- Pass it into the service params struct:

```go
func (h *Handler) listUsers(c fiber.Ctx) error {
	includes := httpquery.ParseIncludes(c)
	res, err := h.svc.ListUsers(ListUsersParams{Include: includes})
	// ...
}
```

`ParseIncludes` trims spaces, supports repeated keys and comma-separated
values, and removes duplicates.

---

## 3. Service

Follow `be-service-params`: one `<Method>Params` struct, field named `Include`
as `[]string`. The **service owns the whitelist** and maps names to concrete
`ListOptions` flags:

```go
type ListUsersParams struct {
	WorkspaceID *uint
	Include     []string
}

func (s *Service) ListUsers(params ListUsersParams) ([]domain.User, error) {
	opts := ListOptions{WorkspaceID: params.WorkspaceID}
	for _, name := range params.Include {
		switch name {
		case "workspace":
			opts.IncludeWorkspace = true
		}
	}
	return s.repo.List(s.db, opts)
}
```

Do not create a second service method just for the included relation. Do not
pass the raw array into the repository.

---

## 4. Repository

`backend/internal/crud/crud.go` is the **only** repository contract. A feature
repository keeps exactly:

```go
type Repository = crud.Repository[domain.User, FindOptions, ListOptions]
```

`ListOptions` is a repository-owned query contract, so it carries **specific
boolean flags**, not a string array:

```go
type ListOptions struct {
	WorkspaceID      *uint
	IncludeWorkspace bool
}
```

Inside `List`, opt into the relation with GORM `Preload` — no raw SQL joins, no
extra interfaces, no extra exported types or helper methods:

```go
func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.User, error) {
	var models []model.User
	query := db.Model(&model.User{}).Where("deleted_at IS NULL")
	if opts.WorkspaceID != nil {
		query = query.Where("workspace_id = ?", *opts.WorkspaceID)
	}
	if opts.IncludeWorkspace {
		query = query.Preload("Workspace")
	}
	if err := query.Order("id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.User, len(models))
	for i := range models {
		result[i] = *models[i].ToDomain()
		result[i].Workspace = models[i].Workspace.ToDomain()
	}
	return result, nil
}
```

Forbidden in `repo.go`:

- custom repository interfaces (`Store`, `RepositoryWith...`, …),
- query-result structs (`UserWithWorkspace`, …),
- package-level query helper functions,
- `Include []string` or string parsing in `ListOptions`/`repo.go`,
- hand-written `JOIN` strings.

---

## 5. Domain and model

Represent the relation as a real domain object, not a flattened name string.

```go
// domain/user.go
WorkspaceID *uint      `json:"workspace_id,omitempty"`
Workspace   *Workspace `json:"workspace,omitempty"`
```

```go
// model/user.go
WorkspaceID *uint      `gorm:"index"`
Workspace   *Workspace `gorm:"foreignKey:WorkspaceID;references:ID"`
```

`model.User.ToDomain()` must map the relation:

```go
u.Workspace = u.Workspace.ToDomain() // nil-safe
```

`FromUserDomain` does not need to set it; write paths use plain IDs.

---

## 6. One-to-many example

The same flow works when the included side is a collection, for example
`GET /workspaces?includes=users`.

**Domain and model** — a slice on the parent side:

```go
// domain/workspace.go
type Workspace struct {
	// ...scalar fields...
	Users []User `json:"users,omitempty"`
}

// model/workspace.go
type Workspace struct {
	// ...scalar fields...
	Users []User `gorm:"foreignKey:WorkspaceID;references:ID"`
}
```

**Repository options** stay concrete booleans:

```go
type ListOptions struct {
	IncludeUsers bool
}
```

**Service** maps the include name to that flag (same whitelist pattern):

```go
func (s *Service) ListWorkspaces(params ListWorkspacesParams) ([]domain.Workspace, error) {
	opts := ListOptions{}
	for _, name := range params.Include {
		switch name {
		case "users":
			opts.IncludeUsers = true
		}
	}
	return s.repo.List(s.db, opts)
}
```

**Repository** preloads the collection and maps every element:

```go
if opts.IncludeUsers {
	query = query.Preload("Users")
}
// ...
result[i] = *models[i].ToDomain()
result[i].Users = make([]domain.User, len(models[i].Users))
for j := range models[i].Users {
	result[i].Users[j] = *models[i].Users[j].ToDomain()
}
```

**Frontend**:

```tsx
const workspaces = useQuery({
  ...listWorkspacesOptions({ query: { includes: ["users"] } }),
});

{workspace.users?.map((u) => u.name).join(", ")}
```

Avoid requesting both directions on the same endpoint
(`?includes=workspace,users` from `/users`, or the reverse from `/workspaces`):
that produces recursive JSON. Pick one direction per endpoint.

---

## 7. Frontend

Regenerate with `npm run api:all` after any Swagger annotation change. Then
request the relation via generated query options and read the nested object:

```tsx
const users = useQuery({
  ...listUsersOptions({ query: { includes: ["workspace"] } }),
});

// render
{u.workspace?.name ?? "-"}
```

Do not reconstruct the relation from `authStore.workspaces` or another client
cache when the endpoint can return it.

---

## 8. Verification

```powershell
cd backend && gofmt -w ./internal && go build ./... && go test ./...
cd frontend && npm run api:all && npm run build
```
