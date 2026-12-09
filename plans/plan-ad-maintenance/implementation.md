# Plan AD — Bảo trì sau v0.3.0: dọn rò rỉ, nâng thư viện, trả nợ lỗi cũ

**Goal:** Gom hết việc tồn sau v0.3.0 (rà ngày 2026-12-09) thành 5 đợt, mỗi đợt test xong mới sang đợt sau. Phát hành 2 lần: **v0.3.1** (server + web, sau đợt 1–2) và **v0.4.0** (Android + desktop, sau đợt 3–4).

**Trạng thái:** 🚧 Đang làm. Anh chọn "lên plan làm hết" rồi "chốt theo đề xuất của em, làm đi" (2026-12-09): Q1–Q6 theo cột "Em đề xuất".

**Tiến độ:**
- ✅ Đợt 1 xong 2026-12-09 (commit eac8e93…7d974a5), đang chạy trên NAS (`velox:0.3.0-ad1`): `data/hls` 15 GB → 0, ffmpeg 8.1.3 + VAAPI chạy (tonemap 4K→1080p h264_vaapi). Quay lại: image `velox:0.3.0-release` + `data/velox-backup-20261209-124924-pre-0.3.0-ad1.db`.
  - 1.1 làm khác plan một chút: `Session.Close` xoá file của phiên, server khởi động thì xoá sạch `data/hls` (phiên cũ không sống qua restart) thay cho job dọn hằng giờ.
  - 1.5: mật khẩu keystore đã đổi, nằm trong `~/.config/velox/keystore.env` (ngoài git, quyền 600); chứng chỉ giữ nguyên `ba68a584…6585c`.
  - 1.7: golangci-lint v2.15.0 chạy được: 130 lỗi (errcheck 32, govet 50, unused 22, misspell 12, staticcheck 10, sqlclosecheck 2, gofmt 1, ineffassign 1).
- ⚠️ Sự cố 2026-12-09 12:49–13:06: bản `0.3.0-ad1` làm web hỏng mọi trang ("reading 'useCallback'"): pnpm cài cho `packages/shared` một React 19.2.4 riêng, bundle có 2 bản React. Đã quay NAS về `velox:0.3.0-release`; sửa bằng `resolve.dedupe` trong `webapp/vite.config.ts` (398e84b), đã kiểm tra trên trình duyệt.
- ✅ **v0.3.1 phát hành 2026-12-09** (tag 7b4bebd): Docker Hub + GHCR + APK qua CI, 5 bộ cài desktop + Homebrew tay. NAS chạy 0.3.1 từ 15:12 (migration 057), web kiểm tra trên trình duyệt. Quay lại: image `velox:0.3.0-release` + `data/velox-backup-20261209-151250-pre-0.3.1.db`.
- ✅ 5.1 (15:20): NAS còn 3 bản DB mới nhất + image 0.3.1/0.3.0, trống thêm 6 GB. ✅ 5.3 README (68379cb).
- ✅ Đợt 2:
  - ✅ 2.1 (e8c5037): trickplay bắt đăng nhập + quyền thư viện (link sprite kèm `api_key` 2 giờ); playlist ẩn bài của thư viện bị thu quyền; thông báo quét/watcher chỉ gửi người thấy thư viện; dừng phiên không kèm `ssid` chỉ admin; thư viện lạ → 400. Ảnh poster (`/api/images/*`) vẫn công khai: Android/TV/cast tải ảnh không kèm token, chặn thì hỏng ảnh các bản app đã cài.
  - ✅ 2.2 (8f8638f): DB NAS chỉ còn 1 dòng mồ côi (`user_data` của phim xoá tháng 4 bằng sqlite3 không bật FK; 120 `media_files` đã hết từ trước). App luôn bật FK nên không có lỗi gốc trong code. Migration 057 dọn, chạy thử trên bản sao DB NAS: `foreign_key_check` sạch.
  - ✅ 2.3 phần chuyển mã (64e00c4): `-force_key_frames expr:gte(t,n_forced*6)`, trên NAS (VAAPI, HDR) segment đều 6,000 s (trước: 10/5/5/5/5/10). Phần copy (Android lệch tối đa 1 GOP khi phiên copy bắt đầu giữa phim) chuyển sang đợt 3: server ghi `#EXT-X-PROGRAM-DATE-TIME` theo keyframe thật, Android đọc để tính offset. Web (hls.js dùng PTS) và desktop (mpv dùng PTS) không bị.
  - ✅ 2.4 lint (966b3ce): 220 → 0. Kèm 2 lỗi tìm thấy khi test: quét thư viện cloud không thêm file mới (9ffc8a9), máy AMD chọn QSV nên mọi lần chuyển mã hỏng (f3aa829).
  - ✅ 2.5 (d8dff40): (a) Add User không tên hiển thị → dùng username; (b) thanh A–Z vừa màn 320×568, không bị mini player che; (c) bộ lọc/đếm/tiêu đề Phim/Series có tiếng Việt (web; Android ở đợt 3); (d) mọi hộp xác nhận đều `await` (desktop); (e) nhớ Phim/Series sau khi mở lại (web; Android ở đợt 3).
