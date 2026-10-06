// Velox · Music on an Android tablet, in the manner of Spotify: the Music
// tab, an album page and Now Playing. Sample data only: covers are CSS
// gradients and the lyrics are made up. Tap an album to open it, tap the
// mini player for Now Playing. #np, #album-1 or #tab-songs open a screen.

/* ── State ──────────────────────────────────────────────── */
const state = {
  tab: 'all',
  quality: 'all',
  albumView: 'grid',
  history: 'recent',
  albumOpen: null,
  queue: { albumId: 1, index: 2 },
  pos: 66,
  playing: true,
  shuffle: false,
  repeat: 0, // 0 off · 1 all · 2 one
  panel: 'lyrics',
  rg: 'auto',
  clip: true,
  eq: 'headphone',
};
const LIB_KEYS = ['quality', 'albumView', 'history'];

const $ = (s) => document.querySelector(s);
const app = $('#app');
const cur = () => {
  const album = byId(state.queue.albumId);
  return { album, index: state.queue.index, track: album.tracks[state.queue.index] };
};
const isCurrent = (a, i) => state.queue.albumId === a.id && state.queue.index === i;

/* ── Pieces ─────────────────────────────────────────────── */
function albumCard(a) {
  return `<div class="card" role="button" tabindex="0" data-act="album" data-album="${a.id}" data-q="${norm(a.title + ' ' + a.artist)}">
    ${cover(a)}
    <div class="card-title">${state.queue.albumId === a.id ? eqBars() : ''}<span>${a.title}</span></div>
    <div class="card-sub">${badge(a)} ${a.artist} · ${a.year}</div>
  </div>`;
}
function artistCard(name) {
  return `<div class="card artist" role="button" tabindex="0" data-q="${norm(name)}">
    ${artistCover(name)}
    <div class="card-title"><span>${name}</span></div>
    <div class="card-sub">${ARTISTS[name].albums} album</div>
  </div>`;
}
function playlistCard(p) {
  return `<div class="card" role="button" tabindex="0" data-q="${norm(p.name)}">
    ${playlistCover(p)}
    <div class="card-title"><span>${p.name}</span></div>
    <div class="card-sub">${p.count} bài hát</div>
  </div>`;
}
const newPlaylistCard = () => `<div class="card" role="button" tabindex="0">
    <div class="art new">${icon('plus', 40)}</div>
    <div class="card-title"><span>Playlist mới</span></div>
    <div class="card-sub">Tạo playlist</div>
  </div>`;
function quickTile(item) {
  if (item.p) {
    const p = playlist(item.p);
    return `<div class="qa" role="button" tabindex="0">${playlistCover(p)}<span class="qa-title">${p.name}</span></div>`;
  }
  const a = byId(item.a);
  return `<div class="qa" role="button" tabindex="0" data-act="album" data-album="${a.id}">${cover(a)}<span class="qa-title">${a.title}</span>${state.queue.albumId === a.id ? eqBars() : ''}</div>`;
}

const moreBtn = () => `<button class="icon-btn dim" aria-label="Tuỳ chọn khác">${icon('ellipsis-vertical', 20)}</button>`;

