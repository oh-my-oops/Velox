# Velox Backend Development Rules (Go)

> Living document — updated as patterns evolve. For project overview and build commands, see [CLAUDE.md](../CLAUDE.md). See also: [webapp rules](development-rules-webapp.md), [mobile rules](development-rules-mobile.md).

---

## General Rules

### File Size
- Max ~500 lines per file. Split by logical concern when approaching limit.
- **Exception:** migration registry, generated code.

### Naming
- Code comments and variable names in **English**.
- Plan/spec files may contain **Vietnamese**.
- Commit messages in **English**, prefixed: `Add(scope)`, `Fix(scope)`, `Enhance(scope)`, `Refactor(scope)`, `Chore:`.

### No Premature Abstractions
- Don't create helpers/wrappers for one-time operations.
- Three similar lines > one premature abstraction.
- Only abstract when the pattern repeats 3+ times.

---

## Layer Architecture

```
Handler → Service → Repository → Model
   ↓          ↓          ↓
 HTTP      Logic       SQL       Structs
```

| Layer | Responsibility | Imports Allowed |
|-------|---------------|-----------------|
| **Handler** | Parse request → call service → respond JSON | `service`, `model`, `repository` (for types only), `apperror/*` |
| **Service** | Business logic, orchestration | `repository`, `model`, `pkg/*`, `apperror/*` |
| **Repository** | Pure SQL queries, one per table/aggregate | `model`, `database/sql` |
| **Model** | Plain structs with `json` tags | Nothing from `internal/` |

### Handler Rules
- **No `database/sql` imports.** Never use `sql.ErrNoRows` in handlers.
- Use `repository.ErrNotFound` or `service.ErrNotFound` for not-found checks.
- No business logic — only parse → call → respond.
- Standalone functions (like `Health`, `FSBrowse`) are OK for stateless endpoints.

### Repository Rules
- Wrap `sql.ErrNoRows` → `repository.ErrNotFound` in `GetByID`-style methods.
- One repo per table/aggregate. One file per repo.
- Use `DBTX` interface for transaction support (`WithTx` pattern).
- `RowsAffected` check + `ErrNotFound` on update/delete operations.

### Service Rules
- Wrap repo errors into `service.ErrNotFound` where appropriate.
- Use `context.Context` as first parameter.
- `Set*` methods for optional dependencies (notification, transcoder, etc.).

---

## File Organization (Split Pattern)

When a file exceeds ~500 lines, split by concern into multiple files in the **same package**:

```
# Repository example:
repository/
  media.go           # MediaRepo: struct, constructor, CRUD
  media_query.go     # MediaRepo: List, Search, ListFiltered
  media_file.go      # MediaFileRepo: struct, constructor, CRUD
  media_browse.go    # MediaFileRepo: BrowseFolders + types

# Service example:
service/
  pretranscode.go           # struct, constructor, scheduler loop
  pretranscode_worker.go    # job processing, FFmpeg encoding
  pretranscode_admin.go     # enqueue, status, cleanup, profiles

# Transcoder example:
transcoder/
  transcoder.go             # struct, slots, paths, cleanup
  transcoder_hls.go         # HLS generation
  transcoder_abr.go         # ABR variant generation
  transcoder_encoding.go    # HW accel, video encoding args
```

**Rules for splitting:**
- Struct definition + constructor stay in the main file.
- Shared state (mutex, atomic, constants) stays in the main file.
- Split files use receiver methods — same struct, different file.
- Each file gets only the imports it needs.
- `go build ./...` + `go vet ./...` after every split.