- ✅ Đợt 3:
  - ✅ Phần F (4263a13): J04/J11/J14/J17/J18 qua.
  - ✅ HLS copy giữa phim (0be94a0, 193d699): thay cho `PROGRAM-DATE-TIME`, server ghi `#EXT-X-VELOX-SESSION-START` (giây của keyframe đầu) sau `#EXT-X-MAP`, segment fMP4 có tfdt thật (`frag_discont`), audio bắt đầu cùng keyframe với video (`-noaccurate_seek`). Android và web tính vị trí theo thẻ đó. Emulator: hình, giờ trên app, tiến độ lưu khớp nhau trong 0,1 s (tiếp tục xem, tua, phiên mới); web 1:11.958 ↔ 1:11, còn lại đúng. Còn hở: file MPEG-TS (không có mục lục tua) audio có thể bắt đầu trước keyframe vài giây.
  - ✅ 3.3 Android (afc73cc): ô server không còn `/api/`, thời lượng phim lấy từ file, nhớ Phim/Series, bộ lọc tiếng Việt. Đã kiểm tra trên emulator.
  - ✅ 3.2 Google TV (9711233): menu thêm Phim lẻ/Phim bộ/Cài đặt (mở trang thì focus ở đúng mục của nó); Cài đặt có đăng xuất (= đổi server), ngôn ngữ (lưu riêng cho TV, đăng xuất không mất), kiểm tra cập nhật; mở app báo bản mới (mỗi bản 1 lần, bản bắt buộc không tắt được); mọi chữ TV có tiếng Việt; quay lại từ trình phát focus về tập vừa xem. T01–T14 qua trên emulator. Để lại: vài chỗ focus nhỏ (lưới phim bấm phải ở poster cuối nhảy lên nút sắp xếp, menu trình phát mở ở "Tắt"), nhãn "Original" của server chưa dịch, Home điện thoại còn "Nm remaining".
  - ✅ 3.1 nâng thư viện Android (9bfff58…e150cfe): AGP 9.5, Gradle 9.9, Kotlin 2.4, KSP2, Hilt 2.61, Compose BOM 2026.12 (Material3 1.5), TV 1.1, Media3 1.11, Cast 23, Retrofit 3, OkHttp 5, compileSdk 37.1 (targetSdk giữ 35). Build, test, lint, detekt, R8 qua; APK release ký đúng chứng chỉ. Coil giữ 2 (Coil 3 phải viết lại phần tải ảnh). J01–J23, T01–T10 và bản release (R8) qua trên emulator. Lỗi cũ thấy khi test (có cả trước khi nâng): app không có nút Cast (thiếu Cast options provider), chọn 360p trên phim dài vẫn phát file gốc, tên tab dưới cùng chưa dịch.
