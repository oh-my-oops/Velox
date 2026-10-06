# Plan AB — Giao diện nhạc mới (kiểu Spotify)

**Goal:** Làm lại màn hình nhạc theo thiết kế `designs/music-screen/`: `variant-2.html` cho Web/Desktop, `index.html` cho Android (điện thoại + tablet).

**Trạng thái:** 🟢 Đã làm (2026-10-06), nhánh `refactor/api-envelope` (commit cuối `cee4015`). Đã giao: NAS, desktop Linux và Mac. Còn: cài tablet, desktop Windows.

**Người dùng đã chọn (2026-10-06):**
- Làm cả Web/Desktop và Android.
- Làm xong giao diện mới rồi mới chạy lại toàn bộ test, commit, deploy NAS, cài tablet một lần (gộp với plan AA).
- Dữ liệu làm đủ như thiết kế: tiểu sử + ảnh nghệ sĩ, cột "Lượt nghe".

---

## Decisions locked

| Quyết định | Chốt | Lý do |
|---|---|---|
| **Tiểu sử + ảnh nghệ sĩ** | Dùng dữ liệu server đã có: TheAudioDB (qua MusicBrainz id), file local thắng. Không thêm nguồn mới | 7 nghệ sĩ trong NAS (`/volume1/Media/Music/US-UK`) đều có trên TheAudioDB (đã kiểm tra key miễn phí `123` còn chạy). Tiểu sử là tiếng Anh: TheAudioDB không có tiếng Việt |
| **Lượt nghe** | Số lượt **của người đang đăng nhập** (bảng `music_plays`), không phải tổng mọi người | Lịch sử nghe vốn riêng từng người; không lộ thói quen nghe của người khác |
| **API** | `play_count` có trong từng bài của `GET /api/music/albums/{id}` và `GET /api/music/playlists/{id}`. Thêm `created_at` cho bài hát (cột "Ngày thêm" của tab Bài hát) | Thiết kế có 2 cột này |
| **Màu theo bìa album** | Lấy màu trung bình từ `blurhash` của ảnh bìa (thành phần DC, 4 ký tự base83 thứ 2–5). Không có blurhash → màu mặc định `#535353` | Server đã tính blurhash cho mọi ảnh bìa; không cần tải ảnh hay sửa server |
| **Ô truy cập nhanh (Tất cả)** | 8 ô: album nghe gần đây (từ lịch sử `sort=recent`, bỏ trùng) → thiếu thì thêm playlist (mới sửa trước) → album mới thêm | Velox không lưu "nguồn phát" (playlist/album) trong lịch sử, chỉ lưu bài |
| **Trang "Tất cả"** | Ô nhanh, "Mới thêm vào thư viện" (album `sort=added`), "Nghe nhiều nhất" (6 bài `sort=most_played`, có hạng + "N lượt"), "Nghệ sĩ của bạn", "Playlist của bạn" (+ thẻ "Playlist mới"). Mỗi kệ 1 hàng, "Xem tất cả" mở tab tương ứng | Theo thiết kế |
| **Tìm kiếm ở tab Tất cả** | Có chữ trong ô tìm → hiện kết quả từ server: Bài hát (5), Album, Nghệ sĩ | Lọc phía client chỉ lọc vài mục đang hiện, không có ích |
| **Tab mặc định** | "Tất cả" (`/music`). `?tab=albums|artists|songs|playlists|history` giữ như cũ | Theo thiết kế |
| **Thư viện bên trái (web ≥ 1024px)** | Playlist (mới sửa trước) → album (nghe gần đây trước, rồi mới thêm) → nghệ sĩ (A–Z). Chip lọc Playlist/Album/Nghệ sĩ, ô tìm trong thư viện, nút sắp xếp "Gần đây ⇄ Tên". Nút "+" tạo playlist | Không có "thư viện đã lưu" như Spotify; xếp theo nhóm dễ đoán |
| **Khung bên phải (web)** | "Đang phát" (bìa, tên, định dạng → mở tab Âm thanh, lời bài hát thu nhỏ, Về nghệ sĩ, Bài tiếp theo, Đường tín hiệu) hoặc "Hàng đợi". Mặc định mở "Đang phát" khi có bài; nhớ lựa chọn trong localStorage. Bấm nút khung khi đang ở trang khác (Phim, …) → chuyển sang `/music` | Khung chỉ có trong không gian nhạc |
| **Điểm gãy web** | ≥ 1280: thư viện 300px, khung phải 320px. 1024–1279: thư viện thu còn 72px (chỉ ảnh), khung phải 300px. < 1024: chỉ trang chính + tab bar + trình phát mini nổi (màu theo bìa) | Theo `web.css` |
| **Điểm gãy Android** | `< 900dp` điện thoại, `≥ 900dp` tablet (chip cùng hàng tiêu đề, ô nhanh 4 cột, 2 cột "Nghe nhiều nhất", Now Playing 2 khung) | Theo `styles.css` |
| **Trang nghệ sĩ, playlist** | Không có trong thiết kế: dùng cùng kiểu với trang album (hero tô màu, hàng nút, bảng bài) | Đồng bộ giao diện |
| **Bỏ qua** | Nút "Danh sách" (đổi kiểu xem bảng bài) ở trang album, nút "Tuỳ chọn khác" chưa có chức năng | Thiết kế không định nghĩa chức năng; không làm nút chết |
| **Giữ nguyên** | Store/logic phát nhạc (`stores/music.ts`, `lib/music/*`, `MusicService`), các tính năng plan AA (ReplayGain, EQ, crossfade, hẹn giờ, tải offline) | Chỉ đổi giao diện |

