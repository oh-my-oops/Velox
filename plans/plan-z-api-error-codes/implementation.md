# Plan Z — Dạng response API + mã lỗi (error code) theo go-boilerplate

**Goal:** Mọi response JSON của API có chung một dạng như `go-boilerplate`:
- Thành công: `{"data": ..., "statusCode": 200}`. Danh sách chia trang có thêm khối `pagination`.
- Lỗi: `{"error": "...", "errorCode": "MODULE:NNNNN", "statusCode": 404}`. Mỗi module có mã lỗi riêng.
- Web, Desktop và Android tra `errorCode` để hiện câu báo lỗi theo ngôn ngữ của app (Việt/Anh) thay vì câu tiếng Anh của server.

**Trạng thái:** ✅ Đã làm (2026-10-06), nhánh `refactor/api-envelope`. Chưa đưa lên NAS.

**Lý do:** ngày 2026-10-05, màn đăng nhập Android hiện nguyên chuỗi `{"error":"invalid credentials"}`. App không có cách nào biết chắc đó là lỗi gì để dịch. Server còn gửi thẳng lỗi nội bộ ra ngoài (vd. `consuming refresh token: sql: no rows in result set`), trong khi log chỉ có dòng "status 500".

**Đã chốt với người dùng:**
- Làm hết mọi module, không chỉ auth/user/setup.
- Response thành công cũng theo boilerplate (`data` + `statusCode` + `pagination`).
- Tên trường bên trong `data` giữ snake_case như cũ (`access_token`, `library_ids`). Chỉ các key của vỏ (`statusCode`, `errorCode`, `pageSize`…) là camelCase như boilerplate.

---

## Mẫu gốc: go-boilerplate

Nguồn: `~/Desktop/source/boilerplate/go-boilerplate`. Quy tắc nằm ở `docs/development-rules/09-error-handling.md`, code nằm ở `internal/common/errors/` và `internal/common/response/`.

- **`AppError`** gồm `Code` (`MODULE:NNNNN`), `HTTPStatus`, `Message` (câu cho người dùng, **không bao giờ lộ chi tiết nội bộ**) và `Details` (lỗi theo từng trường).
- **Module nào giữ mã của module đó**, trong package `<tên>err`, mỗi mã một hàm tạo có tên. Số sau dấu `:` là id trong module, lấy số trống kế tiếp.
- **Mã nền:** `INTERNAL:00000`, `VALIDATION:00001`, `NOT_FOUND:00001`.
- **Một hàm map lỗi duy nhất** đưa mọi lỗi về một dạng JSON. `AppError` → gửi nguyên. Lỗi khác → ghi log rồi trả 500 chung `INTERNAL:00000`.
- **Luật:** lỗi lường trước được thì service trả `AppError`. So lỗi bằng `errors.Is`/`errors.As`, không so chuỗi.

### Chỗ Velox làm khác

| Boilerplate | Velox | Vì sao |
|---|---|---|
| Fuego gọi `ErrorHandler` | `respondErr(w, r, err)` → `apperror.Write` | Velox dùng `net/http` thuần |
| Mã nằm trong thư mục module | `internal/apperror/<module>err/codes.go` | Velox chia theo tầng (handler/service), không chia theo module |
| Validation trả 422 | Giữ **400** `VALIDATION:00001`, có `errorTrace` | Không đổi status của các lỗi đang có |
| Ghi lỗi 5xx qua context (`capture.go`) | `apperror.Write` log ngay lỗi 5xx: method, path, cả chuỗi lỗi | `respondErr` nhận `r`, nên log được tại chỗ |
| `AsAppError` + so `Code` | Thêm `AppError.Is` so theo `Code` | Viết được `errors.Is(err, usererr.NotFound())` |
| Server dịch câu (i18n trong DB) | Client tự dịch theo `errorCode` | Web (`locales/`) và Android (`strings.xml`) đã có i18n |
| Chỉ nhận `page`/`pageSize` | `pageRequest` nhận `page`/`pageSize` **và** `limit`/`offset` cũ | App cũ vẫn gửi `limit`/`offset` |

---

## Thiết kế

