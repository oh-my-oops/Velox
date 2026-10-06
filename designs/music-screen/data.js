// Sample library shared by every variant: Lucide icons, albums with CSS
// gradient covers, playlists and made-up lyrics.

/* ── Icons: Lucide, as the app draws them ───────────────── */
const ICONS = {
  play: '<polygon points="6 3 20 12 6 21 6 3"/>',
  pause: '<rect x="14" y="4" width="4" height="16" rx="1"/><rect x="6" y="4" width="4" height="16" rx="1"/>',
  'skip-back': '<polygon points="19 20 9 12 19 4 19 20"/><line x1="5" x2="5" y1="19" y2="5"/>',
  'skip-forward': '<polygon points="5 4 15 12 5 20 5 4"/><line x1="19" x2="19" y1="5" y2="19"/>',
  shuffle: '<path d="m18 14 4 4-4 4"/><path d="m18 2 4 4-4 4"/><path d="M2 18h1.973a4 4 0 0 0 3.3-1.7l5.454-8.6a4 4 0 0 1 3.3-1.7H22"/><path d="M2 6h1.972a4 4 0 0 1 3.6 2.2"/><path d="M22 18h-6.041a4 4 0 0 1-3.3-1.8l-.359-.45"/>',
  repeat: '<path d="m17 2 4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="m7 22-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/>',
  'repeat-1': '<path d="m17 2 4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="m7 22-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/><path d="M11 10h1v4"/>',
  'chevron-down': '<path d="m6 9 6 6 6-6"/>',
  'arrow-left': '<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>',
  'arrow-down-up': '<path d="m3 16 4 4 4-4"/><path d="M7 20V4"/><path d="m21 8-4-4-4 4"/><path d="M17 4v16"/>',
  'ellipsis-vertical': '<circle cx="12" cy="12" r="1"/><circle cx="12" cy="5" r="1"/><circle cx="12" cy="19" r="1"/>',
  search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
  bell: '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>',
  settings: '<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>',
  house: '<path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
  film: '<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M7 3v18"/><path d="M3 7.5h4"/><path d="M3 12h18"/><path d="M3 16.5h4"/><path d="M17 3v18"/><path d="M17 7.5h4"/><path d="M17 16.5h4"/>',
  tv: '<rect width="20" height="15" x="2" y="7" rx="2" ry="2"/><polyline points="17 2 12 7 7 2"/>',
  music: '<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>',
  'play-circle': '<circle cx="12" cy="12" r="10"/><polygon points="10 8 16 12 10 16 10 8"/>',
  'folder-open': '<path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"/>',
  heart: '<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/>',
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
  'list-plus': '<path d="M11 12H3"/><path d="M16 6H3"/><path d="M16 18H3"/><path d="M18 9v6"/><path d="M21 12h-6"/>',
  'list-end': '<path d="M16 12H3"/><path d="M16 6H3"/><path d="M10 18H3"/><path d="M21 6v10a2 2 0 0 1-2 2h-5"/><path d="m16 16-2 2 2 2"/>',
  clock: '<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>',
  x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
  'layout-grid': '<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>',
  list: '<path d="M3 12h.01"/><path d="M3 18h.01"/><path d="M3 6h.01"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M8 6h13"/>',
  'trash-2': '<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/>',
  'panel-right': '<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/>',
  'circle-plus': '<circle cx="12" cy="12" r="10"/><path d="M8 12h8"/><path d="M12 8v8"/>',
  library: '<path d="m16 6 4 14"/><path d="M12 6v14"/><path d="M8 8v12"/><path d="M4 4v16"/>',
  'monitor-play': '<path d="M10 7.75a.75.75 0 0 1 1.142-.638l3.664 2.249a.75.75 0 0 1 0 1.278l-3.664 2.25a.75.75 0 0 1-1.142-.64z"/><path d="M12 17v4"/><path d="M8 21h8"/><rect x="2" y="3" width="20" height="14" rx="2"/>',
  'maximize-2': '<polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" x2="14" y1="3" y2="10"/><line x1="3" x2="10" y1="21" y2="14"/>',
  'volume-2': '<path d="M11 4.702a.705.705 0 0 0-1.203-.498L6.413 7.587A1.4 1.4 0 0 1 5.416 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.416a1.4 1.4 0 0 1 .997.413l3.383 3.384A.705.705 0 0 0 11 19.298z"/><path d="M16 9a5 5 0 0 1 0 6"/><path d="M19.364 18.364a9 9 0 0 0 0-12.728"/>',
  'chevron-right': '<path d="m9 18 6-6-6-6"/>',
  'mic-vocal': '<path d="m11 7.601-5.994 8.19a1 1 0 0 0 .1 1.298l.817.818a1 1 0 0 0 1.314.087L15.09 12"/><path d="M16.5 21.174C15.5 20.5 14.372 20 13 20c-2.058 0-3.928 2.356-6 2-2.072-.356-2.775-3.369-1.5-4.5"/><circle cx="16" cy="7" r="5"/>',
  'list-music': '<path d="M21 15V6"/><path d="M18.5 18a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z"/><path d="M12 12H3"/><path d="M16 6H3"/><path d="M12 18H3"/>',
  'list-start': '<path d="M16 12H3"/><path d="M16 18H3"/><path d="M10 6H3"/><path d="M21 18V8a2 2 0 0 0-2-2h-5"/><path d="m16 8-2-2 2-2"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
};

