# Plan Z — Mã lỗi API (error code) theo go-boilerplate

**Goal:** Mỗi lỗi API trả thêm một **mã lỗi** cố định (`errorCode`), làm theo đúng cách của `go-boilerplate`. Web, Desktop và Android tra mã để hiện câu báo lỗi theo ngôn ngữ của app (Việt/Anh) thay vì câu tiếng Anh của server.

**Trạng thái:** 📝 Kế hoạch — chờ duyệt, chưa sửa code.

**Lý do:** ngày 2026-10-05, màn đăng nhập Android hiện nguyên chuỗi `{"error":"invalid credentials"}`. Đã vá tạm: app đọc trường `error`. Nhưng câu vẫn là tiếng Anh, vì app không có cách nào biết chắc đó là lỗi gì để dịch.

---

## Mẫu gốc: go-boilerplate

Nguồn: `~/Desktop/source/boilerplate/go-boilerplate`. Quy tắc nằm ở `docs/development-rules/09-error-handling.md`, code nằm ở `internal/common/errors/`.

- **Kiểu lỗi chuẩn `AppError`** gồm `Code` (`MODULE:NNNNN`, vd. `AUTH:10001`), `HTTPStatus`, `Message` (câu cho người dùng, **không bao giờ lộ chi tiết nội bộ**) và `Details` (lỗi theo từng trường).
- **Hàm tạo theo status:** `BadRequest(code, msg)`, `Unauthorized`, `Forbidden`, `NotFound`, `Conflict`, `UnprocessableEntity`, `Internal`, `NewWithDetails`.
- **Module nào giữ mã của module đó**, trong sub-package `<tên>err` có hàm tạo đặt tên. Ví dụ `autherr.AccessDenied()` trả `Forbidden("AUTHORIZATION:20001", "Access denied - insufficient permissions")`. Số sau dấu `:` chỉ là id duy nhất trong module: lấy số trống kế tiếp.
- **Mã nền** (`codes.go`): `INTERNAL:00000`, `VALIDATION:00001`, `NOT_FOUND:00001`. Có thêm `INTERNAL:HTTP` cho lỗi chỉ có status mà không phải `AppError`.
- **Một hàm map lỗi duy nhất** (`mapper.go`) đưa mọi lỗi về một dạng JSON:
  ```json
  { "error": "Access denied", "errorCode": "AUTHORIZATION:20001", "statusCode": 403, "errorTrace": [] }
  ```
  Thứ tự ưu tiên: `AppError` → lỗi validation → lỗi có status → còn lại thì **ghi log `slog.ErrorContext`** và trả 500 chung `INTERNAL:00000`.
- **Ghi lại lỗi 5xx của request** (`capture.go`), để middleware bọc ngoài log được *vì sao* request lỗi chứ không chỉ con số 500.
- **Luật:** lỗi lường trước được thì service trả `AppError`, không trả `errors.New`/`fmt.Errorf` lên handler. So lỗi bằng `errors.Is`/`errors.As`, không so chuỗi.

### Chỗ Velox phải làm khác (không có Fuego)

| Boilerplate | Velox | Vì sao |
|---|---|---|
| Fuego gọi `ErrorHandler` | Tự viết `respondErr(w, r, err)` trong `handler/respond.go` | Velox dùng `net/http` thuần |
| Module code nằm trong thư mục module | `internal/apperror/` (lõi) + `internal/apperror/{autherr,usererr,setuperr}/` | Velox chia theo tầng (handler/service), không chia theo module |
| Validation tự động trả 422 | Giữ **400** (`BadRequest`) | Không đổi status của 220 lỗi đang có. Boilerplate cũng có sẵn `BadRequest` |
| `capture` qua context | Ghi lỗi qua `statusWriter` của middleware `Logger` | `respondError` cũ không nhận `r`, nên không lấy được context. Như vậy cũng không phải sửa 575 chỗ gọi |
| So bằng `AsAppError` + so `Code` | Thêm `func (e AppError) Is(target error) bool` so theo `Code` | Code và test hiện dùng `errors.Is(err, service.ErrX)`. Có `Is` thì chỉ cần đổi vế phải thành `autherr.X()` |
| Server có module i18n (dịch trong DB) | Client tự dịch theo `errorCode` | Velox đã có i18n ở web (`locales/`) và Android (`strings.xml`) |

---

## Hiện trạng Velox (khảo sát 2026-10-05)