### Thành công
```json
{ "data": { "id": 1, "title": "..." }, "statusCode": 200 }
{ "data": [ ... ], "statusCode": 200, "pagination": { "page": 2, "pageSize": 50, "totalPages": 4, "total": 180 } }
```
- `respondJSON(w, status, data)`. `204` không có body. Slice `nil` gửi ra `[]`.
- Danh sách chia trang: `limit, offset := pageRequest(r, 50)` → service trả thêm `total` (`COUNT(*)` cùng điều kiện lọc) → `respondPage(w, items, limit, offset, total)`. `page = offset/limit + 1`.
- **Không bọc** (trả bytes hoặc có hợp đồng cố định): stream, HLS, ảnh, file phụ đề, trickplay, WebSocket, `/api/health`, `/api/app-versions/latest`.

### Lỗi
```json
{ "error": "Invalid username or password", "errorCode": "AUTH:10001", "statusCode": 401 }
{ "error": "invalid id", "errorCode": "VALIDATION:00001", "statusCode": 400, "errorTrace": [{ "field": "id", "message": "invalid id" }] }
```
- Request sai dạng (id không phải số, body không phải JSON, thiếu trường) → `apperror.Validation(field, msg)`.
- Chưa đăng nhập → `autherr.Unauthorized()`.
- Lỗi lường trước (không tìm thấy, trùng tên, hết quota, tính năng tắt, nhà cung cấp ngoài báo lỗi…) → mã riêng của module.
- Lỗi bất ngờ (DB, IO…) → `respondErr(w, r, fmt.Errorf("làm gì: %w", err))`. Client nhận 500 `INTERNAL:00000 "Internal Server Error"`, log có đủ chuỗi lỗi.

### Client cũ không hỏng
- Vẫn có `data` và `error` như trước. Web bản cũ đọc `data`/`error`. Android bỏ qua key lạ (`ignoreUnknownKeys = true`).
- App cũ phân trang bằng `limit`/`offset` và "trang ngắn hơn limit thì hết". Server vẫn nhận `limit`/`offset` và giữ nguyên cỡ trang mặc định/tối đa.

### Client dịch theo mã
- **Web + Desktop:** `ApiError` có `code`. `errorText(err)` (`webapp/src/lib/errors.ts`) tra `errors:MODULE.NNNNN` trong `locales/{en,vi}/errors.json`, không có thì hiện câu của server. Danh sách cuộn vô tận đọc khối `pagination` (`api.getPage` + `nextPageOffset`), server cũ không có khối này thì vẫn dùng cách "trang ngắn".
- **Android:** `DataError` có `code`. `safeApiCall` đọc `errorCode` rồi `ApiErrorText` lấy chuỗi trong `strings_errors.xml` (en, vi) theo ngôn ngữ đang chọn. Nhờ vậy mọi màn đang hiện `error.message` đều có câu đã dịch, không phải sửa từng ViewModel.

---

## Danh sách mã

Thêm hoặc đổi mã thì thêm luôn câu en + vi ở client trong cùng thay đổi (xem `docs/development-rules-backend.md`, mục "Clients translate by `errorCode`"). Mã đã phát hành không đổi nghĩa, không dùng lại.

**Mã nền** (`internal/apperror/codes.go`)

| Mã | HTTP | Khi nào |
|---|---|---|
| `INTERNAL:00000` | 500 | Lỗi bất ngờ. Câu luôn là "Internal Server Error" |
| `VALIDATION:00001` | 400 | Request sai dạng, có `errorTrace` |
| `NOT_FOUND:00001` | 404 | Dự phòng, hầu như không dùng |

**ADMIN**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `ADMIN:10001` | 501 | Ophim sync is not available | Máy chủ này không hỗ trợ đồng bộ Ophim |
| `ADMIN:10002` | 404 | Task not found | Không tìm thấy tác vụ |
| `ADMIN:10003` | 404 | Task is already running | Tác vụ đang chạy |
| `ADMIN:10004` | 409 | Marker detection is already running | Đang chạy phát hiện markers |

**AUDIO_TRACK**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `AUDIO_TRACK:10001` | 404 | Audio track not found | Không tìm thấy bản âm thanh |

**AUTH**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `AUTH:10001` | 401 | Invalid username or password | Sai tên đăng nhập hoặc mật khẩu |
| `AUTH:10002` | 401 | Your session has expired. Please sign in again. | Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại. |
| `AUTH:10003` | 401 | Please sign in | Vui lòng đăng nhập |
| `AUTH:10004` | 403 | Access denied | Bạn không có quyền truy cập |
| `AUTH:10005` | 403 | Current password is incorrect | Mật khẩu hiện tại không đúng |
| `AUTH:10006` | 404 | Session not found | Không tìm thấy phiên đăng nhập |
| `AUTH:10007` | 403 | Session does not belong to you | Phiên đăng nhập này không phải của bạn |

