# Plan AC — Nhạc trên app desktop giống Android

**Goal:** App desktop (Mac, Windows, Linux) có 2 tính năng nhạc mà hiện chỉ Android có: tải nhạc về máy để nghe không cần server, và Audio Lab (EQ, crossfeed, cân bằng, mono) lưu riêng cho từng thiết bị nghe.

**Trạng thái:** ✅ Xong (2026-10-06), commit 5931646 + ce876c2 trên nhánh `refactor/api-envelope` (chưa push). Còn cài bản Windows khi máy bật.

**Người dùng đã chọn (2026-10-06):** "port cho giống luôn" — làm giống bản Android (plan AA, phần 6 và 8).

---

## Decisions locked

| Quyết định | Chốt | Lý do |
|---|---|---|
| **Platform** | Chỉ app desktop. Web trên trình duyệt giữ nguyên | Trình duyệt không ghi file ra máy được và không biết đang phát ra thiết bị nào |
| **Tải: ai làm gì** | Web (trong app) giữ danh sách bài tải, hàng đợi, đăng nhập. Rust chỉ tải từng file, xoá file, phát file | Web đã có stream URL + `api_key`. Refresh token chỉ dùng được một lần nên Rust không được tự làm mới token |
| **Tải: nơi lưu** | File nhạc trong `<app local data>/music/` (Linux `~/.local/share/com.velox.desktop/music`, Mac `~/Library/Application Support/com.velox.desktop/music`, Windows `%LOCALAPPDATA%\com.velox.desktop\music`). Danh sách bài (kèm thông tin bài) trong localStorage `velox-music-downloads` | Mở app: đối chiếu danh sách với file trên đĩa. File mất → bỏ bài khỏi danh sách; file thừa hoặc `.part` dở → xoá |
| **Tải: cách tải** | 2 bài cùng lúc. `?format=flac` chỉ khi webview không phát được file gốc (giống lúc nghe online). Ghi ra `.part`, xong mới đổi tên. Tắt app giữa chừng → lần mở sau tải lại bài đó từ đầu. Lỗi mạng → "Tải lỗi" + Thử lại | Android chờ có mạng rồi tự tải tiếp; desktop không có dịch vụ nền nên để người dùng bấm Thử lại |
| **Tải: chủ sở hữu** | Giống Android: bản tải thuộc `{userId}@{server}`. User khác không thấy, đăng xuất không xoá, chỉ tải bài của user đang đăng nhập | Phiên hết hạn lúc đi xa không làm mất nhạc đã tải |
| **Phát bản đã tải** | Rust mở server HTTP nhỏ chỉ trên `127.0.0.1` (cổng ngẫu nhiên): `http://127.0.0.1:<port>/<token>/<file>`, token ngẫu nhiên mỗi lần mở app. Có Range, Content-Type theo đuôi file, CORS. Bài đã tải phát từ máy cả khi có mạng. File hỏng → tự chuyển sang stream FLAC từ server | Không dùng scheme riêng (`velox-music://`) hay asset protocol của Tauri: WebKitGTK chỉ phát `<audio>` qua http(s) và blob (e2e D10: scheme riêng fetch được nhưng `<audio>` lỗi 4). Một cách cho cả 3 hệ điều hành |
| **Mở app khi mất mạng** | Có bài đã tải mà không gọi được `/api/health` trong 5 giây → vào thẳng Nhạc → tab "Đã tải", có dòng "Không kết nối được máy chủ. Nhạc đã tải vẫn phát được." + Thử lại | Giống Splash của Android |
| **Giao diện tải** | Giống Android: nút tải ở album và playlist (chưa tải / vòng tiến độ / đã tải; bấm lúc đang tải hoặc đã tải → hỏi rồi xoá hết); menu ⋮ của bài: Tải về / Xoá bản tải (không hỏi); dấu trạng thái cạnh thời lượng; tab "Đã tải" trong trang Nhạc (chỉ desktop): dòng đang tải + Dừng (hỏi), dòng tải lỗi + Thử lại, "N bài · dung lượng" + Phát/Trộn, nhóm theo album (menu: Đến album, Xoá bản tải có hỏi) | |
| **Đường tín hiệu** | Luồng: "Bản đã tải" khi phát từ máy. Đầu ra: tên thiết bị đang phát | Giống Android |
| **Thiết bị nghe: nhận biết** | Rust đọc thiết bị ra mặc định của hệ điều hành mỗi 2 giây, báo web khi đổi. Linux: `pactl` (sink mặc định + port đang dùng, nên loa và tai nghe cắm jack là 2 thiết bị); Mac: CoreAudio (thiết bị ra mặc định + data source); Windows: MMDevice (endpoint mặc định) | Âm thanh của webview đi ra thiết bị mặc định |
| **Thiết bị nghe: lưu gì** | Giống Android. Mỗi thiết bị một bộ: EQ (bật/tắt, kiểu, 10 băng, tai nghe AutoEQ), crossfeed, cân bằng, mono. Chung mọi thiết bị: ReplayGain, preamp, chống vỡ tiếng, crossfade. Thiết bị mới bắt đầu từ mặc định, không chép từ thiết bị khác. Lần đầu sau khi cập nhật: cài đặt cũ thuộc về thiết bị đang dùng | |
| **Không đọc được thiết bị** | Ví dụ Linux không có `pactl` → một bộ chung như trước, Đầu ra ghi "Âm thanh của hệ thống" | |