// A song with its cover: home, history and the queue. `aside` false drops the
// right-hand text; `end` is the trailing button.
function trackRow(a, i, { rank, aside, end = 'more' } = {}) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  const endBtn = end === 'more' ? moreBtn()
    : end === 'remove' ? `<button class="icon-btn dim" aria-label="Xoá">${icon('x', 20)}</button>` : '';
  return `<div class="row${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}" data-q="${norm(t.title + ' ' + t.artist)}">
    ${rank ? `<span class="row-rank">${rank}</span>` : ''}
    ${cover(a)}
    <div class="row-main">
      <div class="row-title">${now ? eqBars() : ''}<span>${t.title}</span></div>
      <div class="row-sub ellipsis">${t.artist}</div>
    </div>
    ${aside === false ? '' : `<span class="row-aside">${aside ?? fmt(t.dur)}</span>`}
    ${endBtn}
  </div>`;
}
// A song on its album's page: number instead of cover, artist only when it differs.
function albumTrackRow(a, i) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  return `<div class="trow${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}">
    <span class="t-no">${now ? eqBars() : i + 1}</span>
    <div class="t-main"><div class="t-text">
      <div class="row-title"><span>${t.title}</span></div>
      ${t.artist !== a.artist ? `<div class="row-sub ellipsis">${t.artist}</div>` : ''}
    </div></div>
    <span class="t-dur">${fmt(t.dur)}</span>
    ${moreBtn()}
  </div>`;
}
function songRow([a, i], n) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  return `<div class="trow${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}" data-q="${norm(t.title + ' ' + t.artist)}">
    <span class="t-no">${now ? eqBars() : n + 1}</span>
    <div class="t-main">${cover(a)}<div class="t-text">
      <div class="row-title"><span>${t.title}</span></div>
      <div class="row-sub ellipsis">${t.artist}</div>
    </div></div>
    <span class="t-col">${a.title}</span>
    <span class="t-col">${a.added}</span>
    <span class="t-dur">${fmt(t.dur)}</span>
    ${moreBtn()}
  </div>`;
}
function albumListRow(a) {
  return `<div class="row" role="button" tabindex="0" data-act="album" data-album="${a.id}" data-q="${norm(a.title + ' ' + a.artist)}">
    ${cover(a)}
    <div class="row-main">
      <div class="row-title">${state.queue.albumId === a.id ? eqBars() : ''}<span>${a.title}</span></div>
      <div class="row-sub ellipsis">Album · ${a.artist} · ${a.year}</div>
    </div>
    <span class="row-aside">${badge(a)}</span>
    ${moreBtn()}
  </div>`;
}

const secHead = (title, tab) => `<div class="sec-head"><h2 class="sec-title">${title}</h2>
  <button class="sec-link" data-act="tab" data-tab="${tab}">Xem tất cả</button></div>`;
const searchBox = () => `<label class="lib-search">${icon('search', 16)}<input type="search" placeholder="Tìm nhạc…" aria-label="Tìm nhạc"></label>`;
const sortBtn = (label) => `<button class="sort-btn">${icon('arrow-down-up', 16)}${label}</button>`;
const seg = (key, options) => `<div class="seg">${options.map(([val, label]) =>
  `<button data-act="set" data-key="${key}" data-val="${val}" aria-pressed="${state[key] === val}">${label}</button>`).join('')}</div>`;

/* ── Music tab ──────────────────────────────────────────── */
const CHIPS = [['all', 'Tất cả'], ['albums', 'Album'], ['artists', 'Nghệ sĩ'], ['songs', 'Bài hát'], ['playlists', 'Playlist'], ['history', 'Lịch sử']];

function renderChips() {
  $('#chips').innerHTML = CHIPS.map(([id, label]) =>
    `<button class="chip" role="tab" aria-selected="${state.tab === id}" data-act="tab" data-tab="${id}">${label}</button>`).join('');
}