**CINEMA**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `CINEMA:10001` | 404 | No cinema intro has been uploaded | Chưa có video intro nào được tải lên |
| `CINEMA:10002` | 400 | Intro video is too large (max 100 MB) | Video intro quá lớn (tối đa 100 MB) |

**CLOUD**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `CLOUD:10001` | 503 | Cloud storage is turned off on this server | Lưu trữ đám mây đang tắt trên máy chủ này |
| `CLOUD:10002` | 404 | Cloud storage is not set up on this server | Máy chủ chưa thiết lập lưu trữ đám mây |
| `CLOUD:10003` | 404 | Storage provider not found | Không tìm thấy tài khoản lưu trữ đám mây |
| `CLOUD:10004` | 424 | The storage provider of this library was not found | Không tìm thấy tài khoản lưu trữ đám mây của thư viện này |
| `CLOUD:10005` | 424 | This type of storage provider is not supported | Máy chủ không hỗ trợ loại lưu trữ đám mây này |
| `CLOUD:10006` | 424 | The cloud provider rejected the email or password | Email hoặc mật khẩu tài khoản đám mây không đúng |
| `CLOUD:10007` | 424 | The cloud session has expired. Refresh the storage provider and try again. | Phiên đăng nhập đám mây đã hết hạn. Hãy làm mới tài khoản lưu trữ rồi thử lại. |
| `CLOUD:10008` | 424 | The saved sign-in is incomplete. Remove the storage provider and add it again. | Thông tin đăng nhập đã lưu bị thiếu. Hãy xóa tài khoản lưu trữ rồi thêm lại. |
| `CLOUD:10009` | 501 | This storage provider can't refresh its session | Tài khoản lưu trữ này không hỗ trợ làm mới phiên đăng nhập |
| `CLOUD:10010` | 402 | A VIP cloud account is required to stream | Cần tài khoản đám mây VIP để phát |
| `CLOUD:10011` | 429 | The cloud provider is limiting requests. Try again in a minute. | Dịch vụ đám mây đang giới hạn yêu cầu. Vui lòng thử lại sau một phút. |
| `CLOUD:10012` | 404 | The file is no longer available on the cloud provider | Tệp không còn trên dịch vụ đám mây |
| `CLOUD:10013` | 400 | This link is not recognized for this cloud provider | Liên kết này không hợp lệ với dịch vụ đám mây |
| `CLOUD:10014` | 400 | This media is not stored in the cloud | Nội dung này không được lưu trên đám mây |
| `CLOUD:10015` | 502 | The cloud provider could not complete the request. Try again later. | Dịch vụ đám mây không xử lý được yêu cầu. Vui lòng thử lại sau. |

**DOWNLOAD**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `DOWNLOAD:10001` | 500 | This media is already stored locally | Nội dung này đã được lưu trên máy chủ |
| `DOWNLOAD:10002` | 500 | No downloaded copy to delete | Không có bản tải về nào để xóa |

**IMAGE**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `IMAGE:10001` | 502 | Failed to load image | Không tải được hình ảnh |
| `IMAGE:10002` | như TMDb (401 → 502) | Image not available | Hình ảnh không có sẵn |

**LIBRARY**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `LIBRARY:10001` | 404 | Library not found | Không tìm thấy thư viện |
| `LIBRARY:10002` | 403 | You don't have access to this library | Bạn không có quyền truy cập thư viện này |
| `LIBRARY:10003` | 400 | Invalid library folder | Thư mục thư viện không hợp lệ |
| `LIBRARY:10004` | 400 | This library has no folders | Thư viện này chưa có thư mục nào |
| `LIBRARY:10005` | 400 | Music libraries must use local folders | Thư viện nhạc phải dùng thư mục trên máy chủ |
| `LIBRARY:10006` | 400 | Path does not exist or is not a folder | Đường dẫn không tồn tại hoặc không phải thư mục |
| `LIBRARY:10007` | 400 | Cannot read this folder | Không đọc được thư mục này |

