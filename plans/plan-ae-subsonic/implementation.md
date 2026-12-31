# Plan AE — Subsonic (OpenSubsonic) API cho thư viện nhạc

## Mục tiêu
App nhạc bên ngoài nói chuyện Subsonic (Mochy module Navidrome, Symfonium, Feishin, Substreamer…) dùng được thư viện nhạc Velox bằng tài khoản Velox.

- Chuẩn: Subsonic API 1.16.1 + OpenSubsonic (`openSubsonic: true`, `type: "velox"`).
- Đường dẫn: `/rest/<endpoint>` và `/rest/<endpoint>.view`, GET lẫn POST (form).
- Trả XML mặc định, JSON khi `f=json`. Luôn HTTP 200, lỗi nằm trong `status="failed"` + `error{code,message}` (trừ stream/coverArt khi thành công trả bytes).

## Đăng nhập (đã chốt: "Dùng luôn mật khẩu chính")
Subsonic token = `md5(password + salt)`, server phải biết mật khẩu gốc → bcrypt không đủ.

- Thêm cột `users.subsonic_password` (TEXT, mặc định ''): mật khẩu chính mã hoá AES-256-GCM.
- Khoá: file `<data>/.subsonic_key` (32 byte, 0600, tạo lần đầu) — tách khỏi `.jwt_secret`.
- Ghi bản mã hoá khi: đăng nhập Velox thành công (nếu chưa có hoặc khác), tạo user, đổi/reset mật khẩu.
- User cũ: phải đăng nhập Velox (web/app) **một lần** sau khi cập nhật, server mới có bản mã hoá. Trước đó Subsonic trả lỗi 40 kèm lời nhắc.
- Chấp nhận: `u`+`t`+`s` (token), `u`+`p` (thô hoặc `enc:<hex>`). So sánh token bằng `subtle.ConstantTimeCompare`.

## Endpoints
| Nhóm | Endpoint |
|------|----------|
| Hệ thống | ping, getLicense, getOpenSubsonicExtensions, getUser |
| Duyệt | getMusicFolders, getArtists, getArtist, getAlbum, getSong, getGenres |
| Danh sách | getAlbumList2 (random, newest, alphabeticalByName, alphabeticalByArtist, byYear, byGenre, starred, recent, frequent; highest = rỗng), getRandomSongs, getSongsByGenre |
| Tìm | search3 (query rỗng = trả tất cả, theo chuẩn OpenSubsonic để client đồng bộ) |
| Phát | stream, download (file gốc, Range/seek qua `http.ServeContent`; bỏ qua `format`/`maxBitRate`), getCoverArt (`al-<id>`, `ar-<id>`, `tr-<id>`, `pl-<id>`), scrobble (submission=true → lịch sử nghe) |
| Playlist | getPlaylists, getPlaylist, createPlaylist, updatePlaylist, deletePlaylist |
| Yêu thích | star, unstar, getStarred2 |
| Lời | getLyricsBySongId (extension `songLyrics`), getLyrics |

- Music folder = thư viện nhạc user được xem. Mọi truy vấn lọc theo quyền thư viện (giống `/api/music`); item ngoài quyền → lỗi 70 (not found).
- ID: số của Velox (`getAlbum?id=12`); coverArt có tiền tố để biết loại.

## Dữ liệu mới (migration 061)
- `ALTER TABLE users ADD COLUMN subsonic_password TEXT NOT NULL DEFAULT ''`
- `music_favorites(user_id, item_type 'artist'|'album'|'track', item_id, created_at)`, PK (user_id,item_type,item_id), FK user ON DELETE CASCADE. Item bị xoá thì JOIN bỏ qua.

## Code
- `internal/auth/secretbox.go`: load/tạo khoá, Seal/Open.
- `internal/repository/user.go`: Get/SetSubsonicPassword. `music_favorite.go`: star/unstar/list.
- `internal/repository/music_query.go`: album filter thêm Genre, FromYear/ToYear, StarredBy, PlayedBy + sort random/recent/frequent.
- `internal/service/auth.go`: ghi bản mã hoá ở Login/CreateUser/ResetPassword (dependency tuỳ chọn `SetSubsonicBox`).
- `internal/service/subsonic.go`: Authenticate(u,t,s,p), favorites.
- `internal/handler/subsonic*.go`: router `/rest/`, auth, bộ ghi XML/JSON, từng nhóm endpoint.
- `/rest/*` vào `authSkipPaths` (handler tự xác thực).

## Kiểm thử
- Unit: token đúng/sai/thiếu, `enc:`, user chưa có bản mã hoá; XML/JSON đúng hình dạng; quyền thư viện; stream Range 206; star/unstar/getStarred2; createPlaylist/updatePlaylist.
- E2E: server thử port 18199 + vài file nhạc thật, gọi bằng curl các endpoint Mochy dùng (ping, search3, getAlbum, getPlaylists, getStarred2, stream có Range).
- Thật: Mochy trên Oppo trỏ `velox.tailfe90be.ts.net` sau khi deploy NAS.

## Ngoài phạm vi
- API kiểu thư mục (không ID3): getIndexes, getMusicDirectory, getAlbumList, getStarred, search2 — client cũ (DSub) cần; client hiện đại dùng bản ID3.
- Transcode theo `format`/`maxBitRate`, podcast, internet radio, share, bookmark/play queue, chat, jukebox, quản lý user qua Subsonic, rating.

## Kết quả (2026-12-15)
- Unit: `internal/handler/subsonic_test.go` (7 test), đã thử phá code (bỏ so token, bỏ check quyền) → test fail đúng.
- E2E: `~/.cache/velox-ad-scripts/e2e-subsonic.sh` trên server 18199 với 3 file FLAC: tất cả endpoint OK, XML qua xmllint, stream 206 đúng byte, file tải về giống hệt bản gốc.
