# Plan Y — Music Library (nghe nhạc)

**Goal:** Velox phát được nhạc: quét thư viện nhạc, trang Album / Nghệ sĩ / Bài hát, trình phát có hàng đợi + trộn bài + lặp + phát nền, playlist, phát liền mạch (gapless), lời bài hát, Android Auto, bổ sung thông tin online.

**Trạng thái:** 🟡 Đang làm.

---

## Decisions locked

| Quyết định | Chốt | Lý do |
|---|---|---|
| **Platform** | Server + Web + Desktop + Android | User chọn "làm full". Android TV chưa làm (xem Out of scope) |
| **Bảng DB** | Bảng **riêng** `music_*`, không nhét vào `media` | `media.media_type` có CHECK `('movie','episode')` → muốn thêm phải rebuild bảng `media` (rất nhiều FK). Các query Continue Watching / Favorites / `/api/media` không lọc `media_type` → bài hát sẽ lọt vào trang phim |
| **Library type** | Thêm `music` vào `libraries.type` | Cột không có CHECK, chỉ thêm hằng số + option UI |
| **Nghệ sĩ/album** | Theo từng library (`library_id`) | Xoá library thì cascade sạch. Hai library nhạc trùng nghệ sĩ sẽ hiện 2 lần — chấp nhận ở v1 |
| **Gom album** | `musicbrainz_albumid` nếu có tag, không thì `album_artist + album` (đã chuẩn hoá) | Không gom theo năm (album tổng hợp mỗi bài 1 năm sẽ bị tách vụn), không gom theo thư mục (CD1/CD2 sẽ bị tách) |
| **Metadata** | Tag trong file + ảnh bìa (file `cover/folder/front.jpg` hoặc ảnh nhúng) **trước**, online **sau** | Giống quy ước Velox: dữ liệu local thắng dữ liệu online |
| **Online** | MusicBrainz (MBID) → Cover Art Archive (bìa còn thiếu) + TheAudioDB key `123` (ảnh + tiểu sử nghệ sĩ) | Đã thử: TheAudioDB key `2` trả "Not found", key `123` chạy. MusicBrainz giới hạn 1 req/s |
| **Lời bài hát** | `.lrc` cạnh file → lời nhúng trong tag → LRCLIB (online, chỉ gọi khi user mở lời) | LRCLIB miễn phí, không cần key, có lời chạy theo thời gian |
| **Phát nhạc** | Phát thẳng file gốc (Range). Định dạng client không phát được → `?format=flac`: server chuyển sang FLAC, lưu cache, rồi serve có Range | Cache ra file thì tua được + preload được → gapless. FLAC phát được trên mọi trình duyệt + Android |
| **Auth stream (web)** | `POST /api/music/stream-key` → `api_key` 6h | `<audio>` không gửi được header. JWT `?token=` chỉ sống 15 phút |
| **Auth stream (Android)** | OkHttp + `AuthInterceptor` sẵn có (Bearer, tự refresh) | Không cần api_key |
| **Android player** | `MusicService` (**MediaLibraryService**) riêng, ExoPlayer riêng | Player video hiện tại gắn vòng đời màn hình (`onCleared` → release). Tách riêng = không đụng code video. Audio focus tự dừng nhạc khi mở phim |
| **Gapless** | Android: playlist ExoPlayer (gapless thật). Web/Desktop: preload bài kế trong `<audio>` thứ 2 (gần như liền mạch, còn vài ms) | Gapless thật trên web cần Web Audio decode cả bài (100MB+/bài) hoặc MSE — quá nặng cho v1 |

---

## Database — migration 050 `music_library`

```sql
music_artists (id, library_id → libraries CASCADE, name, sort_name, name_key,
               musicbrainz_id, image_path, overview, metadata_checked_at,
               created_at, updated_at, UNIQUE(library_id, name_key))

music_albums  (id, library_id → libraries CASCADE, artist_id → music_artists SET NULL,
               title, sort_title, album_key, year, genre, musicbrainz_id,
               cover_path, metadata_checked_at, created_at, updated_at,
               UNIQUE(library_id, album_key))

music_tracks  (id, library_id → libraries CASCADE, album_id → music_albums CASCADE,
               artist_id → music_artists SET NULL, title, artist_name,
               track_number, disc_number, duration, year, genre,
               file_path UNIQUE, file_size, file_mtime,
               container, codec, bitrate, sample_rate, bit_depth, channels,
               embedded_lyrics, fetched_lyrics, lyrics_fetched_at,
               created_at, updated_at)

music_playlists       (id, user_id → users CASCADE, name, created_at, updated_at)
music_playlist_tracks (id, playlist_id → music_playlists CASCADE,
                       track_id → music_tracks CASCADE, position, added_at)
```