**LIVETV**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `LIVETV:10001` | 404 | Channel not found | Không tìm thấy kênh |
| `LIVETV:10002` | 404 | Playlist not found | Không tìm thấy playlist IPTV |
| `LIVETV:10003` | 502 | This channel has no stream | Kênh này chưa có luồng phát |
| `LIVETV:10004` | 400 | This channel's stream address is invalid | Địa chỉ luồng phát của kênh không hợp lệ |
| `LIVETV:10005` | 403 | This stream link has expired | Liên kết phát đã hết hạn |
| `LIVETV:10006` | 403 | This stream link is invalid | Liên kết phát không hợp lệ |
| `LIVETV:10007` | 502 | Could not load the channel stream | Không tải được luồng phát của kênh |
| `LIVETV:10008` | như nguồn (401 → 502) | The channel source returned an error | Nguồn phát của kênh đang gặp lỗi |

**MEDIA**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `MEDIA:10001` | 404 | Media not found | Không tìm thấy nội dung |
| `MEDIA:10002` | 404 | Media file not found | Không tìm thấy tệp phim |
| `MEDIA:10003` | 404 | No media files found | Nội dung này chưa có tệp để phát |

**METADATA**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `METADATA:10001` | 500 | TMDb is not configured | Chưa cấu hình TMDb |
| `METADATA:10002` | 500 | Could not get metadata from the provider. Try again later. | Không lấy được metadata từ nhà cung cấp. Vui lòng thử lại sau. |
| `METADATA:10003` | 400 | Image is too large (max 10 MB) | Ảnh quá lớn (tối đa 10 MB) |
| `METADATA:10004` | 400 | The file must be a JPEG, PNG or WebP image | Tệp phải là ảnh JPEG, PNG hoặc WebP |
| `METADATA:10005` | 404 | Image not found | Không tìm thấy ảnh |

**MUSIC**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `MUSIC:10001` | 404 | Album not found | Không tìm thấy album |
| `MUSIC:10002` | 404 | Artist not found | Không tìm thấy nghệ sĩ |
| `MUSIC:10003` | 404 | Track not found | Không tìm thấy bài hát |
| `MUSIC:10004` | 404 | Audio file not found | Không tìm thấy tệp âm thanh |
| `MUSIC:10005` | 404 | Playlist not found | Không tìm thấy playlist |
| `MUSIC:10006` | 404 | This track is not in the playlist | Bài hát này không có trong playlist |
| `MUSIC:10007` | 400 | Playlist name must be 1-200 characters | Tên playlist phải từ 1 đến 200 ký tự |
| `MUSIC:10008` | 400 | Choose at least one track | Hãy chọn ít nhất một bài hát |
| `MUSIC:10009` | 400 | Some of the tracks could not be found | Không tìm thấy một số bài hát |
| `MUSIC:10010` | 400 | The playlist has changed. Reload it and try again. | Playlist đã thay đổi. Hãy tải lại rồi thử lại. |
| `MUSIC:10011` | 400 | Unsupported audio format | Định dạng âm thanh không được hỗ trợ |

**NOTIFICATION**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `NOTIFICATION:10001` | 404 | Notification not found | Không tìm thấy thông báo |

**PROFILE**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `PROFILE:10001` | 400 | Display name is required | Vui lòng nhập tên hiển thị |

**SERIES**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `SERIES:10001` | 404 | Series not found | Không tìm thấy phim bộ |
| `SERIES:10002` | 404 | Season not found | Không tìm thấy mùa phim |
| `SERIES:10003` | 404 | Episode not found | Không tìm thấy tập phim |

**SETTINGS**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `SETTINGS:10001` | 400 | API key is required when an AI provider is selected | Cần nhập API key khi đã chọn nhà cung cấp AI |
| `SETTINGS:10002` | 400 | Model is required when an AI provider is selected | Cần nhập model khi đã chọn nhà cung cấp AI |

**SETUP**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `SETUP:10001` | 403 | Setup is already complete | Máy chủ đã được cài đặt |

**STREAM**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `STREAM:10001` | 404 | Segment not found | Không tìm thấy đoạn video |
| `STREAM:10002` | 503 | Transcoder failed to start | Không khởi động được bộ chuyển mã |
| `STREAM:10003` | 409 | Adaptive bitrate playback is disabled for isolated stream sessions | Phiên phát riêng không hỗ trợ bitrate thích ứng |

