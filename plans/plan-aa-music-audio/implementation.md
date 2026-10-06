# Plan AA — Âm thanh nhạc kiểu Purebit

**Goal:** Đưa các tính năng nghe nhạc hay của Purebit lên Velox: lọc Hi-Res/Lossless, hiện định dạng đang phát, hẹn giờ tắt, ReplayGain, Audio Lab (EQ + AutoEQ, crossfeed, cân bằng trái/phải, mono), lịch sử nghe, crossfade, tải nhạc offline trên Android.

**Trạng thái:** 🟢 Đã làm (2026-10-06), nhánh `refactor/api-envelope` (commit cuối `cee4015`). Đã giao: NAS, desktop Linux và Mac. Còn: cài tablet, desktop Windows.

**Người dùng đã chọn (2026-10-06):** làm cả 8 tính năng.

---

## Decisions locked

| Quyết định | Chốt | Lý do |
|---|---|---|
| **Platform** | Server + Web/Desktop + Android (điện thoại, tablet). Tải offline chỉ Android | Desktop dùng lại web. Android TV chưa có nhạc (plan Y) |
| **Cài đặt âm thanh** | Lưu trên từng máy (web: localStorage, Android: DataStore), không đồng bộ qua server | EQ phụ thuộc tai nghe/loa đang cắm vào máy đó |
| **EQ theo thiết bị nghe** | Android: một bộ EQ cho loa ngoài, tai nghe dây, từng thiết bị USB, từng thiết bị Bluetooth. Web/Desktop: một bộ | Trình duyệt không biết đang cắm tai nghe gì |
| **ReplayGain: nguồn** | Tag trong file trước (`REPLAYGAIN_*`, `R128_*` của Opus). File thiếu tag → server tự đo bằng ffmpeg `ebur128` (ReplayGain 2.0, mốc −18 LUFS), chạy nền sau mỗi lần quét, từng file một, CPU ưu tiên thấp | Giống quy ước Velox: dữ liệu trong file thắng. Đo cả thư viện trên NAS mất vài giờ, không được làm chậm việc khác |
| **ReplayGain: album** | Tag album nếu có; bài tự đo thì album gain = độ to trung bình theo năng lượng của các bài đã đo trong album, tính trong Go và lưu ở `music_albums` | SQLite của Velox không bật hàm toán (`LOG10`, `POWER`) |
| **ReplayGain: mặc định** | **Tắt**. Chế độ: Tắt / Theo bài / Theo album / Tự động (album khi phát cả album theo thứ tự, bài khi trộn bài). Có preamp và chống vỡ tiếng (dựa vào peak). Bài thiếu dữ liệu: giữ nguyên âm lượng | Bật lên làm phần lớn bài nhỏ đi 5–9 dB; người dùng tự bật khi muốn |
| **AutoEQ** | Server tải `results/INDEX.md` của repo AutoEq (≈8.850 tai nghe) và `… ParametricEQ.txt` của từng tai nghe, cache 24h, chỉ cho tải đường dẫn có trong INDEX | Client không gọi GitHub trực tiếp; chặn server bị dùng để tải URL tuỳ ý |
| **Xử lý âm thanh (web)** | Web Audio: `<audio>` → gain (ReplayGain + preamp) → tối đa 10 `BiquadFilterNode` → crossfeed → cân bằng/mono → loa. Chỉ nối vào Web Audio khi có hiệu ứng bật; không bật gì thì giữ đường phát cũ | `<audio>` đã nối vào Web Audio thì không gỡ ra được; giữ đường cũ an toàn cho WebKitGTK (app Linux) |
| **CORS cho Web Audio** | `<audio crossOrigin="anonymous">` luôn bật | App desktop khác origin với server; không có CORS thì Web Audio chỉ nhận im lặng. Origin Tauri đã được cho phép vì `fetch` API cũng cần |
| **Xử lý âm thanh (Android)** | `AudioProcessor` riêng (biquad, tính bằng float) gắn vào ExoPlayer của `MusicService`. Audio renderer riêng đổi gain ReplayGain đúng lúc dữ liệu bài mới ra khỏi bộ giải mã (`processOutputBuffer` thấy `outputStreamOffsetUs` đổi) | Đổi theo `onMediaItemTransition` thì lệch 0,25–0,75 s (bộ đệm AudioTrack): đầu bài mới bị phát với gain bài cũ |
| **Crossfade** | 0 (tắt) – 12 giây. Chỉ khi bài tự hết; bấm Next/Previous thì chuyển ngay. Không crossfade 2 bài liền nhau của cùng album | Album gapless (live, cổ điển) phải liền mạch |
| **Crossfade (Android)** | 2 ExoPlayer. Bài kế được phát trên player thứ 2, MediaSession đổi sang player đó (`MediaSession.setPlayer`) ngay lúc crossfade bắt đầu; bấm Pause/Next/tua lúc đang crossfade thì bài cũ dừng ngay | Không có lúc 2 player "chuyền tay" giữa chừng một bài → không giật. Notification, Android Auto, UI nhận player mới qua session. Đổi lúc bắt đầu (không đợi xong) để nút bấm tác động lên bài đang to dần, giống web |
| **Lịch sử nghe** | Client báo 1 lượt khi đã nghe ≥ 50% bài hoặc ≥ 4 phút (quy tắc Last.fm). Android báo từ `MusicService` | Tính cả khi nghe nền / Android Auto |
| **Hẹn giờ tắt** | 15/30/45/60/90 phút hoặc "Hết bài này". Hẹn theo phút: nhỏ dần trong 10 giây cuối rồi dừng. Android: hẹn giờ nằm ở `MusicService` | Vẫn chạy khi tắt màn hình |
| **Lossless / Hi-Res** | Lossless: `flac, alac, ape, wavpack, tta, wmalossless, mlp, truehd, pcm_*, dsd_*`. Hi-Res: lossless và (≥ 24-bit hoặc > 48 kHz). Album khớp nếu có ít nhất 1 bài khớp | Theo định nghĩa Hi-Res Audio (hơn chất lượng CD) |
| **Tải offline (Android)** | Media3 `DownloadManager` + `DownloadService` (tải nền, có thông báo). Mất mạng giữa chừng → chờ, có mạng lại thì tải tiếp; app bị đóng thì Android 8–11 tự chạy lại qua job, Android 12+ tải tiếp ở lần mở app sau (Android 12 cấm job mở foreground service). Bài đã tải phát từ bản trên máy kể cả khi có mạng (player đọc cache theo id bản tải). Mở app lúc mất mạng mà có nhạc đã tải → vào thẳng "Đã tải" | Thư viện có sẵn của Media3, không tự viết trình tải |
| **Tải offline: chủ sở hữu** | Bản tải gắn với server + user; user khác không thấy. Đăng xuất không xoá | Phiên hết hạn lúc đang đi xa không làm mất nhạc đã tải |