- ✅ **v0.4.0 phát hành 2026-12-09** (tag 18f9676), hoàn toàn từ CI: Docker Hub + GHCR (amd64/arm64) + APK (400, không bắt buộc, migration 058) + 5 bộ cài desktop + ghi chú từ CHANGELOG + Homebrew 0.4.0. Bản Windows build được (sửa crate `windows` 0.62 sau Tauri 2.12) nhưng chưa chạy thử trên máy Windows. NAS chưa lên 0.4.0.
- ✅ Đợt 4:
  - ✅ 4.1 Tauri 2.12.7 (3896f2a): click + D1–D15 qua. D4 chập chờn cả ở 0.3.1 (bấm khi trình phát còn trượt lên); đã sửa `e2e.py`, D1–D15 qua 3 lần liền; D15 hỏng do server test chọn VAAPI trên PC này (chạy với `VELOX_HW_ACCEL=none` thì qua).
  - ✅ 4.3 (ce492aa): `scripts/release-desktop.sh` + job `desktop` trong `release.yml`; Mac qua SSH (`MAC_HOST` trong `~/.config/velox/release.env`). Phần Mac đã chạy thử từ HEAD: ra dmg, không phải vá tay.
  - ✅ 4.2: libmpv Mac build lại không có libbluray (libass build lại cho libunibreak 8), kèm bản sao 36 thư viện Homebrew nó cần trong `libmpv/lib` (Homebrew đổi phiên bản cũng không hỏng). App trong dmg: 37 thư viện, không thiếu `@rpath` nào, libmpv nạp + khởi động được, chữ ký hợp lệ.
  - ✅ 4.4: cask trong tap đã có đường dẫn `org.ohmyoops.velox.desktop` từ 0.3.0, không cần sửa.

**Hiện trạng NAS lúc rà:** v0.3.0, CPU 0,1%, RAM ~100 MB, 0 lỗi trong 24 giờ. `data/` 19 GB, trong đó `data/hls` 15,7 GB toàn file cũ (tháng 4 → 21/10).

---

## Cần anh chốt trước khi làm

| # | Câu hỏi | Em đề xuất |
|---|---|---|
| Q1 | Image server lên ffmpeg 8 (`jellyfin-ffmpeg8`) thay cho 7? | Có, nếu VAAPI trên NAS chạy được (test ở 1.4). Không được thì giữ 7 |
| Q2 | Đổi mật khẩu keystore Android (đang lộ trong repo public)? | Có. Đổi bằng `keytool -storepasswd/-keypasswd` trên cả 2 bản keystore, chứng chỉ giữ nguyên nên app vẫn cập nhật bình thường |
| Q3 | Google TV làm thêm những gì? (cài đặt, đăng xuất/đổi server, thông báo cập nhật, duyệt Phim/Series, Nhạc, chữ tiếng Việt) | Làm: đăng xuất/đổi server, thông báo cập nhật, chữ tiếng Việt, duyệt Phim/Series. Nhạc trên TV để sau |
| Q4 | Phần F (màn nhạc tablet dựng đứng, chưa commit từ 14/11) đã xong chưa? | Em test lại J04/J11/J14/J17/J18; ổn thì đưa vào v0.4.0 |
| Q5 | Nhớ lựa chọn Phim/Series sau khi mở lại app (hồi 06/10 em đã đề xuất, anh chưa chốt)? | Có, việc nhỏ |
| Q6 | NAS giữ bao nhiêu bản sao lưu DB và image cũ? | Giữ 3 bản DB mới nhất + image bản trước để quay lại |

---

## Đợt 1 — Server: dọn rò rỉ, nâng thư viện, Dockerfile (→ v0.3.1)