---

## Rust (`desktop/src-tauri/src`)

| Phần | Nội dung |
|---|---|
| `music_files.rs` | `music_download(file, url, onProgress)` → số byte; lỗi `{kind: cancelled \| status \| failed}`. `music_download_cancel(file)`, `music_files()` (tên file trong thư mục), `music_files_delete(files)`, `music_files_url()` (địa chỉ server phát file). Tên file chỉ gồm `[A-Za-z0-9._-]` |
| `audio_output.rs` | `audio_output()` → `{key, name} \| null`; event `audio-output` khi đổi |

## Web (chỉ chạy khi `isTauri()`)

| Phần | Nội dung |
|---|---|
| `stores/musicDownloads.ts` | Danh sách bài tải, hàng đợi 2 bài, chủ sở hữu, đối chiếu file, `localUrl(track)` |
| `lib/desktop/audioOutput.ts` | Theo dõi thiết bị nghe → `useAudioSettings.setOutput(key)` |
| `stores/audioSettings.ts` | Thêm `output`, `labs` (bộ cài đặt của từng thiết bị), `setOutput` |
| `stores/music.ts` | Phát bản đã tải, cờ `downloaded` cho đường tín hiệu |
| Giao diện | Nút tải (album, playlist), menu bài, dấu trạng thái (TrackList, TrackRow), tab "Đã tải", dòng "Cho … · mỗi thiết bị nghe lưu cài đặt riêng" trên EQ |

---

## Phases

1. **Rust: tải file + server phát file (127.0.0.1).**
2. **Rust: thiết bị nghe** (Linux, Mac, Windows).
3. **Web: kho tải + hàng đợi + phát bản đã tải + "Bản đã tải".**
4. **Web: nút tải, menu, dấu trạng thái, tab "Đã tải", mở app khi mất mạng.**
5. **Web: Audio Lab theo thiết bị.**
6. **Kiểm thử:** `cargo test` (đọc `pactl`, Range), tsc/lint/build, kịch bản D mới trong `docs/automation-tests.md` (tải album, mở app khi mất mạng rồi phát, đổi thiết bị thì EQ đổi theo), chạy lại D1–D8 và các W liên quan.
7. **Giao:** commit, NAS (web), desktop Linux, Mac, Windows.

## Kết quả (2026-10-06)

- **Kiểm thử:**
  - `cargo test --lib` 8/8 trên Linux. Trên Mac: 4 test của `music_files` pass, và CoreAudio đọc ra "MacBook Pro Speakers".
  - Desktop e2e D1–D13 pass; click check pass.
  - Web W1–W21: 20 pass. W8 bỏ qua (tuỳ chọn, cần album FLAC thật). Trên trình duyệt không có nút tải và không có tab "Đã tải".
- **Đổi so với dự kiến:** bỏ scheme `velox-music://`. D10 cho thấy WebKitGTK không phát `<audio>` qua scheme riêng (fetch được nhưng audio lỗi 4), nên chuyển sang server trên 127.0.0.1.
- **Đã giao:**
  - Linux: `~/.local/bin/velox-desktop.AppImage`.
  - Mac: `/Applications/Velox Desktop.app`.
  - Windows: đã có file cài, chờ máy bật.
  - NAS không cần cập nhật, vì web trên trình duyệt không đổi gì.
- **Chưa kiểm được khi chạy:**
  - Windows: đọc thiết bị qua MMDevice mới chỉ biên dịch được.
  - Mac: chưa thử phát bản đã tải trong app; mới có test server và CoreAudio.

## Out of scope

- Web trên trình duyệt.
- Tải tiếp phần dở của một bài (tải lại cả bài).
- Ảnh bìa, lời bài hát offline; lượt nghe lúc offline không được ghi (giống Android).
- Chọn thiết bị ra ngay trong app.