| Chỗ | Hiện nay |
|---|---|
| **Backend** | `respondError(w, status, msg)` trả `{"error": msg}`. Có **575** chỗ gọi: 220 lỗi 400, 196 lỗi 500, 71 lỗi 404, 46 lỗi 401, 8 lỗi 403, còn lại 409/413/429/502/503. **163** chỗ gửi thẳng `err.Error()`/`fmt.Sprintf` ra ngoài. Ví dụ ngày 2026-10-05 client nhận `consuming refresh token: sql: no rows in result set`, trong khi log server chỉ có dòng "status 500", không có chi tiết lỗi. |
| **Ngoài helper** | `middleware/auth.go` tự ghi `unauthorized`/`forbidden`. `middleware/library_access.go` tự ghi `not found`/`internal error`. Có 3 chỗ `http.Error` trả chữ thường (không phải JSON): 2 chỗ ở `app_version.go`, 1 chỗ ở recovery trong `middleware.go`. |
| **Lỗi có tên sẵn** | 22 sentinel error trong `service/` (`ErrInvalidCredentials`, `ErrUserExists`, `ErrInvalidUsername`, `ErrInvalidPassword`, `ErrLastAdmin`, `ErrDeleteSelf`, `ErrInvalidToken`, …) |
| **Web + Desktop** | `ApiError(message, status)` trong `packages/shared/api/client.ts`. Namespace i18n `errors` đã có (`notFound`, `unauthorized`, `forbidden`, `validation`, `server`, …), nhưng 27 chỗ vẫn hiện `err.message`. Desktop chạy chung webapp. |
| **Android** | `DataError(kind, message, httpCode)` trong `SafeApiCall.kt`, với `kind` lấy theo status. 61 chỗ trong `presentation/` hiện `error.message`. |

---

## Thiết kế

### JSON trả về
```json
{ "error": "Invalid username or password", "errorCode": "AUTH:10001", "statusCode": 401 }
```
- Giữ trường `error`, nên client cũ không hỏng. Web bản cũ vẫn đọc `error`. Android 0.1.9 vốn hiện nguyên chuỗi JSON (đã vá cho bản sau), nên chuỗi đó chỉ dài thêm.
- `errorTrace` (lỗi từng trường) giữ như boilerplate (`omitempty`), nhưng đợt này chưa dùng.

### Backend
```go
// internal/apperror/autherr/codes.go
// InvalidCredentials — 10001 401: wrong username or password.
func InvalidCredentials() apperror.AppError {
    return apperror.Unauthorized("AUTH:10001", "Invalid username or password")
}

// service/auth.go
return nil, nil, autherr.InvalidCredentials()

// handler/auth.go
if err != nil {
    respondErr(w, r, err)
    return
}
```
- `respondErr` map theo thứ tự: `AppError` → JSON lấy từ chính nó. Lỗi khác → log `slog.ErrorContext(ctx, "unhandled error", "error", err, "path", …)` rồi trả 500 `INTERNAL:00000` "Internal Server Error".
- `respondError(w, status, msg)` cũ vẫn chạy cho 575 chỗ, chỉ gắn thêm mã nền theo status: 400 → `VALIDATION:00001`, 404 → `NOT_FOUND:00001`, 500 → `INTERNAL:00000`, status khác → `INTERNAL:HTTP` (client dựa vào `statusCode`).
  - Riêng lỗi **500**: câu gửi ra ngoài đổi thành "Internal Server Error", còn `msg` thật được ghi vào log qua `Logger`. Đây là luật "never leak internals" của boilerplate.
  - Lỗi 502/503 giữ câu cũ, vì đó là câu cho người dùng (vd. "cloud storage feature disabled").

### Danh sách mã đợt 1

| Mã | HTTP | Thay cho | en | vi |
|---|---|---|---|---|
| `AUTH:10001` | 401 | `ErrInvalidCredentials` | Invalid username or password | Sai tên đăng nhập hoặc mật khẩu |
| `AUTH:10002` | 401 | `ErrInvalidToken` (refresh) | Your session has expired. Please sign in again. | Phiên đăng nhập đã hết hạn, vui lòng đăng nhập lại |
| `AUTH:10003` | 401 | `middleware/auth.go` "unauthorized" | Please sign in | Vui lòng đăng nhập |
| `AUTH:10004` | 403 | `middleware/auth.go` "forbidden" | Access denied | Bạn không có quyền truy cập |
| `AUTH:10005` | 403 | "current password is incorrect" | Current password is incorrect | Mật khẩu hiện tại không đúng |
| `USER:10001` | 404 | "user not found" (9 chỗ) | User not found | Không tìm thấy người dùng |
| `USER:10002` | 409 | `ErrUserExists` | Username already exists | Tên đăng nhập đã có người dùng |
| `USER:10003` | 400 | `ErrInvalidUsername` | Username must be 3–32 letters or digits | Tên đăng nhập gồm 3–32 chữ hoặc số |
| `USER:10004` | 400 | `ErrInvalidPassword` + các chuỗi viết tay ở auth/setup/user | Password must be at least 8 characters | Mật khẩu phải có ít nhất 8 ký tự |
| `USER:10005` | 400 | `ErrLastAdmin` | Cannot remove the last admin | Không thể bỏ quản trị viên cuối cùng |
| `USER:10006` | 400 | `ErrDeleteSelf` | Cannot delete your own account | Không thể tự xoá tài khoản của mình |
| `SETUP:10001` | 403 | "setup already completed" | Setup is already complete | Máy chủ đã được cài đặt |