---

## Backend

- `model.MusicTrack`: thêm `CreatedAt time.Time json:"created_at"`; `scanMusicTrack` đọc `t.created_at`.
- `MusicService.GetAlbum(ctx, id, userID)` và `GetPlaylist`: điền `PlayCount` cho từng bài bằng 1 truy vấn `SELECT track_id, COUNT(*) FROM music_plays WHERE user_id = ? AND track_id IN (...) GROUP BY track_id`.
- Test: repo/service test cho đếm lượt theo người dùng (user khác không tính).

## Web/Desktop

```
webapp/src/components/music/
  workspace/MusicWorkspace.tsx   # layout route: thư viện | <Outlet/> | khung phải
  workspace/LibraryPanel.tsx
  workspace/SidePanel.tsx        # Đang phát / Hàng đợi
  MusicPlayer.tsx                # thanh phát (desktop) + mini (mobile) — viết lại
  NowPlaying.tsx                 # toàn màn hình — viết lại theo thiết kế
  Shelf.tsx, cards (MusicCards.tsx), rows (TrackRow / TrackTable)
webapp/src/lib/music/color.ts    # màu từ blurhash
webapp/src/pages/music/          # index (Tất cả + tab), AlbumPage, ArtistPage, PlaylistPage
```
- Router: các route `/music*` nằm trong layout route `MusicWorkspace` (bên trong `RequireAuth`).
- Chữ: `locales/{en,vi}/music.json`.

## Android

- `MusicScreen`: tiêu đề "Âm nhạc" + chip + (thông báo, tìm, cài đặt); nền tô màu theo bài đang phát; các tab như web.
- `MusicAlbumScreen`: nền màu bìa, thanh trên dính (hiện tên + nút phát khi cuộn), hero, hàng nút, bảng bài, chân trang, "Thêm từ …".
- Mini player: nền màu bìa, nút trước (chỉ tablet), phát/dừng, tiếp, vạch tiến độ.
- `NowPlayingScreen`: nền gradient màu bìa, "ĐANG PHÁT TỪ ALBUM", bìa, tên + nút thêm, định dạng + hẹn giờ, thanh tua, điều khiển; tab Lời bài hát / Tiếp theo / Âm thanh. Tablet: 2 khung.
- Chữ mới chỉ thêm vào `strings_music.xml` (`values/` + `values-vi/`).

---

## Phases

- [x] **P1 Backend:** `created_at`, `play_count` trên chi tiết album/playlist + test.
- [x] **P2 Web:** màu bìa, workspace (thư viện, khung phải), thanh phát + mini, trang Tất cả + tab, trang album/nghệ sĩ/playlist, Now Playing.
- [x] **P3 Android:** màn Nhạc + tab, album, mini player, Now Playing (điện thoại + tablet).
- [x] **P4 Kiểm tra:** build/lint/test 3 nền tảng; cập nhật kịch bản W/J/D trong `docs/automation-tests.md` cho giao diện mới; chạy lại toàn bộ (cùng plan AA).
- [ ] **P5 Giao:** commit, deploy NAS, cài tablet. Đã commit, deploy NAS, cài desktop Linux + Mac; còn tablet, Windows.