const VIEWS = {
  all: () => `
    <section class="sec"><div class="quick">${QUICK.map(quickTile).join('')}</div></section>
    <section class="sec">${secHead('Mới thêm vào thư viện', 'albums')}
      <div class="shelf hide-scrollbar">${NEWEST.map((id) => albumCard(byId(id))).join('')}</div></section>
    <section class="sec">${secHead('Nghe nhiều nhất', 'history')}
      <div class="rows-2">${MOST_PLAYED.map(([id, i, plays], n) => trackRow(byId(id), i, { rank: n + 1, aside: `${plays} lượt` })).join('')}</div></section>
    <section class="sec">${secHead('Nghệ sĩ của bạn', 'artists')}
      <div class="shelf hide-scrollbar">${Object.keys(ARTISTS).map(artistCard).join('')}</div></section>
    <section class="sec">${secHead('Playlist của bạn', 'playlists')}
      <div class="shelf hide-scrollbar">${newPlaylistCard()}${PLAYLISTS.map(playlistCard).join('')}</div></section>`,

  albums: () => {
    const list = ALBUMS.filter((a) => state.quality === 'all' || (state.quality === 'hires' ? a.q === 'Hi-Res' : a.q));
    return `<div class="toolbar">${searchBox()}
        ${seg('quality', [['all', 'Mọi định dạng'], ['lossless', 'Lossless'], ['hires', 'Hi-Res']])}
        <span class="spacer"></span>${sortBtn('Mới thêm')}
        <button class="icon-btn" data-act="set" data-key="albumView" data-val="${state.albumView === 'grid' ? 'list' : 'grid'}" aria-label="Đổi kiểu xem">${icon(state.albumView === 'grid' ? 'list' : 'layout-grid', 20)}</button>
      </div>
      ${state.albumView === 'grid'
        ? `<div class="lib-grid">${list.map(albumCard).join('')}</div>`
        : `<div class="tlist">${list.map(albumListRow).join('')}</div>`}`;
  },

  artists: () => `<div class="toolbar">${searchBox()}<span class="spacer"></span>${sortBtn('Tên')}</div>
    <div class="lib-grid">${Object.keys(ARTISTS).map(artistCard).join('')}</div>`,

  songs: () => `<div class="toolbar">${searchBox()}<span class="lib-count">1.248 bài hát</span>
      <span class="spacer"></span>${sortBtn('Tên')}
      <button class="pill-btn">${icon('shuffle', 16)}Trộn tất cả</button>
      <button class="play-fab sm" data-act="play" data-album="${SONGS[0][0].id}" data-index="${SONGS[0][1]}" aria-label="Phát">${icon('play', 20, true)}</button>
    </div>
    <div class="wide-table">
      <div class="thead"><span>#</span><span>Tiêu đề</span><span class="t-col">Album</span><span class="t-col">Ngày thêm</span><span class="t-dur">${icon('clock', 16)}</span><span></span></div>
      <div class="tlist">${SONGS.map(songRow).join('')}</div>
    </div>`,

  playlists: () => `<div class="toolbar"><span class="spacer"></span>${sortBtn('Gần đây')}</div>
    <div class="lib-grid">${newPlaylistCard()}${PLAYLISTS.map(playlistCard).join('')}</div>`,

  history: () => {
    const most = state.history === 'most';
    const rows = most
      ? MOST_PLAYED.map(([id, i, plays]) => trackRow(byId(id), i, { aside: `${plays} lượt` }))
      : RECENT.map(([id, i]) => trackRow(byId(id), i));
    return `<div class="toolbar">${seg('history', [['recent', 'Nghe gần đây'], ['most', 'Nghe nhiều nhất']])}
        <span class="spacer"></span><button class="pill-btn">${icon('trash-2', 16)}Xoá lịch sử</button></div>
      <div class="tlist">${rows.join('')}</div>`;
  },
};

function renderLib() {
  $('#lib-body').innerHTML = VIEWS[state.tab]();
}
function setTab(tab) {
  state.tab = tab;
  renderChips();
  renderLib();
  $('#library').scrollTop = 0;
}