**SUBTITLE**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `SUBTITLE:10001` | 404 | Subtitle not found | Không tìm thấy phụ đề |
| `SUBTITLE:10002` | 403 | Only an admin can delete this subtitle | Chỉ quản trị viên mới xóa được phụ đề này |
| `SUBTITLE:10003` | 404 | Subtitle content not found | Không tìm thấy nội dung phụ đề |
| `SUBTITLE:10004` | 413 | File too large (max 2 MB) | Tệp quá lớn (tối đa 2 MB) |
| `SUBTITLE:10005` | 400 | Only .srt and .vtt files are supported | Chỉ hỗ trợ tệp .srt và .vtt |
| `SUBTITLE:10006` | 400 | This file does not look like a subtitle | Tệp này có vẻ không phải phụ đề |
| `SUBTITLE:10007` | 400 | Could not read the text encoding — please re-save the file as UTF-8 | Không đọc được bảng mã của tệp — hãy lưu lại tệp ở dạng UTF-8 |
| `SUBTITLE:10008` | 429 | Upload limit reached for this title (max 5 per user) | Đã đạt giới hạn tải lên cho nội dung này (tối đa 5 tệp mỗi người) |
| `SUBTITLE:10009` | 500 | Subtitle download failed | Không tải được phụ đề |
| `SUBTITLE:10010` | 404 | No matching subtitles found | Không tìm thấy phụ đề phù hợp |
| `SUBTITLE:10011` | 500 | The subtitle is already in that language | Phụ đề đã ở ngôn ngữ này |
| `SUBTITLE:10012` | 500 | Subtitle translation failed | Không dịch được phụ đề |
| `SUBTITLE:10013` | 422 | Image-based subtitles cannot be translated | Phụ đề dạng hình ảnh không dịch được |

**TRICKPLAY**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `TRICKPLAY:10001` | 404 | Trickplay is not enabled | Chưa bật ảnh xem trước khi tua |
| `TRICKPLAY:10002` | 404 | Trickplay is not available for cloud media | Nội dung trên đám mây không có ảnh xem trước khi tua |
| `TRICKPLAY:10003` | 404 | Thumbnail sheet not found | Không tìm thấy ảnh xem trước |

**USER**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `USER:10001` | 404 | User not found | Không tìm thấy người dùng |
| `USER:10002` | 409 | Username already exists | Tên đăng nhập đã có người dùng |
| `USER:10003` | 400 | Username must be 3-32 letters or digits | Tên đăng nhập gồm 3-32 chữ hoặc số |
| `USER:10004` | 400 | Password must be at least 8 characters | Mật khẩu phải có ít nhất 8 ký tự |
| `USER:10005` | 400 | Cannot remove the last admin | Không thể bỏ quản trị viên cuối cùng |
| `USER:10006` | 400 | Cannot delete your own account | Không thể tự xoá tài khoản của mình |

**WEBHOOK**

| Mã | HTTP | en | vi |
|---|---|---|---|
| `WEBHOOK:10001` | 404 | Webhook not found | Không tìm thấy webhook |

---

## Đã làm

| Bước | Commit |
|---|---|
| Lõi backend: `apperror`, vỏ response, `respondErr`, `respondPage`/`pageRequest`, middleware | `fb9fbc3` |
| Web + Desktop: đọc vỏ mới, khối `pagination`, `errorText` | `ae1b05e` |
| Android: đọc `errorCode`, bảng mã → chuỗi, unit test, journey 10 | `566c0d1` |
| Mã lỗi backend cho từng nhóm module (6 agent chạy song song, mỗi nhóm một commit) | `32e8abb` cloud, `4bf24b0` metadata, `2f66583` accounts, `26be9d4` livetv-music, `0380b86` library, `49b1f37` playback |
| Lỗi tài khoản cloud trả 424 thay vì 401 (web gọi refresh lặp vô hạn) | `d882f14` |
| 401 của nguồn ngoài (IPTV, TMDb) chuyển thành 502 | `0a094ea`, `1df35ab` |
| `pageSize` lớn hơn mức tối đa làm lệch offset, bỏ sót item | `3f975a7` |
| Bỏ `respondError` cũ và các sentinel không còn dùng | `687569b` |
| Câu en + vi cho cả 103 mã (web `errors.json`, Android `strings_errors.xml`) | `5e28239` |

---

