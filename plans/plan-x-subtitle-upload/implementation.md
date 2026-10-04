# Plan X — User Subtitle Upload

**Goal:** Cho phép user tự upload file phụ đề (`.srt` / `.vtt`) lên server và dùng ngay trong player, trên cả Web / Android / Desktop.

**Trạng thái:** 🟡 Code xong Phase 0–5 (commit `4a527dd` + fix lỗ rò qua nút Dịch). Còn: test tay Android, smoke-test Desktop trên macOS, CHANGELOG (viết lúc release).

**Đã đổi so với plan bên dưới (chốt trong code):**
- Admin **không** xem/xoá được sub riêng tư của user khác — không có nhánh admin trong query.
- Thêm cột `is_shared` (migration 048): user chọn "Chia sẻ với mọi người" lúc upload. Chưa có API đổi sau khi upload.
- Chokepoint thứ 4: `POST /api/subtitles/{id}/translate` — chặn nếu không thấy sub gốc (404); bản dịch kế thừa `uploaded_by` + `is_shared` của sub gốc.

---

## Decisions locked

| Quyết định | Chốt | Hệ quả |
|---|---|---|
| **Quyền upload** | Mọi user đã đăng nhập | Cần migration thêm `uploaded_by`; cần quota chống spam |
| **Visibility** | **Riêng tư** — user chỉ thấy sub mình upload, admin thấy tất cả | Phải lọc ở **3 chokepoint**, đây là phần rủi ro nhất của plan |
| **Định dạng v1** | `.srt` + `.vtt` | Không cần viết ASS→VTT converter. `SRTToVTT` đã có sẵn |
| **Điểm vào UI** | SubtitlePicker (WatchPage) + MediaDetailPage/EpisodeCard | 2 entry point, dùng chung 1 modal |
| **Platform** | Web + Android + Desktop | Desktop **gần như free** (xem ghi chú bên dưới) |

### Ghi chú: vì sao Desktop gần như free