/* ── Album page ─────────────────────────────────────────── */
function renderAlbum() {
  const a = byId(state.albumOpen);
  const total = a.tracks.reduce((s, t) => s + t.dur, 0);
  const more = ALBUMS.filter((x) => x.artist === a.artist && x.id !== a.id);
  const playIcon = icon(state.queue.albumId === a.id && state.playing ? 'pause' : 'play', 24, true);
  const page = $('#album');
  page.style.setProperty('--c', a.c);
  page.innerHTML = `
    <div class="album-bg" aria-hidden="true"></div>
    <header class="album-bar" id="album-bar">
      <button class="back" data-act="back" aria-label="Quay lại">${icon('arrow-left', 22)}</button>
      <span class="bar-title ellipsis">${a.title}</span>
      <button class="play-fab sm bar-play" data-act="play-album" data-album="${a.id}" aria-label="Phát">${playIcon}</button>
    </header>
    <div class="album-head">
      ${cover(a)}
      <div class="album-info">
        <div class="album-kind">Album ${badge(a)}</div>
        <h1 class="album-title">${a.title}</h1>
        <div class="album-meta">
          <span class="who">${artistCover(a.artist)}${a.artist}</span>
          <span class="dot">${a.year}</span>
          <span class="dot">${a.tracks.length} bài hát, ${Math.round(total / 60)} phút</span>
          <span class="dot">${a.genre}</span>
        </div>
        <div class="album-meta album-fmt">${a.fmt}</div>
      </div>
    </div>
    <div class="album-actions">
      <button class="icon-btn" aria-label="Thêm vào playlist">${icon('list-plus', 24)}</button>
      <button class="icon-btn" aria-label="Thêm vào hàng đợi">${icon('list-end', 24)}</button>
      <button class="icon-btn" aria-label="Tuỳ chọn khác">${icon('ellipsis-vertical', 24)}</button>
      <span class="spacer"></span>
      <button class="icon-btn${state.shuffle ? ' on' : ''}" data-act="shuffle" aria-label="Trộn bài">${icon('shuffle', 24)}</button>
      <button class="play-fab" data-act="play-album" data-album="${a.id}" aria-label="Phát">${playIcon}</button>
    </div>
    <div class="thead"><span>#</span><span>Tiêu đề</span><span class="t-dur">${icon('clock', 16)}</span><span></span></div>
    <div class="tlist">${a.tracks.map((_, i) => albumTrackRow(a, i)).join('')}</div>
    <div class="album-foot"><strong>Phát hành năm ${a.year}</strong>${a.tracks.length} bài hát · ${Math.floor(total / 60)} phút ${total % 60} giây<br>℗ ${a.year} ${a.artist}</div>
    ${more.length ? `<section class="sec">
      <div class="sec-head"><h2 class="sec-title">Thêm từ ${a.artist}</h2></div>
      <div class="shelf hide-scrollbar">${more.map(albumCard).join('')}</div></section>` : ''}`;
  onAlbumScroll();
}
function openAlbum(id) {
  const same = state.albumOpen === id;
  state.albumOpen = id;
  renderAlbum();
  if (!same) $('#album').scrollTop = 0;
  $('#album').classList.add('open');
  app.classList.add('detail');
}
function closeAlbum() {
  $('#album').classList.remove('open');
  app.classList.remove('detail');
  state.albumOpen = null;
}
function onAlbumScroll() {
  $('#album-bar')?.classList.toggle('scrolled', $('#album').scrollTop > 220);
}

/* ── Mini player, tab bar ───────────────────────────────── */
function renderMini() {
  const { album, track } = cur();
  $('#mini').innerHTML = `${cover(album)}
    <div class="mini-text">
      <div class="mini-title"><span>${track.title}</span>${badge(album)}</div>
      <div class="mini-sub ellipsis">${track.artist}</div>
    </div>
    <button class="icon-btn only-wide" data-act="prev" aria-label="Bài trước">${icon('skip-back', 22, true)}</button>
    <button class="icon-btn" data-act="toggle" aria-label="${state.playing ? 'Tạm dừng' : 'Phát'}">${icon(state.playing ? 'pause' : 'play', 24, true)}</button>
    <button class="icon-btn" data-act="next" aria-label="Bài tiếp">${icon('skip-forward', 22, true)}</button>
    <div class="mini-progress"><i id="mini-fill"></i></div>`;
}