## Test
Chạy ngày 2026-10-06 trên server test (`android/journeys/test-server.sh`), theo `docs/automation-tests.md`.

| Phần | Kết quả |
|---|---|
| Backend | `go build`, `go vet`, `go test ./... -count=1`: pass cả 38 package. Mỗi handler có test kiểm `statusCode` + `errorCode` của module. `golangci-lint run --new-from-rev=a04b434`: 0 lỗi. `pkg/translate` có 2 test thỉnh thoảng fail khi chạy cả bộ (có từ trước, nhánh này không sửa package đó). |
| Web | `npm run lint`, `tsc -p tsconfig.app.json`, `npm run build`: pass. W1–W7, W9–W11: pass. W8 bỏ qua (cần album FLAC thật). |
| Android | `:app:lintDebug :app:ktlintCheck :app:detekt :app:testDebugUnitTest`: pass (4 unit test mới cho `safeApiCall`). J01–J10 trên emulator: pass. J10 hiện đúng "Mật khẩu hiện tại không đúng" (`AUTH:10005`) nhưng có tiền tố tiếng Anh "Failed to change password: " (xem Còn lại). |
| Desktop (Linux) | Build AppImage, click check ("app ALIVE"), D1–D8: pass. |

Kiểm tra thêm bằng tay: sai mật khẩu → `401 AUTH:10001`; id sai → `400 VALIDATION:00001` có `errorTrace`; media không có → `404 MEDIA:10001`; chưa đăng nhập → `401 AUTH:10003`; `page=2&pageSize=1000` trên danh sách nhạc → `pageSize` 500, offset 500. Ở web, tạo thư viện với đường dẫn sai hiện "Path does not exist or is not a folder" (`LIBRARY:10006`), không còn lộ đường dẫn.

## Còn lại / ngoài phạm vi
- **Status chưa hợp lý, đang giữ như cũ** (chờ chốt, nên sửa trước khi deploy vì client mới chưa dựa vào):
  - 500 cho lỗi người dùng gây ra: `DOWNLOAD:10001` (đã có bản local, nên 409), `DOWNLOAD:10002` (nên 404), `SUBTITLE:10011` (nên 400).
  - 500 cho lỗi dịch vụ ngoài: `METADATA:10001/10002`, `SUBTITLE:10009/10012` (nên 502/503).
  - `ADMIN:10003` "tác vụ đang chạy" là 404 (nên 409). `METADATA:10003`, `CINEMA:10002` "file quá lớn" là 400 (nên 413 như `SUBTITLE:10004`).
- **Vẫn ra 500 dù nên là 404:** xoá/quét thư viện không tồn tại, xoá webhook không tồn tại, đổi lịch tác vụ không tồn tại, bật/tắt profile pretranscode không tồn tại, refresh media không có file, tải phụ đề cho media không có file.
- **Lỗi có sẵn phát hiện khi làm (chưa sửa):**
  - Refresh một tập phim có TMDb ID khi chưa cấu hình TMDb → nil pointer, middleware recovery trả 500.
  - `position` âm khi lưu tiến độ xem → 500 (nên 400).
  - Series/activity với `limit<=0` và `offset>0` → 500 (SQLite không cho OFFSET thiếu LIMIT).
  - Browse trả 403 cho thư viện bị ẩn nhưng 404 cho thư viện không có → người dùng đoán được thư viện ẩn có tồn tại.
- **Client:**
  - Trang danh sách đang mở không tự làm mới khi server nhận file mới (phải mở lại).
  - Android chưa dùng khối `pagination`: vẫn phân trang bằng `offset` + "trang ngắn hơn limit thì hết", vẫn đúng vì server không cắt nhỏ hơn cỡ trang Android xin.
  - Vài ViewModel Android ghép chữ tiếng Anh trước câu lỗi (vd. "Failed to create user: …", "Failed to change password: …" ở `UserProfileViewModel.kt:216`), nên giao diện tiếng Việt vẫn lẫn tiếng Anh ở các chỗ đó.
- **Ngoài phạm vi:**
  - App Expo cũ (`mobile/`) không sửa; thêm trường JSON không làm hỏng nó.
  - Android còn chữ tiếng Anh viết cứng ngoài phần lỗi (thấy khi chạy J09): thanh tab dưới, nhãn trong Preferences, Home ("See all", "1m remaining"), câu "Preferences updated successfully".