---

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`).
- Error handling: always check errors, wrap with context (`fmt.Errorf("doing X: %w", err)`).
- Use `context.Context` as first parameter in service/repository methods.
- Name receivers with 1-2 letter abbreviations (`func (s *MediaService)`, `func (r *MediaRepo)`).
- Package names: singular, lowercase (`handler`, `service`, `repository`, `model`).
- No `utils` or `helpers` packages. Put functions where they belong.

### Error Handling
- Always wrap errors with context: `fmt.Errorf("doing X: %w", err)`.
- Check `RowsAffected` for update/delete, return `ErrNotFound` if 0.
- Never swallow errors silently (except intentional fire-and-forget with `_ =`).

---

## API Responses & Error Codes

Port of go-boilerplate's `docs/development-rules/09-error-handling.md` and `internal/common/response`. Field names inside `data` stay snake_case; the envelope keys are camelCase, as in the boilerplate.

### Success: `{"data": ..., "statusCode": 200}`
- `respondJSON(w, status, data)`. `statusCode` repeats the HTTP status. `204` has no body. A nil slice goes out as `[]`.
- Acknowledgements go inside `data`: `{"data": {"message": "..."}, "statusCode": 200}`.
- A list cut into pages adds `"pagination": {"page", "pageSize", "totalPages", "total"}`:
  ```go
  limit, offset := pageRequest(r, 50, 100)   // default 50, max 100 (0: none); page+pageSize, or the old limit+offset
  items, total, err := h.svc.List(ctx, filter)  // total: COUNT(*) with the same filter
  respondPage(w, items, limit, offset, total)   // limit = the size actually used, after clamping
  ```
  Keep each endpoint's default and maximum page size; old apps still send `limit`/`offset`.
- Not wrapped (raw bytes or a fixed contract): media streams, HLS, images, subtitle files, trickplay, WebSocket, `/api/health`, `/api/app-versions/latest`.

### Errors: `{"error": "...", "errorCode": "MODULE:NNNNN", "statusCode": 404, "errorTrace": [...]}`
- Send every error with `respondErr(w, r, err)` (`internal/apperror`'s `Write`; middleware calls `apperror.Write` directly).
  1. An `apperror.AppError` anywhere in the chain goes out as it is.
  2. Anything else is logged with the request path and the whole chain, and the client gets `500 INTERNAL:00000 "Internal Server Error"`. **Never put `err.Error()` in a response.**
- **Expected failure → `AppError` with a module code.** Each module owns its codes in `internal/apperror/<module>err/codes.go`, one named constructor per code:
  ```go
  // NotFound — 10001 404: no media with that ID, or the user may not see it.
  func NotFound() apperror.AppError {
      return apperror.NotFound("MEDIA:10001", "Media not found")
  }
  ```
  - Format `PREFIX:NNNNN`. Numbers start at `10001` in each module; take the next free one. A released code never changes meaning and is never reused: clients translate by it.
  - Status comes from the constructor (`BadRequest`, `Unauthorized`, `Forbidden`, `NotFound`, `Conflict`, `Internal`, or `apperror.New(code, status, msg)` for 402/413/424/429/502/503).
  - 401 is only for `AUTH` codes: every client answers a 401 by refreshing the Velox session and retrying. An outside account (cloud provider, TMDb) that rejects its credentials is a 424.
  - `Message` is English for the user. No SQL, paths, driver or upstream text.
- **Services return the module's `AppError`** for failures they expect (wrong password, name taken, quota reached). Generic `repository.ErrNotFound` / `service.ErrNotFound` stay; the handler maps them to its module's `NotFound()`.
- **Malformed request** (path ID that isn't a number, body that isn't JSON, required field missing) → `apperror.Validation(field, msg)`: `400 VALIDATION:00001` with `errorTrace: [{field, message}]`. Velox keeps 400 where the boilerplate uses 422.
- Not signed in (no user in context) → `autherr.Unauthorized()`.
- Unexpected failure → `respondErr(w, r, fmt.Errorf("load settings: %w", err))`. The wrap is what the log shows.
- Compare with `errors.Is(err, usererr.NotFound())` (`AppError.Is` compares codes) or `apperror.AsAppError`. Never compare message strings.
- Base codes (`internal/apperror/codes.go`): `INTERNAL:00000`, `VALIDATION:00001`, `NOT_FOUND:00001`. Use sparingly.

### Clients translate by `errorCode`
Adding or changing a code means adding its English and Vietnamese text to the clients in the same change:
- Web/Desktop: `webapp/src/locales/{en,vi}/errors.json`, nested by module (`{"MEDIA": {"10001": "..."}}`).
- Android: `res/values/strings_errors.xml`, `res/values-vi/strings_errors.xml`, and the code → string map in `data/api/ApiErrorCodes.kt`.

---

## Testing

- Table-driven tests: `tests := []struct{ name string; ... }{ ... }`.
- Use `t.Run(tt.name, ...)` for subtests.
- Test files next to source: `foo.go` → `foo_test.go`.
- In-memory SQLite for DB tests: `sql.Open("sqlite3", ":memory:?_foreign_keys=on")`.
- Pass `nil` for optional dependencies in tests (e.g., `*websocket.Hub`).
- Run: `cd backend && make test`.

---

## Linting

- `go vet` + `golangci-lint` v2 (config: `backend/.golangci.yml`, `version: "2"`; a v1 binary can't read it). `go install` puts it in `~/go/bin`, which must be on `PATH`.
- Enabled linters: errcheck, staticcheck, sqlclosecheck, misspell, bodyclose.

---

## Build & Run

```sh
cd backend
make dev          # go run ./cmd/server
make build        # go build -o bin/velox
make test         # go test ./... -v -count=1
make test-short   # go test ./... -short
make lint         # go vet + golangci-lint
make fmt          # gofmt -w -s
make migrate      # run migrations up
```

**Verification before commit:**
```sh
cd backend && go build ./... && go vet ./...
```

---

## Git & CI

### Commit Convention
```
Add(scope): new feature
Fix(scope): bug fix
Enhance(scope): improve existing feature
Refactor(scope): structural change, no behavior change
Chore: tooling, deps, config
```

### Pre-commit Hooks (Husky + lint-staged)
- `.go` → gofmt auto-format
- Runs automatically on `git commit`

---

## Anti-Patterns

| ❌ Don't | ✅ Do |
|----------|-------|
| `sql.ErrNoRows` in handler | `repository.ErrNotFound` |
| Raw SQL in handler | Add method to repository |
| Business logic in handler | Move to service layer |
| `database/sql` import in handler | Use typed errors from service/repo |
| 800+ line file | Split by concern into same package |
| Bare `return err` | `fmt.Errorf("doing X: %w", err)` |
| Skip `RowsAffected` on update/delete | Check + return `ErrNotFound` if 0 |
| Swallowing errors silently | Log, wrap, or explicitly `_ =` for fire-and-forget |
| `utils` / `helpers` package | Put function where it belongs |
| Inline `CREATE TABLE` in code | Add migration to `registry.go` |
| GORM or any ORM | Raw `database/sql` or sqlc |