// VeloxBottomTabBar: the app's own labels, in English in the source.
const TABS = [['Home', 'house'], ['Movies', 'film'], ['Series', 'tv'], ['Music', 'music'], ['Live TV', 'play-circle'], ['Browse', 'folder-open'], ['Favorites', 'heart']];
$('#tabbar').innerHTML = TABS.map(([label, ic]) => `<button class="tab"${label === 'Music' ? ' aria-current="page"' : ''}>
  <span class="tab-ico">${icon(ic, 21)}${label === 'Live TV' ? '<i class="live-dot"></i>' : ''}</span>${label}</button>`).join('');

/* ── Now Playing ────────────────────────────────────────── */
const PANELS = [['lyrics', 'Lời bài hát'], ['queue', 'Tiếp theo'], ['sound', 'Âm thanh']];
let lastLine = null;

function renderNP() {
  const { album, track } = cur();
  $('#np-from').textContent = album.title;
  $('#np-cover').innerHTML = cover(album);
  $('#np-title').textContent = track.title;
  $('#np-artist').textContent = track.artist;
  $('#np-format').innerHTML = `${badge(album)}<span class="ellipsis">${album.fmt}</span>${icon('chevron-down', 16)}`;
  $('#t-dur').textContent = fmt(track.dur);
  renderControls();
  renderPanel();
}
function renderControls() {
  const play = $('#btn-play');
  play.innerHTML = icon(state.playing ? 'pause' : 'play', 30, true);
  play.setAttribute('aria-label', state.playing ? 'Tạm dừng' : 'Phát');
  $('#btn-shuffle').classList.toggle('on', state.shuffle);
  const rep = $('#btn-repeat');
  rep.classList.toggle('on', state.repeat > 0);
  rep.innerHTML = icon(state.repeat === 2 ? 'repeat-1' : 'repeat');
}

function renderPanel() {
  $('#panel-tabs').innerHTML = PANELS.map(([id, label]) =>
    `<button class="chip" role="tab" aria-selected="${state.panel === id}" data-act="panel" data-panel="${id}">${label}</button>`).join('');
  const panel = $('#panel');
  panel.className = 'panel';
  lastLine = null;
  if (state.panel === 'lyrics') {
    const { album, index } = cur();
    if (album.id !== 1 || index !== 2) {
      panel.innerHTML = '<div class="panel-empty">Bài này chưa có lời</div>';
      return;
    }
    panel.classList.add('is-lyrics');
    panel.innerHTML = `<div class="panel-scroll lyrics" id="lyrics">
      ${LYRICS.map(([t, line]) => `<button class="lyric" data-act="lyric" data-t="${t}">${line || '♪'}</button>`).join('')}
      <p class="lyrics-src">Lời từ LRCLIB</p></div>`;
    updateLyrics(true);
  } else if (state.panel === 'queue') {
    const { album, index } = cur();
    const next = album.tracks.map((_, i) => i).filter((i) => i > index);
    panel.innerHTML = `<div class="panel-scroll queue">
      <h3>Đang phát</h3>${trackRow(album, index, { aside: false, end: 'none' })}
      <h3>Tiếp theo từ: ${album.title}</h3>
      ${next.map((i) => trackRow(album, i, { aside: false, end: 'remove' })).join('')}
      <p class="queue-more">+12 bài nữa</p></div>`;
  } else {
    panel.innerHTML = `<div class="panel-scroll sound">
      <p class="sound-for">Cho Sony WH-1000XM4 · mỗi thiết bị nghe lưu cài đặt riêng</p>
      <section class="sound-card">
        <h4>ReplayGain</h4>
        <p>Phát mọi bài to đều nhau, dựa vào tag trong file hoặc độ to server tự đo.</p>
        ${seg('rg', [['off', 'Tắt'], ['track', 'Theo bài'], ['album', 'Theo album'], ['auto', 'Tự động']])}
        <div class="sound-line"><span class="muted">Bài này: −6.2 dB (theo album)</span></div>
        <div class="sound-line"><span>Preamp</span><div class="slider"><i style="width:50%"></i><b style="left:50%"></b></div><span class="num">+0.0 dB</span></div>
        <div class="sound-line"><span>Chống vỡ tiếng</span><button class="switch" role="switch" aria-checked="${state.clip}" data-act="clip" aria-label="Chống vỡ tiếng"></button></div>
      </section>
      <section class="sound-card">
        <h4>Bộ cân bằng (EQ)</h4>
        ${seg('eq', [['bands', '10 băng'], ['headphone', 'Theo tai nghe']])}
        <div class="sound-line"><span><strong>Sony WH-1000XM4</strong><br><span class="muted">Đo bởi oratory1990 · Preamp −6.4 dB</span></span><button class="pill-btn">Đổi</button></div>
        <svg class="eq-curve" viewBox="0 0 300 88" preserveAspectRatio="none" aria-label="Đường EQ">
          <line x1="0" x2="300" y1="44" y2="44" stroke="rgb(255 255 255 / .2)" stroke-dasharray="4 4"/>
          <path d="M0 30 C 30 26, 50 34, 80 42 S 130 58, 160 50 S 210 30, 240 40 S 280 62, 300 56" fill="none" stroke="var(--accent)" stroke-width="2.5" vector-effect="non-scaling-stroke"/>
        </svg>
      </section>
      <section class="sound-card">
        <h4>Đường tín hiệu</h4>
        <dl class="signal">
          <dt>Nguồn</dt><dd>${cur().album.fmt} · Stereo</dd>
          <dt>Luồng phát</dt><dd>File gốc</dd>
          <dt>Xử lý</dt><dd>ReplayGain −6.2 dB (theo album)<br>EQ (Sony WH-1000XM4)</dd>
          <dt>Đầu ra</dt><dd>Sony WH-1000XM4 · Bluetooth</dd>
        </dl>
      </section></div>`;
  }
}