Plan W chốt "reuse webapp UI 100%", và:
- [`DesktopPlayer.setSubtitle()`](../../webapp/src/lib/player/DesktopPlayer.ts#L158) đã nối sẵn xuống [`player.rs:89 sub_add()`](../../desktop/src-tauri/src/player.rs#L89) → mpv `sub-add`.
- Sub upload được serve qua đúng URL cũ `GET /api/media-files/{fid}/subtitles/{sid}/serve`.
- `dialog:allow-open` đã có trong [capabilities/default.json](../../desktop/src-tauri/capabilities/default.json), và `<input type="file">` chạy bình thường trong Tauri webview.

→ Xong Phase 4 (webapp) là Desktop tự có. Chỉ cần 1 task smoke-test ở Phase 6.

---

## Hạ tầng đã có — tận dụng lại, không viết mới

| Thứ cần | Đã có ở đâu | Ghi chú |
|---|---|---|
| Ghi sub xuống đĩa + insert DB | [`subtitle_search.go:265 Download()`](../../backend/internal/service/subtitle_search.go#L265) | Luồng upload gần như copy y hệt, chỉ khác nguồn byte |
| Serve + convert SRT→VTT | [`subtitle.go:156 ServeContent()`](../../backend/internal/service/subtitle.go#L156) | `.srt` tự convert, `.vtt` serve thẳng — **không cần code mới** |
| Nhận multipart | [`metadata.go:315`](../../backend/internal/handler/metadata.go#L315) (ảnh) | `MaxBytesReader` + `ParseMultipartForm` + `FormFile` |
| Bắt file rác/HTML | [`subtitle_helpers.go:268 looksLikeHTMLDocument()`](../../backend/internal/service/subtitle_helpers.go#L268) | Viết cho provider download, dùng lại được nguyên vẹn |
| Validate sub có cue thật | [`subtitle_helpers.go:126 analyzeSubtitleTiming()`](../../backend/internal/service/subtitle_helpers.go#L126) | Trả `(stats, ok)` — `ok=false` là file hỏng |
| `fetchWithAuth` hỗ trợ FormData | [`packages/shared/api/client.ts`](../../packages/shared/api/client.ts) | Đã xử lý refresh token + retry cho multipart |
| Hook upload mẫu (web) | [`useMetadataOps.ts`](../../packages/shared/hooks/media/useMetadataOps.ts) | Upload ảnh — copy shape cho sub |
| Lấy user hiện tại | `auth.UserFromContext(ctx)` → `(userID, isAdmin, ok)` | Xem [`browse.go:45`](../../backend/internal/handler/browse.go#L45) |

---

## ⚠️ Ba vấn đề tồn tại phải xử lý trong plan này

**1. `Delete()` không xoá file trên đĩa**
[`subtitle.go:116`](../../backend/internal/service/subtitle.go#L116) chỉ xoá row DB. Hiện tại chỉ rò rỉ file provider-download; khi mở cho mọi user upload thì đây thành lỗ rác thật sự trên NAS. → Phase 3.

**2. `DELETE /api/subtitles/{id}` đang là `RequireAdmin`**
[`server_routes.go:302`](../../backend/cmd/server/server_routes.go#L302). User upload nhầm sẽ không tự xoá được, phải nhờ admin. → Phase 3 nới thành *owner hoặc admin*.

**3. Encoding không phải UTF-8** 🇻🇳
Sub tiếng Việt tải từ web rất hay ở **CP1258 / Windows-1252 / UTF-8-BOM**. `SRTToVTT` không xử lý charset → hiển thị ra ký tự rác. Provider download né được vì API trả UTF-8; **upload thủ công thì không**. → Phase 2, task 2.4.

---

## Kiến trúc

### Lược đồ visibility — dùng `NULL` thay vì thêm cột `is_private`

```
uploaded_by IS NULL   → sub "công cộng": embedded, scanner quét ra, provider download
                        → mọi user đều thấy (giữ nguyên hành vi hiện tại)
uploaded_by = N       → sub riêng tư của user N
                        → chỉ user N + admin thấy
```

Không cần cột `is_private`. Mọi row cũ có `uploaded_by = NULL` nên **hành vi hiện tại không đổi** sau migration.

### Đường dẫn lưu file

```
{DataDir}/subtitles/uploaded/{media_file_id}/{uuid}.srt
```

Tách hẳn khỏi `{DataDir}/subtitles/{mediaID}/` (provider download) và `{DataDir}/subtitles/{mediaFileID}/` (cache extract embedded) để:
- Xoá an toàn: chỉ xoá file **nằm trong** `uploaded/` — mượn đúng pattern an toàn của `DownloadService.DeleteDownloadedFile`.
- Tên file `uuid` → không đụng unique index `idx_sub_external(media_file_id, file_path)`.

---

## Phase 0 — Migration & Model (0.5 ngày)

**Goal:** DB và struct sẵn sàng cho quyền sở hữu, chưa đổi hành vi gì.

### Tasks
1. **`migrate/047_subtitle_uploads.go`**
   ```sql
   ALTER TABLE subtitles ADD COLUMN uploaded_by INTEGER
       REFERENCES users(id) ON DELETE CASCADE;
   ALTER TABLE subtitles ADD COLUMN created_at TEXT DEFAULT '';
   CREATE INDEX idx_sub_uploaded_by ON subtitles(uploaded_by);
   ```
   `ON DELETE CASCADE` → xoá user thì sub riêng của họ biến mất theo (row DB; file đĩa dọn ở Phase 3 task 3.4).
2. Đăng ký vào [`registry.go`](../../backend/internal/database/migrate/registry.go) — migration cao nhất hiện tại là **046**.
3. **`model.Subtitle`**: thêm `UploadedBy *int64` (pointer để phân biệt NULL) + `CreatedAt string`.
4. **`repository/subtitle.go`**: cập nhật SELECT/INSERT columns cho 2 cột mới.

### Verify
- `go test ./internal/database/migrate/...` xanh (file `migrate_test.go` có assert danh sách bảng).
- `make dev` → migrate lên 047, `sqlite3 velox.db ".schema subtitles"` thấy 2 cột mới.
- **Regression:** mở 1 phim có sub sẵn → sub vẫn hiện bình thường (vì `uploaded_by` toàn NULL).

---

## Phase 1 — Privacy filtering (1.5 ngày) — ⚠️ phase rủi ro nhất

**Goal:** Bịt kín 3 chokepoint **trước khi** tính năng upload tồn tại, để không có cửa sổ thời gian nào sub riêng tư bị lộ.

### 3 chokepoint (thiếu 1 là rò rỉ)

| # | Vị trí | Ai gọi |
|---|---|---|
| 1 | [`subtitle.go:76 ListByMediaFile()`](../../backend/internal/service/subtitle.go#L76) | `GET /api/media-files/{id}/subtitles` |
| 2 | [`playback_info.go:111`](../../backend/internal/handler/playback_info.go#L111) | **WatchPage thực sự đọc từ đây** — rất dễ quên |
| 3 | [`subtitle.go:156 ServeContent()`](../../backend/internal/service/subtitle.go#L156) | Serve nội dung — đoán ID là đọc được nếu không chặn |

### Tasks
1. **Đổi signature (cố tình gây lỗi compile):**
   ```go
   func (s *SubtitleService) ListByMediaFile(
       ctx context.Context, mediaFileID, userID int64, isAdmin bool,
   ) ([]model.Subtitle, error)
   ```
   > **Vì sao đổi signature thay vì thêm hàm `ListVisibleByMediaFile` mới:** thêm hàm mới thì các call site cũ vẫn compile và **âm thầm rò rỉ**. Đổi signature bắt compiler chỉ ra đủ mọi call site. Đây là điểm mấu chốt an toàn của cả plan.
2. **SQL filter** trong repo:
   ```sql
   WHERE media_file_id = ?
     AND (uploaded_by IS NULL OR ? = 1 OR uploaded_by = ?)
   --                            ^isAdmin      ^userID
   ```
3. **`ServeContent` authorize:** thêm `userID`, `isAdmin`. Nếu `sub.UploadedBy != nil && *sub.UploadedBy != userID && !isAdmin` → trả `ErrNotFound` (**không** phải `403` — tránh lộ sự tồn tại của sub).
4. Sửa toàn bộ call site do compiler chỉ ra (ít nhất 3 chỗ ở trên) — handler lấy user qua `auth.UserFromContext(r.Context())`.
5. **Kiểm tra thủ công `filterPlayableSubtitles`** ([playback_tracks.go:119](../../backend/internal/handler/playback_tracks.go#L119)) chạy **sau** filter quyền, không phải trước.

### Verify (viết test trước, đây là bảo mật)
- `subtitle_test.go`: user A không thấy sub của user B ở cả `ListByMediaFile` **và** `ServeContent`.
- Admin thấy hết.
- Sub `uploaded_by IS NULL` → mọi user thấy.
- `GET .../subtitles/{id}/serve` với ID của sub người khác → **404**, không phải 403.
- `grep -rn "ListByMediaFile" backend/` → xác nhận **không còn** call site nào không truyền user.

---

## Phase 2 — Backend upload endpoint (1.5 ngày)

**Goal:** `POST /api/media/{id}/subtitles/upload` nhận file, validate, lưu, insert row gắn `uploaded_by`.

### Tasks
1. **Route** (đặt cạnh `download` cho nhất quán, **không** `RequireAdmin`):
   ```go
   mux.HandleFunc("POST /api/media/{id}/subtitles/upload", app.handlers.subtitleUpload.Upload)
   ```
2. **Handler** `handler/subtitle_upload.go` — theo mẫu [`metadata.go:315`](../../backend/internal/handler/metadata.go#L315):
   - `http.MaxBytesReader(w, r.Body, 2<<20)` — sub `.srt` hiếm khi quá 200KB, 2MB đã rất rộng rãi.
   - Form fields: `file` (bắt buộc), `language` (bắt buộc), `title` (tuỳ chọn), `is_forced`, `is_sdh`.
3. **Validate — 4 lớp, theo thứ tự rẻ → đắt:**
   | Lớp | Cách làm | Từ chối khi |
   |---|---|---|
   | Đuôi file | whitelist `.srt` / `.vtt` | ngoài whitelist |
   | Kích thước | `MaxBytesReader` | > 2MB |
   | Không phải HTML | `looksLikeHTMLDocument()` **dùng lại** | trả trang lỗi/captcha |
   | Có cue thật | tách phần parse của `analyzeSubtitleTiming()` ra nhận `[]byte` | 0 cue → file không phải sub |

   > Task phụ: refactor `analyzeSubtitleTiming(path string)` → `analyzeSubtitleTimingBytes(data []byte)`, giữ wrapper cũ theo path. Cần vì lúc validate ta có bytes trong RAM, chưa ghi đĩa.
4. **Chuẩn hoá encoding về UTF-8** ← vấn đề 🇻🇳 nêu ở trên
   - Cắt BOM (`EF BB BF`).
   - `utf8.Valid(data)` → nếu hợp lệ, giữ nguyên.
   - Nếu không → decode bằng `golang.org/x/text/encoding/charmap` (thử `Windows1258` rồi `Windows1252`), chọn kết quả `utf8.Valid`.
   - Không nhận diện được → **từ chối** kèm thông báo rõ: `"file không phải UTF-8, hãy lưu lại dạng UTF-8"`. Thà báo lỗi rõ còn hơn lưu ký tự rác.
   - `golang.org/x/text` đã nằm trong module graph (dependency gián tiếp) — kiểm tra `go.mod` trước, nếu chưa direct thì `go get`.
5. **Quota chống spam** (bắt buộc vì mọi user upload được): tối đa **5** sub / (user, media_file). Vượt → `429` kèm thông báo tiếng Việt.
6. **Lưu + insert**: `{DataDir}/subtitles/uploaded/{media_file_id}/{uuid}.srt`, set `UploadedBy = &userID`, `CreatedAt = time.Now().UTC().Format(time.RFC3339)`, `IsEmbedded = false`, `StreamIndex = -1`, `IsDefault = false`.
7. **Rollback khi insert DB fail**: xoá file vừa ghi — đúng pattern [`metadata.go:349`](../../backend/internal/handler/metadata.go#L349).

### Verify
- `curl -F "file=@sub.srt" -F "language=vi"` → `200` + JSON subtitle.
- Upload file `.exe` đổi tên `.srt` → `400`.
- Upload trang HTML → `400`.
- Upload file CP1258 → nội dung serve ra hiển thị tiếng Việt đúng dấu.
- Upload lần thứ 6 cùng 1 phim → `429`.
- Test insert lỗi → thư mục `uploaded/` không còn file mồ côi.

---

## Phase 3 — Xoá & quyền sở hữu (0.5 ngày)

**Goal:** Vá 2 lỗ hiện có; user tự xoá được sub của mình.

### Tasks
1. **Nới `DELETE /api/subtitles/{id}`**: bỏ `RequireAdmin`, chuyển kiểm tra vào handler — cho phép nếu `isAdmin` **hoặc** `sub.UploadedBy == userID`. Sub `uploaded_by IS NULL` vẫn **chỉ admin** xoá được (giữ nguyên hành vi cũ với sub hệ thống).
2. **Xoá file trên đĩa** trong `SubtitleService.Delete()` — chỉ khi:
   - `IsEmbedded == false`, **và**
   - `filepath.Clean(FilePath)` nằm **trong** `{DataDir}/subtitles/uploaded/`
   
   Bảo vệ tuyệt đối không xoá nhầm file gốc trong thư viện — copy đúng tinh thần `DeleteDownloadedFile`.
3. **Xoá row DB trước, file sau**: DB fail thì không mất file.
4. **Dọn khi xoá user**: `ON DELETE CASCADE` đã lo row DB; thêm bước xoá thư mục file trong luồng delete user (tìm `uploaded_by = ?` trước khi cascade, hoặc quét mồ côi). *Nếu muốn gọn có thể hoãn sang task riêng — nhưng phải ghi vào pending, đừng để quên.*

### Verify
- User A xoá sub của mình → `200`, file biến mất khỏi đĩa.
- User A xoá sub của user B → `404`.
- User thường xoá sub embedded/scanner → `403`.
- **Test an toàn quan trọng:** subtitle có `file_path` trỏ tới file phim thật trong thư viện → gọi Delete → **file phim vẫn còn**.

---

## Phase 4 — Webapp UI (2 ngày) → Desktop có luôn

**Goal:** Upload được từ 2 chỗ, dùng chung 1 modal.

### Tasks
1. **Hook** `packages/shared/hooks/media/useSubtitleUpload.ts` — copy shape từ [`useMetadataOps.ts`](../../packages/shared/hooks/media/useMetadataOps.ts). `FormData` + `fetchWithAuth` (đã hỗ trợ multipart). Invalidate query playback-info + subtitle list khi xong.
2. **`SubtitleUploadModal.tsx`**: chọn file (drag-drop + click), dropdown ngôn ngữ (dùng lại list ngôn ngữ của [`SubtitleSearchModal.tsx`](../../webapp/src/components/SubtitleSearchModal.tsx)), ô tên tuỳ chọn, checkbox forced/SDH, trạng thái đang tải + lỗi.
3. **Entry 1 — [`SubtitlePicker.tsx`](../../webapp/src/components/SubtitlePicker.tsx#L147)**: thêm nút "Tải sub lên" cạnh nút tìm sub online đã có. Upload xong → tự chọn luôn track vừa lên.
4. **Entry 2 — MediaDetailPage / EpisodeCard**: thêm mục vào `ActionMenu` đã có sẵn.
5. **Hiển thị nhãn**: sub `uploaded_by != null` gắn badge "Của bạn" + nút xoá trong SubtitlePicker.
6. **Toast lỗi**: dùng `Toast.error(msg, detail)` — tham số `detail` đã có sẵn.

### Verify
- Upload từ WatchPage khi đang xem → sub xuất hiện và chọn được **không cần reload**.
- Upload từ trang chi tiết → vào xem thấy sub trong danh sách.
- Đăng nhập user khác → **không** thấy sub đó.
- File sai định dạng → toast báo lỗi rõ ràng, không crash.

---

## Phase 5 — Android (1.5 ngày)

**Goal:** Ngang tính năng với web trên app điện thoại.

> ⚠️ **Chưa có tiền lệ multipart trong Android app** — `grep` toàn bộ `VeloxApi.kt` không có `@Multipart` nào. Đây là phần setup mới thật sự, không phải copy-paste.

### Tasks
1. **[`VeloxApi.kt`](../../android/app/src/main/java/com/velox/app/data/api/VeloxApi.kt)** — thêm (đặt cạnh `subtitles/download` ở dòng ~505):
   ```kotlin
   @Multipart
   @POST("media/{id}/subtitles/upload")
   suspend fun uploadSubtitle(
       @Path("id") mediaId: Int,
       @Part file: MultipartBody.Part,
       @Part("language") language: RequestBody,
       @Part("title") title: RequestBody?,
   ): Response<SubtitleDto>
   ```
2. **SAF picker**: `ActivityResultContracts.GetContent()` lọc mime `application/x-subrip`, `text/vtt`, `text/plain` (nhiều file manager gán `.srt` thành `text/plain` → **phải** để `text/plain` trong danh sách, nếu không sẽ không chọn được file).
3. **Content URI → RequestBody**: `contentResolver.openInputStream(uri).readBytes().toRequestBody()`. Lấy tên file qua `DocumentFile.fromSingleUri(...).name`.
4. **UI**: mục "Tải sub lên" trong [`SubtitleMenuPopup.kt`](../../android/app/src/main/java/com/velox/app/presentation/ui/components/SubtitleMenuPopup.kt) + `MediaDetailScreen` / `SeriesDetailScreen`.
5. **Repository + ViewModel** theo Clean Architecture: `SubtitleRepository.uploadSubtitle()` → use case → ViewModel state (`isUploading`, `error`).
6. **Android TV**: **bỏ qua upload** — không có file manager, remote gõ đường dẫn là ác mộng UX. TV chỉ *xem* sub đã upload từ máy khác. Ghi rõ quyết định này vào code comment.

### Verify
- Chọn `.srt` từ Downloads → upload thành công → phát được.
- Xoay màn hình giữa lúc upload → không mất state, không crash.
- `./gradlew build` xanh (gồm cả detekt + ktlint).

---

## Phase 6 — Test, Desktop smoke-test & tài liệu (1 ngày)

### Tasks
1. **Backend test** (nặng nhất ở phần quyền):
   - `handler/subtitle_upload_test.go`: 4 lớp validate, quota, rollback.
   - `service/subtitle_test.go`: ma trận visibility (owner / user khác / admin / sub NULL).
   - `service/subtitle_test.go`: an toàn xoá file (không xoá ngoài `uploaded/`).
2. **Desktop smoke-test** (không code, chỉ chạy thử):
   - `npm run build` webapp → `desktop/dist/` → `cargo tauri dev`.
   - Upload trong WatchPage → xác nhận mpv `sub-add` bắt được sub và hiện đúng.
   - Xác nhận `<input type="file">` mở được native dialog trên macOS.
3. **Tài liệu**: cập nhật `docs/database-design.md` (2 cột mới + lược đồ visibility), thêm mục API vào README/CHANGELOG.
4. **Cập nhật `.brain/`** qua `/save-brain`.

### Verify
- `cd backend && make test` xanh.
- `cd backend && make lint` sạch.
- `cd webapp && npm run build && npm run lint` xanh.
- `cd android && ./gradlew build` xanh.

---

## Ước lượng

| Phase | Nội dung | Thời gian |
|---|---|---|
| 0 | Migration & model | 0.5 ngày |
| 1 | **Privacy filtering** ⚠️ | 1.5 ngày |
| 2 | Backend upload | 1.5 ngày |
| 3 | Xoá & quyền sở hữu | 0.5 ngày |
| 4 | Webapp UI (→ Desktop free) | 2 ngày |
| 5 | Android | 1.5 ngày |
| 6 | Test + docs | 1 ngày |
| | **Tổng** | **~8.5 ngày** |

**Mốc ship được sớm nhất:** hết Phase 4 (~6 ngày) đã dùng được trên Web + Desktop. Android bổ sung sau cũng được.

---

## Rủi ro

| Rủi ro | Mức | Cách chặn |
|---|---|---|
| Rò rỉ sub riêng tư do sót call site | 🔴 Cao | Đổi signature để compiler bắt lỗi; làm Phase 1 **trước** Phase 2 |
| Sub tiếng Việt hiện ký tự rác | 🟡 Vừa | Phase 2 task 2.4 — chuẩn hoá encoding, từ chối rõ ràng khi không đoán được |
| Xoá nhầm file phim gốc | 🔴 Cao | Chỉ xoá file nằm trong `uploaded/`; có test riêng cho tình huống này |
| Upload lạm dụng làm đầy NAS | 🟢 Thấp | Giới hạn 2MB + quota 5 sub/media/user |
| Android multipart setup phát sinh | 🟡 Vừa | Không có tiền lệ trong repo — đã tính dư giờ ở Phase 5 |

---

## Câu hỏi để mở

1. **Chia sẻ sub:** có cần nút "chia sẻ cho mọi người" để user gợi ý sub tốt lên thành công cộng (`uploaded_by = NULL`) không? Hiện plan **không** làm — nếu cần thì thêm 1 endpoint admin-approve.
2. **Dọn sub mồ côi:** khi xoá user, file trên đĩa xử lý ở Phase 3 task 3.4. Có muốn tách thành scheduled task riêng (repo đã có hạ tầng scheduler) không?
3. **Sub cho cloud media:** media trên cloud có `media_file_id` bình thường nên upload chạy được. Chưa kiểm tra kỹ luồng `resolveFilePath` cho cloud — cần xác nhận ở Phase 2.