Ảnh: lưu bằng `ImageStorage.Save("album"|"artist", id, "cover", bytes)` → `local://album/{id}/cover.jpg`, blurhash vào `image_metadata` như poster phim.

---

## API contract (`/api/music`, cần đăng nhập)

| Method | Path | Ghi chú |
|---|---|---|
| GET | `/albums?library_id&artist_id&search&sort=title\|artist\|year\|added&limit&offset` | `[]MusicAlbum` |
| GET | `/albums/{id}` | `MusicAlbum` + `tracks []MusicTrack` |
| GET | `/artists?library_id&search&sort=name\|added&limit&offset` | `[]MusicArtist` |
| GET | `/artists/{id}` | `MusicArtist` + `albums` + `appears_on` |
| GET | `/tracks?library_id&album_id&artist_id&search&sort=title\|artist\|album\|added\|random&limit&offset` | `[]MusicTrack`. `random` dùng cho "trộn tất cả" |
| GET | `/tracks/{id}` | `MusicTrack` |
| GET | `/tracks/{id}/stream[?format=flac]` | Byte nhạc, hỗ trợ Range |
| GET | `/tracks/{id}/lyrics` | `{source, synced, lines:[{time,text}]}` hoặc `null` |
| POST | `/stream-key` | `{api_key, expires_in}` |
| GET / POST | `/playlists` | list / tạo `{name, track_ids?}` |
| GET / PATCH / DELETE | `/playlists/{id}` | chi tiết (kèm `tracks`, mỗi bài có `item_id`) / đổi tên / xoá |
| POST | `/playlists/{id}/tracks` | thêm `{track_ids}` vào cuối |
| PUT | `/playlists/{id}/tracks` | sắp xếp lại `{item_ids}` (phải đủ toàn bộ item) |
| DELETE | `/playlists/{id}/tracks/{itemId}` | bỏ 1 bài |

Playlist chỉ chủ sở hữu thấy được; người khác nhận 404.

```ts
MusicTrack  { id, title, artist_id, artist_name, album_id, album_title, album_artist_name,
              track_number, disc_number, duration, year, genre, codec, container,
              bitrate, sample_rate, bit_depth, channels, file_size, cover: ImageResource|null }
MusicAlbum  { id, library_id, title, artist_id, artist_name, year, genre,
              track_count, duration, cover, created_at }
MusicArtist { id, library_id, name, image, overview, album_count, track_count }
```

---

## Phases

1. **Backend schema + repo** — migration 050 (Up/Down chạy được trong `TestRealMigrations_Rollback`), model, repo.
2. **Backend scanner** — `scanner/music*.go`: quét theo đuôi file, bỏ qua file không đổi (size + mtime), đọc tag bằng ffprobe (thêm `ProbeAudio` riêng, không đụng `Probe` của video), ảnh bìa, xoá bài đã mất (bỏ qua thư mục gốc không truy cập được, tránh NAS rớt mạng là xoá sạch), đổi tên file vẫn giữ bài trong playlist. `Pipeline.RunJob` chuyển sang music scanner khi `lib.Type == "music"` → watcher, lịch quét hằng ngày và nút Scan đều tự đúng.
3. **Backend API** — handler/service/routes ở trên, cache FLAC (`{DataDir}/cache/music`, xoá file không dùng 7 ngày), lời bài hát, playlist.
4. **Backend online** — `pkg/musicbrainz`, `pkg/theaudiodb`, `pkg/lrclib`; chạy nền sau mỗi lần quét.
5. **Webapp** — option "Music" khi tạo library, menu Music, trang Albums/Artists/Songs/Playlists + chi tiết, thanh phát nhạc cố định + màn hình Now Playing (lời, hàng đợi), Media Session, i18n en/vi.
6. **Desktop** — dùng lại UI web. Kiểm tra `canPlayType` trong webview, dừng nhạc khi mở phim (mpv).
7. **Android** — data layer, `MusicService` + Android Auto, màn hình giống web, mini player, Now Playing, lời, playlist, strings en/vi.

## Out of scope (v1)

- Android TV (giao diện riêng, làm đợt sau).
- Audio Lab (EQ…), bit-perfect, ReplayGain.
- Yêu thích / lượt nghe / nghe gần đây.
- Library nhạc trên cloud (Fshare).
- Tách nhiều nghệ sĩ trong 1 tag ("A feat. B" giữ nguyên là 1 chuỗi, link về nghệ sĩ đầu).
- Tìm kiếm toàn cục (trang Music có ô tìm riêng).