---

## Database

**053 `music_plays`**
```sql
music_plays (id, user_id → users CASCADE, track_id → music_tracks CASCADE, played_at)
INDEX (user_id, played_at), INDEX (user_id, track_id)
```

**054 `music_replaygain`**
```sql
ALTER TABLE music_tracks ADD COLUMN rg_track_gain REAL;   -- dB, từ tag; NULL = không có
ALTER TABLE music_tracks ADD COLUMN rg_track_peak REAL;   -- tuyến tính, 1.0 = 0 dBFS
ALTER TABLE music_tracks ADD COLUMN rg_album_gain REAL;
ALTER TABLE music_tracks ADD COLUMN rg_album_peak REAL;
ALTER TABLE music_tracks ADD COLUMN measured_lufs REAL;   -- server đo; NULL = chưa đo / im lặng
ALTER TABLE music_tracks ADD COLUMN measured_peak REAL;
ALTER TABLE music_tracks ADD COLUMN measured_at DATETIME; -- đã đo (kể cả đo lỗi) → không đo lại
ALTER TABLE music_albums ADD COLUMN measured_gain REAL;   -- album gain từ các bài đã đo
ALTER TABLE music_albums ADD COLUMN measured_peak REAL;
```
File đổi (size/mtime khác) → xoá kết quả đo của bài đó để đo lại. Quét "force" không đo lại.

---

## API (thêm vào `/api/music`)

| Method | Path | Ghi chú |
|---|---|---|
| GET | `/tracks?…&quality=lossless\|hires&sort=…\|recent\|most_played` | `recent`, `most_played`: chỉ bài user đã nghe, kèm `play_count`, `last_played_at` |
| GET | `/albums?…&quality=lossless\|hires` | |
| POST | `/tracks/{id}/plays` | 204. Ghi 1 lượt nghe |
| DELETE | `/plays` | 204. Xoá lịch sử nghe của mình |
| GET | `/autoeq?search=` | `[{name, source, rig, path}]`, tối đa 50 |
| GET | `/autoeq/profile?path=` | `{name, preamp, filters:[{type: lowshelf\|peaking\|highshelf, freq, gain, q}]}` |

`MusicTrack` thêm `replaygain: {track_gain, track_peak, album_gain, album_peak} | null` (dB và tuyến tính; peak 0 = không biết).

Mã lỗi mới: `MUSIC:10013` (502) không tải được danh sách AutoEQ, `MUSIC:10014` (404) không có tai nghe đó.

---

## Phases

1. **Lọc Hi-Res/Lossless** — server `quality`; chip lọc ở Songs/Albums (web, Android).
2. **Định dạng đang phát** — dòng "FLAC · 24-bit/96 kHz" trên màn đang phát; bấm vào → đường tín hiệu: file gốc → luồng (gốc / server đổi sang FLAC / bản đã tải) → xử lý (ReplayGain, EQ…) → đầu ra (Android: loa, tai nghe, USB, Bluetooth).
3. **Hẹn giờ tắt** — web (store nhạc), Android (`MusicService`).
4. **Lịch sử nghe** — migration 053, API, tab "Lịch sử" (Nghe gần đây, Nghe nhiều nhất, Xoá lịch sử).
5. **ReplayGain** — migration 054, đọc tag khi quét, đo nền, `replaygain` trong API; web (gain node), Android (processor + renderer).
6. **Audio Lab** — API AutoEQ; EQ 10 băng có đồ thị đáp tuyến, chọn tai nghe AutoEQ, crossfeed, cân bằng, mono; Android lưu theo thiết bị nghe.
7. **Crossfade** — web (2 `<audio>`), Android (2 ExoPlayer + `setPlayer`).
8. **Tải offline (Android)** — tải album/playlist/bài, màn "Đã tải", xoá bản tải, mở app lúc mất mạng.
9. **Kiểm thử** — unit test từng phần; kịch bản mới trong `docs/automation-tests.md`; chạy lại toàn bộ W/J/D.

## Out of scope

- Bit-perfect ra DAC USB: API bit-perfect cần Android 14 (tablet đang chạy Android 13); tự viết driver USB audio là dự án riêng.
- Upsampling, convolution (IR): ít giá trị / nặng máy.
- Đồng bộ cài đặt EQ giữa các máy.
- Tải offline trên Web/Desktop. Android TV.
- Playlist offline giữ nguyên thứ tự: bản tải hiện theo album.