| # | Việc | Chi tiết | Kiểm tra |
|---|---|---|---|
| 1.1 | **Rò file HLS v2** | `Session.Close()` (`transcoder/stream_session.go:63`) chỉ dừng ffmpeg, không xoá segment `<prefix>*` trong `data/hls/<mediaID>/`. Job `transcode-cleanup` (`server_runtime.go:169`) chỉ quét `data/transcode`. Sửa: Close xoá file của phiên (khi không còn phiên khác cùng prefix); thêm `data/hls` vào job dọn hằng giờ (thư mục không đổi > 2 giờ và không có phiên đang chạy). Sau deploy, NAS tự dọn 15,7 GB | Unit test: Close xoá file, dọn bỏ qua phiên đang chạy. W23/W24/D15. Trên NAS: `du -sh data/hls` về gần 0 |
| 1.2 | Go deps | `x/crypto` 0.48→0.60 (bcrypt), `jwt/v5` 5.4, `go-sqlite3` 1.14.53, `fsnotify` 1.10, `x/text`, `x/time`, `x/image`, `testify` | `go test ./...`, `go vet` |
| 1.3 | Web deps có lỗ hổng | `react-router` 7.13→7.x mới nhất (nhiều cảnh báo cao), `i18next`→≥26.3.4 (đổi major, đọc changelog), `@tailwindcss/vite`/vite/postcss (chỉ lúc build), tanstack-query, hls.js 1.7. Plugin Tauri phía JS để đợt 4 (phải đi cùng crate Rust) | `pnpm audit --prod` sạch cảnh báo cao, `npm run build` + lint, W1–W24 |
| 1.4 | Dockerfile | `golang:1.24` → `golang:1.26` (hết tải toolchain mỗi lần build); `node:22-bullseye-slim` → bookworm; ffmpeg 8 theo Q1 | Build amd64+arm64; trên NAS: phát thử 1 phim phải chuyển mã (VAAPI, log có `h264_vaapi`/`hevc_vaapi`), 1 phim DV |
| 1.5 | Mật khẩu keystore | Đọc `VELOX_KEYSTORE_PASSWORD`/`VELOX_KEY_PASSWORD` từ env hoặc `~/.config/velox/keystore.properties` (ngoài git) thay vì ghi cứng trong `build.gradle.kts`; đổi mật khẩu theo Q2; cập nhật `release.sh` + runner | `assembleRelease` trên runner, `apksigner` vẫn ra chứng chỉ `ba68a584…6585c` |
| 1.6 | CI | `actions/checkout@v4` → v5 (cảnh báo Node 20) | Lần release sau không còn cảnh báo |
| 1.7 | golangci-lint hỏng | Bản trong `~/go/bin` cũ hơn Go hệ thống (lỗi "export data version 5") → cài lại bản mới | `golangci-lint run` chạy được, ra số lỗi thật |

## Đợt 2 — Server + web: lỗ hổng phân quyền, dữ liệu, lỗi cũ (→ v0.3.1)

| # | Việc | Chi tiết | Kiểm tra |
|---|---|---|---|
| 2.1 | Phân quyền thư viện còn hở | (a) route ảnh + trickplay không kiểm tra quyền; (b) thông báo quét thư viện gửi mọi user; (c) bài trong playlist từ thư viện bị thu hồi vẫn hiện; (d) `PUT /api/users/{id}/library-access` với ID lạ → 500 (phải 400); (e) `DELETE /api/stream/by-id/{id}/session` dừng được phiên người khác. Ảnh: kiểm tra qua `api_key`/token nhưng không làm hỏng ảnh trên Android/TV/cast | Thêm ca vào `cmd/server/library_access_test.go`; W9 |
| 2.2 | 121 dòng mồ côi trong DB | 120 `media_files`→media, 1 `user_data`→media. Tìm vì sao xoá media không kéo theo (FK tắt ở đâu đó?), sửa gốc, migration dọn | Migration chạy thử trên bản sao DB NAS: 0 dòng mồ côi; `PRAGMA foreign_key_check` sạch |
| 2.3 | Segment HLS dài không đều | Chế độ chuyển mã: ép keyframe mỗi 6 giây (`-force_key_frames expr:gte(t,n_forced*6)`) cho đúng lưới client giả định. Chế độ copy: không ép được → client dùng EXTINF thật khi tính vị trí (xem lại web/Android/desktop) | D15, W23 + ca mới: tua trong phiên copy lệch ≤ 1 giây |
| 2.4 | Lint ~130 lỗi cũ | Sau 1.7: sửa theo nhóm, không đổi hành vi | `golangci-lint run` = 0 |
| 2.5 | Lỗi web cũ | (a) Add User không bắt Display Name → báo lỗi chung chung (làm hỏng W9/W13); (b) 320px: thanh A–Z trên /movies bị mini player che U–Z; (c) bộ lọc/đếm Phim/Series còn tiếng Anh (web + Android); (d) desktop: hộp xác nhận xoá playlist/xoá lịch sử/đăng xuất không chờ người dùng bấm; (e) nhớ lựa chọn Phim/Series (Q5) | W9, W13, W21, W22 + ca mới |

**Phát hành v0.3.1** sau đợt 1–2: server + web (desktop nhúng web nên build lại bộ cài desktop; Android không đổi → không seed app_versions mới, hoặc seed lại 0.3.0). Deploy NAS theo quy trình cũ (chạy thử migration trên bản sao DB, giữ image + DB để quay lại).

## Đợt 3 — Android (→ v0.4.0)