function icon(name, size = 24, fill = false) {
  return `<svg class="ico${fill ? ' fill' : ''}" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[name]}</svg>`;
}

/* ── Sample library ─────────────────────────────────────── */
const ALBUMS = [
  {
    id: 1, title: 'Đêm Sài Gòn', artist: 'Minh Khang', year: 2023, genre: 'V-Pop', added: '2 ngày trước',
    q: 'Hi-Res', fmt: 'FLAC · 24-bit / 96 kHz', c: '#5546c4', label: ['Đêm Sài Gòn', 'Minh Khang'],
    art: `radial-gradient(circle at 74% 24%, #fff1c1 0 6%, rgb(255 241 193 / .22) 6.5% 10%, transparent 10.5%),
      repeating-linear-gradient(90deg, #0f1240 0 7%, transparent 7% 11%, #0f1240 11% 19%, transparent 19% 23%) 0 100% / 100% 26% no-repeat,
      repeating-linear-gradient(90deg, transparent 0 4%, #1a1e5e 4% 12%, transparent 12% 16%, #1a1e5e 16% 20%, transparent 20% 27%) 0 100% / 100% 42% no-repeat,
      linear-gradient(170deg, #2a2d86 0%, #5544c4 55%, #c25ad0 100%)`,
    tracks: [['Mở Đầu', 72], ['Sài Gòn Mưa Rồi', 221], ['Đèn Đường', 238], ['Quán Quen', 245],
      ['Gửi Em Ở Phía Xa', 213, 'Minh Khang, Hà Linh'], ['Xe Ôm Lúc Nửa Đêm', 197], ['Cà Phê Sữa Đá', 179],
      ['Những Ô Cửa Sáng', 262], ['Về Nhà', 226], ['Bình Minh Quận 4', 271]],
  },
  {
    id: 2, title: 'Mùa Thu Rơi', artist: 'Hà Linh', year: 2021, genre: 'Ballad', added: '1 tuần trước',
    songs: ['Lá Vàng', 'Mùa Thu Rơi', 'Hà Nội Gió Heo May', 'Thư Tay', 'Hồ Tây Chiều', 'Áo Len', 'Chờ Đông'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 44.1 kHz', c: '#d9822b', label: ['Mùa Thu Rơi', 'Hà Linh'],
    art: `linear-gradient(transparent 66%, rgb(70 22 8 / .62) 66%),
      radial-gradient(circle at 50% 56%, #ffe7b0 0 17%, rgb(255 210 140 / .35) 17.5% 23%, transparent 23.5%),
      linear-gradient(180deg, #f5b15f 0%, #de6b2c 58%, #7c2b12 100%)`,
  },
  {
    id: 3, title: 'Neon Rivers', artist: 'The Lanterns', year: 2022, genre: 'Synth-pop', added: '3 tuần trước',
    songs: ['Neon Rivers', 'Afterglow', 'Paper Planes', 'Static Hearts', 'Glass City', 'Overdrive', 'Night Swim', 'Signal Lost'],
    q: '', fmt: 'MP3 · 320 kbps', c: '#c2338a', label: ['Neon Rivers', 'The Lanterns'],
    art: `repeating-linear-gradient(135deg, transparent 0 5%, rgb(255 255 255 / .05) 5% 5.6%),
      linear-gradient(135deg, transparent 36%, #ff3ea5 36% 43%, transparent 43% 51%, #2ee6ff 51% 58%, transparent 58%),
      linear-gradient(160deg, #1d0a33, #44105a 60%, #12062a)`,
  },
  {
    id: 4, title: 'Biển Nhớ', artist: 'Lan Anh Trio', year: 2019, genre: 'Jazz', added: '1 tháng trước',
    songs: ['Biển Nhớ', 'Sóng Đêm', 'Cát Trắng', 'Hải Đăng', 'Gió Muối', 'Thuyền Giấy', 'Bến Cũ'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 44.1 kHz', c: '#1f8f84',
    art: `repeating-radial-gradient(ellipse at 50% 125%, transparent 0 5%, rgb(255 255 255 / .16) 5% 6%),
      radial-gradient(circle at 28% 28%, rgb(255 255 255 / .55) 0 9%, transparent 9.5%),
      linear-gradient(180deg, #a8e6da 0%, #2aa198 46%, #0f5960 100%)`,
  },
  {
    id: 5, title: 'Gold Hour', artist: 'Aria Vale', year: 2024, genre: 'Soul', added: '4 ngày trước',
    songs: ['Gold Hour', 'Honey', 'Slow Motion', 'Velvet', 'Sunday Light', 'Fireflies', 'Warm Static', 'Homebound'],
    q: 'Hi-Res', fmt: 'FLAC · 24-bit / 192 kHz', c: '#b8921f', label: ['Gold Hour', 'Aria Vale'], ink: '#2b1e05',
    art: `radial-gradient(circle at 50% 40%, transparent 0 30%, #d9ad3f 30.5%),
      radial-gradient(circle at 50% 40%, #f4d36b 0 6%, #120d03 6.5% 7.3%, transparent 7.8%),
      conic-gradient(from 20deg at 50% 40%, transparent 0 18%, rgb(255 255 255 / .1) 24%, transparent 30% 68%, rgb(255 255 255 / .1) 74%, transparent 80%),
      repeating-radial-gradient(circle at 50% 40%, #241c09 0 1%, #161105 1% 2%)`,
  },
  {
    id: 6, title: 'Phố Cũ', artist: 'Bảo Nam', year: 2020, genre: 'Acoustic', added: '2 tháng trước',
    songs: ['Phố Cũ', 'Gác Nhỏ', 'Hàng Me', 'Mái Ngói', 'Chiếc Xe Đạp', 'Cửa Sổ Tầng Hai', 'Ngõ Vắng'],
    q: 'Lossless', fmt: 'ALAC · 16-bit / 44.1 kHz', c: '#8a5a3c',
    art: `repeating-linear-gradient(0deg, transparent 0 10%, rgb(40 22 12 / .5) 10% 13%),
      repeating-linear-gradient(90deg, transparent 0 10%, rgb(40 22 12 / .5) 10% 13%),
      radial-gradient(circle at 30% 28%, rgb(255 214 150 / .55), transparent 60%),
      linear-gradient(160deg, #b98252, #6e4127)`,
  },
  {
    id: 7, title: 'Midnight Static', artist: 'Kōdo', year: 2023, genre: 'Electronic', added: '5 ngày trước',
    songs: ['Midnight Static', 'Pulse', 'Undertow', 'Tokyo Rain', 'Circuit', 'Afterhours', 'Satellite', 'Echoes'],
    q: '', fmt: 'AAC · 256 kbps', c: '#a3222b', label: ['Midnight Static', 'Kōdo'],
    art: `repeating-linear-gradient(0deg, rgb(0 0 0 / .32) 0 1.4%, transparent 1.4% 2.8%),
      radial-gradient(ellipse at 50% 42%, #ff5a4f 0%, #96121c 42%, #1a0306 78%)`,
  },
  {
    id: 8, title: 'Hơi Thở', artist: 'Thảo Vy', year: 2022, genre: 'Indie', added: '6 ngày trước',
    songs: ['Hơi Thở', 'Bông Hồng Giấy', 'Ngủ Quên', 'Nắng Mai', 'Chậm Lại', 'Mây Hồng', 'Lặng'],
    q: 'Hi-Res', fmt: 'FLAC · 24-bit / 48 kHz', c: '#c9677f',
    art: `radial-gradient(circle at 28% 32%, #ffd6e0 0 16%, transparent 42%),
      radial-gradient(circle at 76% 70%, #ffbe94 0 12%, transparent 44%),
      radial-gradient(circle at 72% 22%, #f592b6 0 8%, transparent 36%),
      linear-gradient(160deg, #e48aa4, #a9547a)`,
  },
  {
    id: 9, title: 'Northern Lights', artist: 'Eira', year: 2021, genre: 'Ambient', added: '1 tuần trước',
    songs: ['Northern Lights', 'Polar', 'Drift', 'Aurora', 'Snowfield', 'Blue Hour', 'Stillness', 'Fjord'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 48 kHz', c: '#1f8f6a',
    art: `linear-gradient(162deg, transparent 72%, #040a12 72%) 0 100% / 60% 34% no-repeat,
      linear-gradient(198deg, transparent 66%, #06101a 66%) 100% 100% / 64% 40% no-repeat,
      radial-gradient(ellipse 85% 26% at 40% 36%, rgb(90 255 175 / .8), transparent 70%),
      radial-gradient(ellipse 60% 22% at 68% 52%, rgb(60 200 255 / .55), transparent 70%),
      radial-gradient(circle at 18% 14%, #fff 0 .7%, transparent 1.2%),
      radial-gradient(circle at 82% 10%, #fff 0 .6%, transparent 1.1%),
      linear-gradient(180deg, #06142a, #0b2a3a 62%, #071119)`,
  },
  {
    id: 10, title: 'Chiều Mưa', artist: 'Quốc Huy', year: 2018, genre: 'Bolero', added: '3 tháng trước',
    songs: ['Chiều Mưa', 'Ga Chiều', 'Thương Về Quê Cũ', 'Đò Ngang', 'Lời Hẹn', 'Mưa Bên Hiên', 'Đêm Trăng Quê'],
    q: '', fmt: 'MP3 · 320 kbps', c: '#4f6d8f',
    art: `repeating-linear-gradient(100deg, transparent 0 3%, rgb(255 255 255 / .13) 3% 3.35%),
      radial-gradient(circle at 70% 25%, rgb(255 255 255 / .25), transparent 45%),
      linear-gradient(180deg, #8ea5c0 0%, #4f6d8f 55%, #26364a 100%)`,
  },
  {
    id: 11, title: 'Low Tide', artist: 'Saltwater', year: 2024, genre: 'Indie rock', added: '3 ngày trước',
    songs: ['Low Tide', 'Riptide', 'Daydream', 'Salt & Sun', 'Seaglass', 'Coastline', 'Breakwater', 'High Tide'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 44.1 kHz', c: '#1a8fb0', label: ['Low Tide', 'Saltwater'],
    art: `repeating-linear-gradient(180deg, transparent 0 4%, rgb(255 214 140 / .4) 4% 5%) 50% 100% / 34% 42% no-repeat,
      linear-gradient(transparent 58%, #0d6f8a 58%),
      radial-gradient(circle at 50% 58%, #ffd585 0 21%, transparent 21.5%),
      linear-gradient(180deg, #ffbfa3 0%, #f28b7e 58%)`,
  },
  {
    id: 12, title: 'Ánh Trăng', artist: 'Mai Chi', year: 2023, genre: 'V-Pop', added: '3 ngày trước',
    songs: ['Ánh Trăng', 'Nửa Vầng', 'Thức Đêm', 'Sao Băng', 'Ngân Hà', 'Lời Ru', 'Bình Minh'],
    q: 'Hi-Res', fmt: 'FLAC · 24-bit / 96 kHz', c: '#6b5bd6',
    art: `radial-gradient(circle at 61% 37%, #4637ab 0 15.5%, transparent 16%),
      radial-gradient(circle at 54% 42%, #f3eeff 0 18%, rgb(243 238 255 / .18) 18.5% 24%, transparent 24.5%),
      radial-gradient(circle at 20% 70%, #fff 0 .6%, transparent 1.1%),
      radial-gradient(circle at 80% 78%, #fff 0 .5%, transparent 1%),
      linear-gradient(200deg, #3d2f9c, #6b5bd6 55%, #1c1450)`,
  },
  {
    id: 13, title: 'Mưa Tháng Sáu', artist: 'Minh Khang', year: 2021, genre: 'V-Pop', added: '5 tháng trước',
    songs: ['Mưa Tháng Sáu', 'Ô Che', 'Hạt Mưa Đầu', 'Ướt Vai', 'Sấm Xa', 'Nắng Lên', 'Cầu Vồng'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 44.1 kHz', c: '#3d6e8f', label: ['Mưa Tháng Sáu', 'Minh Khang'],
    art: `repeating-linear-gradient(105deg, transparent 0 2.6%, rgb(255 255 255 / .15) 2.6% 2.9%),
      linear-gradient(180deg, #6fa0bf 0%, #3d6e8f 55%, #1b3346 100%)`,
  },
  {
    id: 14, title: 'Ngõ Nhỏ', artist: 'Minh Khang', year: 2019, genre: 'V-Pop', added: '5 tháng trước',
    songs: ['Ngõ Nhỏ', 'Đèn Vàng', 'Hàng Xóm', 'Bức Tường Cũ', 'Mùi Cơm Chiều', 'Tiếng Rao', 'Về Muộn'],
    q: 'Lossless', fmt: 'FLAC · 16-bit / 44.1 kHz', c: '#a0603a',
    art: `repeating-linear-gradient(90deg, transparent 0 14%, rgb(30 14 6 / .55) 14% 17%),
      linear-gradient(transparent 0 30%, rgb(255 220 160 / .35) 30% 34%, transparent 34%),
      radial-gradient(circle at 70% 30%, rgb(255 200 140 / .5), transparent 55%),
      linear-gradient(160deg, #c27a48, #6a3a1e)`,
  },
];

// Durations for the albums that list only song names.
ALBUMS.forEach((a) => {
  const raw = a.tracks || a.songs.map((title, i) => [title, 168 + ((a.id * 37 + i * 53) % 112)]);
  a.tracks = raw.map(([title, dur, artist]) => ({ title, dur, artist: artist || a.artist }));
});
const byId = (id) => ALBUMS.find((a) => a.id === Number(id));

const ARTISTS = {};
ALBUMS.forEach((a) => { (ARTISTS[a.artist] ||= { c: a.c, albums: 0 }).albums++; });

const PLAYLISTS = [
  { id: 101, name: 'Lái xe đêm', count: 31, covers: [1, 3, 7, 12] },
  { id: 102, name: 'Tập trung làm việc', count: 58, covers: [9, 4, 11, 5] },
  { id: 103, name: 'Chill cuối tuần', count: 17, covers: [8, 2, 6, 10] },
  { id: 104, name: 'Chạy bộ buổi sáng', count: 24, covers: [3] },
];
const playlist = (id) => PLAYLISTS.find((p) => p.id === id);

const QUICK = [{ a: 1 }, { p: 101 }, { a: 3 }, { a: 4 }, { a: 5 }, { p: 102 }, { a: 8 }, { a: 9 }];
const NEWEST = [1, 11, 12, 5, 7, 8, 2, 9];
const MOST_PLAYED = [[1, 2, 48], [3, 0, 41], [2, 1, 36], [5, 3, 30], [8, 2, 27], [9, 4, 22]];
const RECENT = [[1, 2], [1, 1], [12, 0], [3, 4], [5, 1], [4, 3], [8, 0], [2, 5], [11, 2], [7, 6]];
const SONGS = ALBUMS.flatMap((a) => a.tracks.map((_, i) => [a, i]))
  .sort(([a, i], [b, j]) => a.tracks[i].title.localeCompare(b.tracks[j].title, 'vi'))
  .slice(0, 24);

// Synced lyrics for “Đèn Đường” (album 1, track 3): [seconds, line].
const LYRICS = [
  [14, 'Đèn đường vàng hắt lên mái tóc em'],
  [21, 'Gió đêm mang theo mùi mưa vừa tạnh'],
  [28, 'Mình đi chậm thôi, phố còn dài lắm'],
  [35, 'Để anh nhớ thêm một chút nữa thôi'],
  [43, ''],
  [50, 'Sài Gòn đêm nay chẳng ai vội vã'],
  [57, 'Những ô cửa sổ vẫn còn sáng đèn'],
  [64, 'Hai chiếc bóng nghiêng trên vỉa hè'],
  [71, 'Dài ra rồi ngắn, rồi lại gần nhau'],
  [79, 'Nếu mai này mình không còn chung lối'],
  [86, 'Anh vẫn giữ con đường này cho em'],
  [93, 'Mỗi ngọn đèn là một lần anh nhớ'],
  [100, 'Sáng lên rồi tắt, sáng lên rồi tắt'],
  [108, ''],
  [118, 'Đèn đường ơi, soi giùm anh lối cũ'],
  [125, 'Nơi em cười khi trời vừa đổ mưa'],
  [132, 'Mình đi chậm thôi, đêm còn dài lắm'],
  [139, 'Để anh thương thêm một chút nữa thôi'],
  [147, ''],
  [160, 'Sài Gòn đêm nay chẳng ai vội vã'],
  [167, 'Những ô cửa sổ vẫn còn sáng đèn'],
  [174, 'Hai chiếc bóng nghiêng trên vỉa hè'],
  [181, 'Dài ra rồi ngắn, rồi lại gần nhau'],
  [190, 'Đèn đường vàng, và em, và anh'],
  [205, ''],
];

/* ── Helpers ───────────────────────────────────────────── */
const fmt = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
const norm = (s) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/gi, 'd').toLowerCase();
const eqBars = () => '<span class="eq" aria-hidden="true"><i></i><i></i><i></i></span>';
const badge = (a) => (a.q ? `<span class="badge">${a.q}</span>` : '');

/* ── Covers ─────────────────────────────────────────────── */
function cover(a) {
  const label = a.label
    ? `<span class="art-label"${a.ink ? ` style="color:${a.ink}"` : ''}>${a.label[0]}<small>${a.label[1]}</small></span>`
    : '';
  return `<div class="art" style="background:${a.art}">${label}</div>`;
}
// No artist photos in the canvas: a soft silhouette in the artist's colour.
function artistCover(name) {
  const c = ARTISTS[name].c;
  return `<div class="art round" style="background:
    radial-gradient(circle at 50% 40%, rgb(255 255 255 / .34) 0 16%, transparent 16.5%),
    radial-gradient(ellipse 33% 27% at 50% 96%, rgb(255 255 255 / .26) 0 99%, transparent 100%),
    linear-gradient(160deg, ${c}, color-mix(in srgb, ${c} 38%, #000))"></div>`;
}
// A playlist shows its first four album covers, or the first when it has fewer.
function playlistCover(p) {
  if (p.covers.length < 4) return cover(byId(p.covers[0]));
  return `<div class="art mosaic">${p.covers.map((id) => cover(byId(id))).join('')}</div>`;
}