Đợt sau, khi làm tới module đó: `PLAYLIST:*`, `SUBTITLE:*` (5 lỗi upload), `LIBRARY:*`, `MEDIA:*`.

### Client
- **Web:** `ApiError` có thêm `code`. `errors.json` xếp theo module: `{ "AUTH": { "10001": "…" } }`, tra bằng `t(code.replace(':', '.'), { ns: 'errors' })`.
  - Lưu ý: không dùng nguyên mã làm key được, vì i18next coi `:` là dấu tách namespace.
  - Không có bản dịch thì dùng câu chung theo `statusCode` (các key sẵn có `notFound`, `unauthorized`…). Vẫn không có thì hiện `err.message`.
- **Android:** `DataError` có thêm `code`. Một file map `"AUTH:10001" -> R.string.error_auth_10001` (tên resource không chứa `:` được).
  - Không có thì dùng câu chung theo `kind` (đã có, lấy từ status). Vẫn không có thì hiện `message`.

---

## Các bước

### Phase 1 — Lõi backend
1. Port `internal/common/errors` sang `backend/internal/apperror/` gồm `AppError`, các hàm tạo, `AsAppError`, `Is`, mã nền.
   → verify: unit test như `error_test.go` của boilerplate.
2. `respondErr` + JSON mới cho `respondError` cũ (mã nền theo status, 500 không lộ chi tiết). `Logger` log `error` cho mọi 5xx.
   → verify: test bảng status → `errorCode`. Test 500 không lộ `msg` và log có `msg`.
3. Middleware `auth.go`/`library_access.go` + 3 chỗ `http.Error` chuyển sang JSON chung.
   → verify: test 401/403/404 từ middleware có `errorCode`.

### Phase 2 — Mã riêng auth/user/setup
1. Tạo `autherr`, `usererr`, `setuperr` theo bảng trên. Service trả `AppError` thay cho các sentinel cũ. Handler gọi `respondErr`.
   → verify: handler test cho từng mã (đúng `statusCode` + `errorCode`). `make test` + `make lint`.
2. Cập nhật luật: dòng "API responses" trong `CLAUDE.md`, và phần error handling trong `docs/development-rules-backend.md` (chép từ `09-error-handling.md` của boilerplate rồi sửa theo bảng "Chỗ Velox phải làm khác").

Phase 1 + 2 đưa lên NAS được ngay, vì client cũ vẫn đọc `error`.

### Phase 3 — Web + Desktop
1. `ApiError.code`, kiểu `ApiErrorResponse` có `errorCode`/`statusCode`. Helper `errorText(err, t)`.
2. Thêm bản dịch vào `locales/{en,vi}/errors.json`. Dùng helper ở Login, Setup, Đổi mật khẩu, Quản lý người dùng.
   → verify: `npm run lint && npm run build`. Playwright: sai mật khẩu ở giao diện vi hiện "Sai tên đăng nhập hoặc mật khẩu".

### Phase 4 — Android
1. `DataError.code`. `apiErrorMessage` (đã có từ bản vá) đọc thêm `errorCode`. `AuthRepositoryImpl` trả lỗi kèm mã.
2. File map mã → `@StringRes` + chuỗi trong `values/` và `values-vi/`. Dùng ở Login, Đổi mật khẩu, Quản lý người dùng.
   → verify: `:app:lintDebug :app:ktlintCheck :app:detekt`. Journey: sai mật khẩu ở ngôn ngữ vi hiện câu tiếng Việt. Thử thật trên máy tính bảng.

### Phase 5 — Mở rộng dần
Đụng tới module nào thì thêm `<module>err` + bản dịch cho module đó. Còn 61 chỗ Android và 27 chỗ web hiện `message`, những chỗ này đổi dần.

---

## Test & catalog
- Mỗi mã riêng có ít nhất 1 handler test kiểm tra `statusCode` + `errorCode`.
- Thêm kịch bản "sai mật khẩu hiện câu theo ngôn ngữ app" vào `docs/automation-tests.md`, cho web (W) và Android (J).
- Kiểm tra tương thích ngược: web bản cũ vẫn hiện câu báo lỗi. Android 0.1.9 không crash.

## Ngoài phạm vi
- App Expo cũ (`mobile/`): không sửa. Thêm trường JSON không làm hỏng nó.
- Module i18n phía server của boilerplate (dịch lưu trong DB): không cần, vì client tự dịch.
- Sửa 575 chỗ gọi `respondError` một lượt: không làm. Mã nền đã phủ hết.

## Cần chốt trước khi làm
1. Tên trường giữ đúng như boilerplate (`errorCode`, `statusCode`, camelCase)? Phần còn lại của API Velox đang dùng snake_case (`access_token`, `library_ids`). Em đề xuất giữ như boilerplate, để các project dùng chung một dạng lỗi.
2. Đợt 1 gồm auth/user/setup như bảng trên là đủ chưa?