| # | Việc | Chi tiết | Kiểm tra |
|---|---|---|---|
| 3.1 | Nâng nền | Media3 1.4.1 → 1.8.x (nhiều sửa lỗi phát), Kotlin 2.0.21 → 2.2.x, AGP 8.7.3 → 8.13.x, Compose BOM, Hilt, coroutines, serialization. Từng bước một, build + test sau mỗi bước | `./gradlew build`, J01–J23 trên emulator, T01–T10 trên `Velox_GoogleTV`, phát thử trên tablet thật (DV, HLS, đổi audio) |
| 3.2 | Google TV (theo Q3) | (a) Back từ tập phim về trang series: focus về đúng tập vừa xem + cập nhật thanh tiến độ; (b) đăng xuất / đổi server; (c) thông báo cập nhật (hiện chỉ có ở `MainActivity`); (d) duyệt Phim/Series; (e) chuyển chữ cứng tiếng Anh sang `strings.xml` (vi + en) | T01–T10 + T11–T14 mới |
| 3.3 | Lỗi Android cũ | (a) đăng xuất điền sẵn URL có `/api/`; (b) trang chi tiết trên điện thoại không hiện thời lượng (`media.duration` null → dùng `primaryFile.duration` như TV); (c) phiên HLS copy bắt đầu giữa phim lệch tối đa 1 GOP: server ghi `#EXT-X-PROGRAM-DATE-TIME` theo keyframe thật, Android tính offset từ đó (chuyển từ 2.3); (d) nhớ Phim/Series + chữ tiếng Việt bộ lọc (Q5, 2.5c/e phía Android) | J09 + ca mới |
| 3.4 | Phần F (Q4) | Test lại 5 journey đã sửa; ổn thì commit riêng | J04, J11, J14, J17, J18 |

## Đợt 4 — Desktop + quy trình phát hành (→ v0.4.0)

| # | Việc | Chi tiết | Kiểm tra |
|---|---|---|---|
| 4.1 | Tauri | Crate Rust + plugin JS (deep-link, dialog, opener, store, updater) nâng cùng lúc cho khớp phiên bản | `cargo test --lib`, click-check, D1–D15 |
| 4.2 | libmpv cho Mac | Build lại với `-Dlibbluray=disabled`, kèm đủ brotli/unibreak (hoặc link tĩnh), để `bundle-mac-libs.sh` không còn thiếu thư viện → hết vá tay mỗi lần phát hành | `otool` không còn `@rpath` thiếu; app mở được trên Mac |
| 4.3 | Bộ cài desktop vào CI | Runner build Linux + Windows (podman, như script hiện tại); Mac build qua SSH (kiểu shotr/auto-sync, `MAC_HOST` trong `~/.config/velox/release.env`, Mac tắt thì job lỗi → bật Mac rồi chạy lại); tạo DMG, tải 6 file lên Release, thay nội dung bằng CHANGELOG, chạy `bump.yml` của tap | Phát hành v0.4.0 hoàn toàn từ tag, không còn bước tay |
| 4.4 | Cask Homebrew | `zap` thêm đường dẫn của bundle id mới `org.ohmyoops.velox.desktop` (giữ đường dẫn cũ) — sửa ở repo `oh-my-oops/homebrew-tap` | `brew audit --cask velox` |

## Đợt 5 — Dọn dẹp (làm xen kẽ được)

| # | Việc | Ai |
|---|---|---|
| 5.1 | NAS: xoá bản sao lưu DB cũ và image test cũ theo Q6 (đang 18 bản DB 384 MB, ~10 image) | Em, sau khi anh chốt Q6 |
| 5.2 | Bật GHCR `ghcr.io/oh-my-oops/velox` sang Public (API không đổi được) | **Anh**, trên GitHub |
| 5.3 | README: thêm `ghcr.io/oh-my-oops/velox`, tên package mới, link repo mới | Em |
| 5.4 | `docs/automation-tests.md`: thêm ca mới của mỗi đợt | Em, trong từng đợt |

---

## Thứ tự & ước lượng

1. Đợt 1 (1–2 buổi) → deploy NAS thử → đợt 2 (2–3 buổi) → **v0.3.1**.
2. Đợt 3 (3–4 buổi, nâng Media3 + TV là phần lớn) và đợt 4 (1–2 buổi) → **v0.4.0**.
3. Đợt 5 làm xen kẽ.

Mỗi đợt: commit theo nhóm việc, test catalog liên quan (W/J/T/D) trước khi báo xong, không đụng phần F cho tới 3.4.