// Sung lines turn white; the line being sung stays a third of the way down.
function updateLyrics(jump) {
  const box = $('#lyrics');
  if (!box) return;
  const time = state.pos + 0.3;
  let line = -1;
  LYRICS.forEach(([t], i) => { if (t <= time) line = i; });
  if (line === lastLine && !jump) return;
  lastLine = line;
  const lines = box.querySelectorAll('.lyric');
  lines.forEach((el, i) => {
    el.classList.toggle('past', i < line);
    el.classList.toggle('active', i === line);
  });
  const el = lines[Math.max(line, 0)];
  box.scrollTo({ top: el.offsetTop - box.clientHeight * 0.32, behavior: jump ? 'auto' : 'smooth' });
}

function openNP() {
  const np = $('#np');
  np.classList.add('open');
  np.setAttribute('aria-hidden', 'false');
  updateLyrics(true);
}
function closeNP() {
  const np = $('#np');
  np.classList.remove('open');
  np.setAttribute('aria-hidden', 'true');
}

/* ── Playback ───────────────────────────────────────────── */
function progress(jump = false) {
  const { track } = cur();
  const p = `${Math.min(state.pos / track.dur, 1) * 100}%`;
  $('#seek-fill').style.width = p;
  $('#seek-thumb').style.left = p;
  $('#t-pos').textContent = fmt(state.pos);
  const mini = $('#mini-fill');
  if (mini) mini.style.width = p;
  if (state.panel === 'lyrics') updateLyrics(jump);
}

// Everything that shows the current song.
function refresh() {
  app.style.setProperty('--np-c', cur().album.c);
  app.classList.toggle('paused', !state.playing);
  renderMini();
  renderNP();
  renderLib();
  if (state.albumOpen) renderAlbum();
  progress(true);
}

function play(albumId, index) {
  state.queue = { albumId, index };
  state.pos = 0;
  state.playing = true;
  refresh();
}
function playAlbum(albumId) {
  if (state.queue.albumId === albumId) {
    state.playing = !state.playing;
    refresh();
  } else {
    play(albumId, 0);
  }
}
function step(dir, auto = false) {
  const a = cur().album;
  if ((auto && state.repeat === 2) || (dir < 0 && state.pos > 3)) {
    state.pos = 0;
    progress(true);
    return;
  }
  let i = state.queue.index + dir;
  if (dir > 0 && state.shuffle) i = (state.queue.index + 1 + Math.floor(Math.random() * (a.tracks.length - 1))) % a.tracks.length;
  if (i >= a.tracks.length) {
    i = 0;
    if (auto && state.repeat === 0) state.playing = false;
  }
  state.queue.index = Math.max(i, 0);
  state.pos = 0;
  refresh();
}

setInterval(() => {
  if (!state.playing) return;
  state.pos += 0.25;
  if (state.pos >= cur().track.dur) step(1, true);
  else progress();
}, 250);

/* ── Events ─────────────────────────────────────────────── */
document.addEventListener('click', (e) => {
  const el = e.target.closest('[data-act]');
  if (!el) return;
  const d = el.dataset;
  switch (d.act) {
    case 'tab': setTab(d.tab); break;
    case 'album': openAlbum(Number(d.album)); break;
    case 'back': closeAlbum(); break;
    case 'play': play(Number(d.album), Number(d.index)); break;
    case 'play-album': playAlbum(Number(d.album)); break;
    case 'toggle': state.playing = !state.playing; refresh(); break;
    case 'next': step(1); break;
    case 'prev': step(-1); break;
    case 'shuffle': state.shuffle = !state.shuffle; renderControls(); if (state.albumOpen) renderAlbum(); break;
    case 'repeat': state.repeat = (state.repeat + 1) % 3; renderControls(); break;
    case 'open-np': openNP(); break;
    case 'close-np': closeNP(); break;
    case 'panel': state.panel = d.panel; renderPanel(); break;
    case 'lyric': state.pos = Number(d.t); progress(); break;
    case 'clip': state.clip = !state.clip; renderPanel(); break;
    case 'set':
      state[d.key] = d.val;
      if (LIB_KEYS.includes(d.key)) renderLib(); else renderPanel();
      break;
    case 'seek': {
      const r = el.getBoundingClientRect();
      state.pos = Math.min(Math.max((e.clientX - r.left) / r.width, 0), 1) * cur().track.dur;
      progress(true);
      break;
    }
  }
});
// Search filters what the current view shows.
document.addEventListener('input', (e) => {
  if (!e.target.matches('.lib-search input')) return;
  const q = norm(e.target.value.trim());
  document.querySelectorAll('#lib-body [data-q]').forEach((el) => { el.hidden = Boolean(q) && !el.dataset.q.includes(q); });
});
document.addEventListener('keydown', (e) => {
  if (e.key !== 'Escape') return;
  if ($('#np').classList.contains('open')) closeNP();
  else if (state.albumOpen) closeAlbum();
});
$('#album').addEventListener('scroll', onAlbumScroll, { passive: true });
$('#library').addEventListener('scroll', () => {
  $('#lib-head').classList.toggle('scrolled', $('#library').scrollTop > 4);
}, { passive: true });

/* ── Start ──────────────────────────────────────────────── */
document.querySelectorAll('[data-icon]').forEach((el) => {
  el.insertAdjacentHTML('afterbegin', icon(el.dataset.icon, Number(el.dataset.size) || 24, el.hasAttribute('data-fill')));
});
renderChips();
refresh();

const hash = location.hash.slice(1);
if (hash === 'np') openNP();
else if (hash.startsWith('album')) openAlbum(Number(hash.split('-')[1]) || 1);
else if (hash.startsWith('tab-')) setTab(hash.slice(4));
