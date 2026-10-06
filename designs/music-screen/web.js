// Velox · Music on the web and in the desktop app (Tauri loads the same
// webapp/dist), in the manner of Spotify's desktop client: the library on the
// left, pages in the middle, what is playing on the right, the player bar at
// the bottom. Below 1024px it falls back to the app's mobile tab bar with a
// mini player. Sample data from data.js. #np, #album-1, #tab-songs or #queue
// open a screen.

/* ── State ──────────────────────────────────────────────── */
const state = {
  tab: 'all',
  q: '',
  libFilter: null,
  quality: 'all',
  albumView: 'grid',
  history: 'recent',
  albumOpen: null,
  queue: { albumId: 1, index: 2 },
  pos: 66,
  playing: true,
  shuffle: false,
  repeat: 0, // 0 off · 1 all · 2 one
  side: matchMedia('(min-width: 1280px)').matches ? 'now' : null, // 'now' · 'queue' · null
  panel: 'lyrics',
  rg: 'auto',
  clip: true,
  eq: 'headphone',
  vol: 0.7,
};
const LIB_KEYS = ['quality', 'albumView', 'history'];
const HOME_C = byId(1).c;

const $ = (s) => document.querySelector(s);
const $$ = (s) => document.querySelectorAll(s);
const app = $('#app');
const scroller = $('#main-scroll');
const isMini = () => matchMedia('(max-width: 1023px)').matches;
const cur = () => {
  const album = byId(state.queue.albumId);
  return { album, index: state.queue.index, track: album.tracks[state.queue.index] };
};
const isCurrent = (a, i) => state.queue.albumId === a.id && state.queue.index === i;
const isPlayingAlbum = (a) => state.queue.albumId === a.id && state.playing;
const hasLyrics = () => state.queue.albumId === 1 && state.queue.index === 2;
// Your own play count, as the history tab counts it.
const plays = (a, i) => MOST_PLAYED.find(([id, j]) => id === a.id && j === i)?.[2] ?? (a.id * 7 + i * 5) % 19;
const bio = (name) => (name === 'Minh Khang'
  ? 'Ca sĩ, nhạc sĩ người Sài Gòn. Anh viết về những con phố lúc nửa đêm, quán cà phê quen và những chuyến xe về muộn. “Đêm Sài Gòn” là album thứ ba của anh.'
  : `Nghệ sĩ ${ALBUMS.find((a) => a.artist === name).genre}. Có ${ARTISTS[name].albums} album trong thư viện của bạn.`);

/* ── Pieces ─────────────────────────────────────────────── */
const playFab = (a, size = 24, cls = '') => `<button class="play-fab${cls}" data-act="play-album" data-album="${a.id}" aria-label="${isPlayingAlbum(a) ? 'Tạm dừng' : 'Phát'} ${a.title}">${icon(isPlayingAlbum(a) ? 'pause' : 'play', size, true)}</button>`;
const moreBtn = () => `<button class="icon-btn hover-only" data-act="more" aria-label="Tuỳ chọn khác" title="Tuỳ chọn khác">${icon('ellipsis-vertical', 18)}</button>`;

function albumCard(a) {
  const now = state.queue.albumId === a.id;
  return `<div class="card${isPlayingAlbum(a) ? ' is-playing' : ''}" role="button" tabindex="0" data-act="album" data-album="${a.id}" data-q="${norm(a.title + ' ' + a.artist)}">
    <div class="card-cover">${cover(a)}${playFab(a)}</div>
    <div class="card-title">${now ? eqBars() : ''}<span>${a.title}</span></div>
    <div class="card-sub">${badge(a)} ${a.year} · ${a.artist}</div>
  </div>`;
}
function artistCard(name) {
  return `<div class="card artist" role="button" tabindex="0" data-q="${norm(name)}">
    <div class="card-cover">${artistCover(name)}</div>
    <div class="card-title"><span>${name}</span></div>
    <div class="card-sub">Nghệ sĩ · ${ARTISTS[name].albums} album</div>
  </div>`;
}
function playlistCard(p) {
  const first = byId(p.covers[0]);
  return `<div class="card" role="button" tabindex="0" data-q="${norm(p.name)}">
    <div class="card-cover">${playlistCover(p)}${playFab(first)}</div>
    <div class="card-title"><span>${p.name}</span></div>
    <div class="card-sub">Playlist · ${p.count} bài hát</div>
  </div>`;
}
const newPlaylistCard = () => `<div class="card" role="button" tabindex="0">
    <div class="card-cover"><div class="art new">${icon('plus', 40)}</div></div>
    <div class="card-title"><span>Playlist mới</span></div>
    <div class="card-sub">Tạo playlist</div>
  </div>`;
function quickTile(item) {
  if (item.p) {
    const p = playlist(item.p);
    const first = byId(p.covers[0]);
    return `<div class="qa" role="button" tabindex="0" data-c="${first.c}">${playlistCover(p)}<span class="qa-title">${p.name}</span>
      <span class="qa-end">${playFab(first, 16)}</span></div>`;
  }
  const a = byId(item.a);
  return `<div class="qa" role="button" tabindex="0" data-act="album" data-album="${a.id}" data-c="${a.c}">${cover(a)}<span class="qa-title">${a.title}</span>
    <span class="qa-end">${state.queue.albumId === a.id ? eqBars() : ''}${playFab(a, 16)}</span></div>`;
}

// A song with its cover: home, history, queue. `aside` false drops the
// right-hand text; `end` is the trailing button.
function trackRow(a, i, { rank, aside, end = 'more' } = {}) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  const endBtn = end === 'more' ? moreBtn()
    : end === 'remove' ? `<button class="icon-btn hover-only" data-act="remove" aria-label="Xoá khỏi hàng đợi" title="Xoá khỏi hàng đợi">${icon('x', 18)}</button>` : '';
  return `<div class="row${rank ? ' ranked' : ''}${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}" data-q="${norm(t.title + ' ' + t.artist)}">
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
// Number column: the number, bars while it plays, play or pause on hover.
const noCell = (now, n) => `<span class="t-no"><span class="n">${now ? eqBars() : n}</span><span class="p">${icon(now && state.playing ? 'pause' : 'play', 14, true)}</span></span>`;
const durCell = (t) => `<span class="t-dur"><button class="icon-btn hover-only" data-act="add" aria-label="Thêm vào playlist" title="Thêm vào playlist">${icon('circle-plus', 16)}</button>${fmt(t.dur)}</span>`;

function albumTrackRow(a, i) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  return `<div class="trow${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}">
    ${noCell(now, i + 1)}
    <div class="t-main"><div class="t-text">
      <div class="row-title"><span>${t.title}</span></div>
      <div class="row-sub ellipsis">${t.artist}</div>
    </div></div>
    <span class="t-col num">${plays(a, i)}</span>
    ${durCell(t)}
    ${moreBtn()}
  </div>`;
}
function songRow([a, i], n) {
  const t = a.tracks[i];
  const now = isCurrent(a, i);
  return `<div class="trow${now ? ' is-current' : ''}" role="button" tabindex="0" data-act="play" data-album="${a.id}" data-index="${i}" data-q="${norm(t.title + ' ' + t.artist + ' ' + a.title)}">
    ${noCell(now, n + 1)}
    <div class="t-main">${cover(a)}<div class="t-text">
      <div class="row-title"><span>${t.title}</span></div>
      <div class="row-sub ellipsis">${badge(a)} ${t.artist}</div>
    </div></div>
    <span class="t-col">${a.title}</span>
    <span class="t-col">${a.added}</span>
    ${durCell(t)}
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

const secHead = (title, tab) => `<div class="sec-head"><h2 class="sec-title" data-act="tab" data-tab="${tab}">${title}</h2>
  <button class="sec-link" data-act="tab" data-tab="${tab}">Xem tất cả</button></div>`;
const sortBtn = (label) => `<button class="sort-btn">${icon('arrow-down-up', 16)}${label}</button>`;
const seg = (key, options) => `<div class="seg">${options.map(([val, label]) =>
  `<button data-act="set" data-key="${key}" data-val="${val}" aria-pressed="${state[key] === val}">${label}</button>`).join('')}</div>`;

/* ── Library panel ──────────────────────────────────────── */
const LIB_ITEMS = [{ p: 101 }, { a: 1 }, { r: 'Minh Khang' }, { a: 12 }, { p: 102 }, { a: 3 }, { a: 5 }, { r: 'Hà Linh' },
  { p: 103 }, { a: 11 }, { a: 7 }, { a: 8 }, { p: 104 }, { a: 4 }, { r: 'The Lanterns' }, { a: 9 }, { a: 2 }, { a: 6 }, { r: 'Aria Vale' }, { a: 10 }];
const LIB_FILTERS = [['playlists', 'Playlist'], ['albums', 'Album'], ['artists', 'Nghệ sĩ']];
const kindOf = (item) => (item.p ? 'playlists' : item.r ? 'artists' : 'albums');

function libItem(item) {
  if (item.p) {
    const p = playlist(item.p);
    return `<div class="li" role="button" tabindex="0" title="${p.name}">${playlistCover(p)}
      <div class="li-text min0"><div class="li-title ellipsis">${p.name}</div><div class="li-sub ellipsis">Playlist · ${p.count} bài hát</div></div></div>`;
  }
  if (item.r) {
    return `<div class="li" role="button" tabindex="0" title="${item.r}">${artistCover(item.r)}
      <div class="li-text min0"><div class="li-title ellipsis">${item.r}</div><div class="li-sub ellipsis">Nghệ sĩ</div></div></div>`;
  }
  const a = byId(item.a);
  const cls = `${state.queue.albumId === a.id ? ' is-current' : ''}${state.albumOpen === a.id ? ' is-open' : ''}`;
  return `<div class="li${cls}" role="button" tabindex="0" data-act="album" data-album="${a.id}" title="${a.title}">${cover(a)}
    <div class="li-text min0"><div class="li-title ellipsis">${a.title}</div><div class="li-sub ellipsis">Album · ${a.artist}</div></div>
    ${isPlayingAlbum(a) ? `<span class="li-now">${icon('volume-2', 16)}</span>` : ''}</div>`;
}
function renderLibPanel() {
  const f = state.libFilter;
  $('#lib-chips').innerHTML = (f ? `<button class="chip close" data-act="lib-filter" data-val="" aria-label="Bỏ lọc">${icon('x', 16)}</button>` : '')
    + LIB_FILTERS.filter(([id]) => !f || f === id).map(([id, label]) =>
      `<button class="chip" aria-pressed="${f === id}" data-act="lib-filter" data-val="${id}">${label}</button>`).join('');
  $('#lib-list').innerHTML = LIB_ITEMS.filter((item) => !f || kindOf(item) === f).map(libItem).join('');
}

/* ── Music home ─────────────────────────────────────────── */
const CHIPS = [['all', 'Tất cả'], ['albums', 'Album'], ['artists', 'Nghệ sĩ'], ['songs', 'Bài hát'], ['playlists', 'Playlist'], ['history', 'Lịch sử']];

const VIEWS = {
  all: () => `
    <section class="sec"><div class="quick">${QUICK.map(quickTile).join('')}</div></section>
    <section class="sec">${secHead('Mới thêm vào thư viện', 'albums')}
      <div class="shelf">${NEWEST.map((id) => albumCard(byId(id))).join('')}</div></section>
    <section class="sec">${secHead('Nghe nhiều nhất', 'history')}
      <div class="rows-2">${MOST_PLAYED.map(([id, i, n], k) => trackRow(byId(id), i, { rank: k + 1, aside: `${n} lượt` })).join('')}</div></section>
    <section class="sec">${secHead('Nghệ sĩ của bạn', 'artists')}
      <div class="shelf">${Object.keys(ARTISTS).map(artistCard).join('')}</div></section>
    <section class="sec">${secHead('Playlist của bạn', 'playlists')}
      <div class="shelf">${newPlaylistCard()}${PLAYLISTS.map(playlistCard).join('')}</div></section>`,

  albums: () => {
    const list = ALBUMS.filter((a) => state.quality === 'all' || (state.quality === 'hires' ? a.q === 'Hi-Res' : a.q));
    return `<div class="toolbar">
        ${seg('quality', [['all', 'Mọi định dạng'], ['lossless', 'Lossless'], ['hires', 'Hi-Res']])}
        <span class="lib-count">${list.length} album</span>
        <span class="spacer"></span>${sortBtn('Mới thêm')}
        <button class="icon-btn" data-act="set" data-key="albumView" data-val="${state.albumView === 'grid' ? 'list' : 'grid'}" aria-label="Đổi kiểu xem" title="Đổi kiểu xem">${icon(state.albumView === 'grid' ? 'list' : 'layout-grid', 18)}</button>
      </div>
      ${state.albumView === 'grid'
        ? `<div class="lib-grid">${list.map(albumCard).join('')}</div>`
        : `<div class="rows">${list.map(albumListRow).join('')}</div>`}`;
  },

  artists: () => `<div class="toolbar"><span class="lib-count">${Object.keys(ARTISTS).length} nghệ sĩ</span><span class="spacer"></span>${sortBtn('Tên')}</div>
    <div class="lib-grid">${Object.keys(ARTISTS).sort((a, b) => a.localeCompare(b, 'vi')).map(artistCard).join('')}</div>`,

  songs: () => `<div class="toolbar">
      <button class="play-fab sm" data-act="play" data-album="${SONGS[0][0].id}" data-index="${SONGS[0][1]}" aria-label="Phát tất cả">${icon('play', 20, true)}</button>
      <button class="pill-btn">${icon('shuffle', 16)}Trộn tất cả</button>
      <span class="lib-count">1.248 bài hát</span>
      <span class="spacer"></span>${sortBtn('Tên')}
    </div>
    <div class="wide-table">
      <div class="thead"><span class="t-no">#</span><span>Tiêu đề</span><span class="t-col">Album</span><span class="t-col">Ngày thêm</span><span class="t-dur">${icon('clock', 16)}</span><span></span></div>
      ${SONGS.map(songRow).join('')}
    </div>`,

  playlists: () => `<div class="toolbar"><span class="lib-count">${PLAYLISTS.length} playlist</span><span class="spacer"></span>${sortBtn('Gần đây')}</div>
    <div class="lib-grid">${newPlaylistCard()}${PLAYLISTS.map(playlistCard).join('')}</div>`,

  history: () => {
    const rows = state.history === 'most'
      ? MOST_PLAYED.map(([id, i, n], k) => trackRow(byId(id), i, { rank: k + 1, aside: `${n} lượt` }))
      : RECENT.map(([id, i]) => trackRow(byId(id), i));
    return `<div class="toolbar">${seg('history', [['recent', 'Nghe gần đây'], ['most', 'Nghe nhiều nhất']])}
        <span class="spacer"></span><button class="pill-btn">${icon('trash-2', 16)}Xoá lịch sử</button></div>
      <div class="rows">${rows.join('')}</div>`;
  },
};

function homePage() {
  // The web app hides search on the playlist and history tabs.
  const search = !['playlists', 'history'].includes(state.tab);
  return `<header class="main-head" id="main-head">
      <h1 class="vh">Âm nhạc</h1>
      <div class="chips" role="tablist">${CHIPS.map(([id, label]) =>
        `<button class="chip" role="tab" aria-selected="${state.tab === id}" data-act="tab" data-tab="${id}">${label}</button>`).join('')}</div>
      ${search ? `<label class="search-pill">${icon('search', 18)}<input type="search" placeholder="Tìm nhạc…" aria-label="Tìm nhạc" value="${state.q}"></label>` : ''}
    </header>
    <div class="main-content">${state.tab === 'all' ? VIEWS.all() : `<section class="sec">${VIEWS[state.tab]()}</section>`}</div>`;
}

/* ── Album page ─────────────────────────────────────────── */
function albumPage(a) {
  const total = a.tracks.reduce((s, t) => s + t.dur, 0);
  const more = ALBUMS.filter((x) => x.artist === a.artist && x.id !== a.id);
  return `<header class="main-head album-head-bar" id="main-head">
      <button class="nav-circle" data-act="back" aria-label="Quay lại" title="Quay lại">${icon('arrow-left', 18)}</button>
      ${playFab(a, 20, ' sm head-play')}
      <span class="head-title ellipsis">${a.title}</span>
    </header>
    <div class="album-page" style="--c:${a.c}">
      <div class="album-hero">
        <div class="album-cover">${cover(a)}</div>
        <div class="album-info">
          <div class="album-kind">Album ${badge(a)}</div>
          <h1 class="album-title">${a.title}</h1>
          <div class="album-meta">
            <span class="who">${artistCover(a.artist)}${a.artist}</span>
            <span class="dot">${a.year}</span>
            <span class="dot">${a.tracks.length} bài hát, ${Math.round(total / 60)} phút</span>
            <span class="dot">${a.genre}</span>
          </div>
        </div>
      </div>
      <div class="album-body">
        <div class="album-actions">
          ${playFab(a, 26)}
          <button class="act${state.shuffle ? ' on' : ''}" data-act="shuffle" aria-label="Trộn bài" title="Trộn bài">${icon('shuffle', 28)}</button>
          <button class="act" aria-label="Thêm vào playlist" title="Thêm vào playlist">${icon('circle-plus', 28)}</button>
          <button class="act" aria-label="Thêm vào hàng đợi" title="Thêm vào hàng đợi">${icon('list-end', 28)}</button>
          <button class="act" aria-label="Tuỳ chọn khác" title="Tuỳ chọn khác">${icon('ellipsis-vertical', 28)}</button>
          <span class="spacer"></span>
          <button class="sort-btn">Danh sách${icon('list', 16)}</button>
        </div>
        <div class="album-table">
          <div class="thead"><span class="t-no">#</span><span>Tiêu đề</span><span class="t-col">Lượt nghe</span><span class="t-dur">${icon('clock', 16)}</span><span></span></div>
          ${a.tracks.map((_, i) => albumTrackRow(a, i)).join('')}
        </div>
        <div class="album-foot"><strong>Phát hành năm ${a.year}</strong>${a.tracks.length} bài hát · ${Math.floor(total / 60)} phút ${total % 60} giây · ${a.fmt}<br>℗ ${a.year} ${a.artist}</div>
        ${more.length ? `<section class="sec">
          <div class="sec-head"><h2 class="sec-title">Thêm từ ${a.artist}</h2></div>
          <div class="shelf">${more.map(albumCard).join('')}</div></section>` : ''}
      </div>
    </div>`;
}

let homeTop = 0;
function renderMain(resetScroll = true) {
  const top = scroller.scrollTop;
  const a = state.albumOpen && byId(state.albumOpen);
  $('#main').style.setProperty('--page-c', a ? a.c : HOME_C);
  $('#main-body').innerHTML = a ? albumPage(a) : homePage();
  scroller.scrollTop = resetScroll ? 0 : top;
  if (!a && state.q) applyFilter();
  onMainScroll();
}
function openAlbum(id) {
  if (!state.albumOpen) homeTop = scroller.scrollTop;
  const same = state.albumOpen === id;
  state.albumOpen = id;
  renderMain(!same);
  renderLibPanel();
}
function closeAlbum() {
  state.albumOpen = null;
  renderMain();
  scroller.scrollTop = homeTop;
  renderLibPanel();
}
function setTab(tab) {
  state.albumOpen = null;
  state.tab = tab;
  renderMain();
  renderLibPanel();
}
function onMainScroll() {
  const head = $('#main-head');
  const hero = $('.album-hero');
  head.classList.toggle('scrolled', scroller.scrollTop > (hero ? hero.offsetHeight - 80 : 8));
}
function applyFilter() {
  const q = norm(state.q.trim());
  $$('#main-body [data-q]').forEach((el) => { el.hidden = Boolean(q) && !el.dataset.q.includes(q); });
}

/* ── Now playing view, queue ────────────────────────────── */
function renderSide() {
  app.classList.toggle('side-open', Boolean(state.side));
  $('#bar-side').classList.toggle('on', state.side === 'now');
  $('#bar-queue').classList.toggle('on', state.side === 'queue');
  const side = $('#side');
  if (!state.side) {
    side.innerHTML = '';
    return;
  }
  const { album, index, track } = cur();
  const close = `<button class="icon-btn" data-act="side" data-mode="" aria-label="Đóng" title="Đóng">${icon('x', 18)}</button>`;
  if (state.side === 'queue') {
    const next = album.tracks.map((_, i) => i).filter((i) => i > index);
    side.innerHTML = `<header class="side-head"><strong class="spacer">Hàng đợi</strong>${close}</header>
      <div class="side-scroll queue">
        <h3>Đang phát</h3>${trackRow(album, index, { aside: false, end: 'none' })}
        <h3>Tiếp theo từ: ${album.title}</h3>
        ${next.map((i) => trackRow(album, i, { aside: false, end: 'remove' })).join('')}
        <p class="queue-more">+12 bài nữa</p>
      </div>`;
    return;
  }
  const next = index + 1 < album.tracks.length ? index + 1 : null;
  side.innerHTML = `<header class="side-head">
      <strong class="ellipsis" data-act="album" data-album="${album.id}">${album.title}</strong><span class="spacer"></span>
      <button class="icon-btn" aria-label="Tuỳ chọn khác" title="Tuỳ chọn khác">${icon('ellipsis-vertical', 18)}</button>${close}
    </header>
    <div class="side-scroll">
      <div class="side-cover" data-act="open-np" role="button" aria-label="Mở trình phát">${cover(album)}</div>
      <div class="side-title-row">
        <div class="spacer min0">
          <a class="side-title ellipsis link" data-act="album" data-album="${album.id}">${track.title}</a>
          <a class="side-artist ellipsis link">${track.artist}</a>
        </div>
        <button class="icon-btn" aria-label="Thêm vào playlist" title="Thêm vào playlist">${icon('circle-plus', 22)}</button>
      </div>
      <button class="format" data-act="panel-open" data-panel="sound" title="Âm thanh">${badge(album)}<span class="ellipsis">${album.fmt}</span></button>
      ${hasLyrics() ? `<section class="side-card lyrics-card">
        <div class="side-card-head">Lời bài hát<button class="side-card-link" data-act="lyrics">Mở rộng</button></div>
        <div class="lyrics-mini" id="lyrics-mini"></div>
      </section>` : ''}
      <section class="side-card">
        <div class="artist-img">${artistCover(album.artist)}<span>Về nghệ sĩ</span></div>
        <div class="artist-body"><strong>${album.artist}</strong><p>${bio(album.artist)}</p></div>
      </section>
      <section class="side-card">
        <div class="side-card-head">Bài tiếp theo<button class="side-card-link" data-act="side" data-mode="queue">Mở hàng đợi</button></div>
        ${next === null ? '<p class="lyrics-empty">Hết album, hàng đợi trống.</p>' : trackRow(album, next, { aside: false, end: 'none' })}
      </section>
      <section class="side-card">
        <div class="side-card-head">Đường tín hiệu</div>
        <dl class="signal">
          <dt>Nguồn</dt><dd>${album.fmt} · Stereo</dd>
          <dt>Luồng phát</dt><dd>File gốc</dd>
          <dt>Xử lý</dt><dd>ReplayGain −6.2 dB (theo album)</dd>
          <dt>Đầu ra</dt><dd>Âm thanh của trình duyệt</dd>
        </dl>
      </section>
    </div>`;
  lastLine = null;
  updateLyrics(true);
}

/* ── Player bar ─────────────────────────────────────────── */
function renderBar() {
  const { album, track } = cur();
  $('#bar-cover').innerHTML = cover(album);
  const title = $('#bar-title');
  title.textContent = track.title;
  title.dataset.album = album.id;
  $('#bar-artist').textContent = track.artist;
  $$('.js-dur').forEach((el) => { el.textContent = fmt(track.dur); });
}
function renderControls() {
  const label = state.playing ? 'Tạm dừng' : 'Phát';
  const ico = state.playing ? 'pause' : 'play';
  [['#bar-play', 16], ['#np-play', 30]].forEach(([id, size]) => {
    const b = $(id);
    b.innerHTML = icon(ico, size, true);
    b.setAttribute('aria-label', label);
    b.title = label;
  });
  [['#bar-shuffle', 18], ['#np-shuffle', 24]].forEach(([id]) => $(id).classList.toggle('on', state.shuffle));
  [['#bar-repeat', 18], ['#np-repeat', 24]].forEach(([id, size]) => {
    const b = $(id);
    b.classList.toggle('on', state.repeat > 0);
    b.innerHTML = icon(state.repeat === 2 ? 'repeat-1' : 'repeat', size);
  });
}
function renderVol() {
  const p = `${state.vol * 100}%`;
  $$('[data-act="vol"]').forEach((el) => {
    el.querySelector('.pbar-fill').style.width = p;
    el.querySelector('.pbar-thumb').style.left = p;
  });
}

// MobileTabBar, below lg.
const MOBILE_TABS = [['Trang chủ', 'house'], ['Phim lẻ', 'film'], ['Phim bộ', 'tv'], ['Âm nhạc', 'music'], ['Truyền hình', 'monitor-play', true], ['Duyệt phim', 'folder-open']];
$('#tabbar').innerHTML = MOBILE_TABS.map(([label, ic, live]) => {
  const active = label === 'Âm nhạc';
  return `<a class="relative flex flex-col items-center gap-1 rounded-sm px-2 py-2 text-[11px] font-medium transition-colors ${active ? 'text-white' : 'text-fog-500'}"${active ? ' aria-current="page"' : ''}>
    <div class="relative">${icon(ic, 19)}${live ? '<span class="absolute -right-1 -top-1 h-2.5 w-2.5 rounded-full bg-crimson-500"><span class="live-dot absolute inset-0 rounded-full bg-crimson-500"></span></span>' : ''}</div>
    <span>${label}</span></a>`;
}).join('');

// The mini player sits on the tab bar; at phone width its labels wrap and
// the bar grows taller than the 4rem the web app allows for.
const tabbar = $('#tabbar').parentElement;
new ResizeObserver(() => app.style.setProperty('--tabbar-h', `${tabbar.offsetHeight}px`)).observe(tabbar);

/* ── Full-screen player ─────────────────────────────────── */
const PANELS = [['lyrics', 'Lời bài hát'], ['queue', 'Tiếp theo'], ['sound', 'Âm thanh']];
let lastLine = null;

function renderNP() {
  const { album, track } = cur();
  $('#np-from').textContent = album.title;
  $('#np-cover').innerHTML = cover(album);
  $('#np-title').textContent = track.title;
  $('#np-artist').textContent = track.artist;
  $('#np-format').innerHTML = `${badge(album)}<span class="ellipsis">${album.fmt}</span>${icon('chevron-down', 16)}`;
  renderPanel();
}
function renderPanel() {
  $('#panel-tabs').innerHTML = PANELS.map(([id, label]) =>
    `<button class="chip" role="tab" aria-selected="${state.panel === id}" data-act="panel" data-panel="${id}">${label}</button>`).join('');
  const panel = $('#np-panel');
  panel.className = 'np-panel';
  lastLine = null;
  const { album, index } = cur();
  if (state.panel === 'lyrics') {
    if (!hasLyrics()) {
      panel.innerHTML = '<div class="panel-empty">Bài này chưa có lời</div>';
      return;
    }
    panel.classList.add('is-lyrics');
    panel.innerHTML = `<div class="panel-scroll lyrics" id="lyrics">
      ${LYRICS.map(([t, line]) => `<button class="lyric" data-act="lyric" data-t="${t}">${line || '♪'}</button>`).join('')}
      <p class="lyrics-src">Lời từ LRCLIB</p></div>`;
    updateLyrics(true);
  } else if (state.panel === 'queue') {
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
          <dt>Nguồn</dt><dd>${album.fmt} · Stereo</dd>
          <dt>Luồng phát</dt><dd>File gốc</dd>
          <dt>Xử lý</dt><dd>ReplayGain −6.2 dB (theo album)<br>EQ (Sony WH-1000XM4)</dd>
          <dt>Đầu ra</dt><dd>Âm thanh của trình duyệt</dd>
        </dl>
      </section></div>`;
  }
}

// Sung lines turn white. The side card shows the line being sung with one
// line before it; full screen keeps it a third of the way down.
function updateLyrics(jump) {
  const time = state.pos + 0.3;
  let line = -1;
  LYRICS.forEach(([t], i) => { if (t <= time) line = i; });
  if (line === lastLine && !jump) return;
  lastLine = line;
  const mini = $('#lyrics-mini');
  if (mini) {
    const start = Math.max(Math.min(line - 1, LYRICS.length - 5), 0);
    mini.innerHTML = LYRICS.slice(start, start + 5).map(([, text], k) => {
      const i = start + k;
      return `<p class="${i < line ? 'past' : i === line ? 'active' : ''}">${text || '♪'}</p>`;
    }).join('');
  }
  const box = $('#lyrics');
  if (!box) return;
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
  const p = `${Math.min(state.pos / cur().track.dur, 1) * 100}%`;
  $$('[data-act="seek"]').forEach((el) => {
    el.querySelector('.pbar-fill').style.width = p;
    el.querySelector('.pbar-thumb').style.left = p;
  });
  $$('.js-pos').forEach((el) => { el.textContent = fmt(state.pos); });
  $('#mini-fill').style.width = p;
  updateLyrics(jump);
}

// Everything that shows the current song.
function refresh() {
  app.style.setProperty('--np-c', cur().album.c);
  app.classList.toggle('paused', !state.playing);
  renderBar();
  renderControls();
  renderNP();
  renderLibPanel();
  renderMain(false);
  renderSide();
  progress(true);
}

function play(albumId, index) {
  state.queue = { albumId, index };
  state.pos = 0;
  state.playing = true;
  refresh();
}
function playAlbum(albumId) {
  if (state.queue.albumId === albumId) toggle();
  else play(albumId, 0);
}
function toggle() {
  state.playing = !state.playing;
  refresh();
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
const ratio = (e, el) => {
  const r = el.getBoundingClientRect();
  return Math.min(Math.max((e.clientX - r.left) / r.width, 0), 1);
};
document.addEventListener('click', (e) => {
  // The mini player opens the full-screen player, except its buttons.
  if (isMini() && e.target.closest('#bar') && !e.target.closest('.bar-controls')) {
    openNP();
    return;
  }
  const el = e.target.closest('[data-act]');
  if (!el) return;
  const d = el.dataset;
  switch (d.act) {
    case 'tab': setTab(d.tab); break;
    case 'album': openAlbum(Number(d.album)); break;
    case 'back': closeAlbum(); break;
    case 'play': {
      const a = byId(d.album);
      if (isCurrent(a, Number(d.index))) toggle(); else play(a.id, Number(d.index));
      break;
    }
    case 'play-album': playAlbum(Number(d.album)); break;
    case 'toggle': toggle(); break;
    case 'next': step(1); break;
    case 'prev': step(-1); break;
    case 'shuffle': state.shuffle = !state.shuffle; renderControls(); if (state.albumOpen) renderMain(false); break;
    case 'repeat': state.repeat = (state.repeat + 1) % 3; renderControls(); break;
    case 'open-np': openNP(); break;
    case 'close-np': closeNP(); break;
    case 'lyrics': state.panel = 'lyrics'; renderPanel(); openNP(); break;
    case 'side': state.side = d.mode && state.side !== d.mode ? d.mode : null; renderSide(); break;
    case 'lib-filter': state.libFilter = d.val || null; renderLibPanel(); break;
    case 'panel': state.panel = d.panel; renderPanel(); break;
    case 'panel-open': state.panel = d.panel; renderPanel(); openNP(); break;
    case 'lyric': state.pos = Number(d.t); progress(); break;
    case 'clip': state.clip = !state.clip; renderPanel(); break;
    case 'set':
      state[d.key] = d.val;
      if (LIB_KEYS.includes(d.key)) renderMain(false); else renderPanel();
      break;
    case 'seek': state.pos = ratio(e, el) * cur().track.dur; progress(true); break;
    case 'vol': state.vol = ratio(e, el); renderVol(); break;
    // add, more, remove: menus the design does not draw
  }
});
document.addEventListener('input', (e) => {
  if (!e.target.matches('.search-pill input')) return;
  state.q = e.target.value;
  applyFilter();
});
document.addEventListener('keydown', (e) => {
  if (e.key !== 'Escape') return;
  if ($('#np').classList.contains('open')) closeNP();
  else if (state.albumOpen) closeAlbum();
});
scroller.addEventListener('scroll', onMainScroll, { passive: true });
// The home colour follows the quick-access tile under the pointer.
$('#main-body').addEventListener('mouseover', (e) => {
  if (state.albumOpen) return;
  const tile = e.target.closest('.qa');
  $('#main').style.setProperty('--page-c', tile ? tile.dataset.c : HOME_C);
});
$('#main-body').addEventListener('mouseleave', () => {
  if (!state.albumOpen) $('#main').style.setProperty('--page-c', HOME_C);
});

/* ── Start ──────────────────────────────────────────────── */
$$('[data-icon]').forEach((el) => {
  el.insertAdjacentHTML('afterbegin', icon(el.dataset.icon, Number(el.dataset.size) || 24, el.hasAttribute('data-fill')));
});
renderVol();
refresh();

const hash = location.hash.slice(1);
if (hash === 'np') openNP();
else if (hash === 'queue') { state.side = 'queue'; renderSide(); }
else if (hash.startsWith('album')) openAlbum(Number(hash.split('-')[1]) || 1);
else if (hash.startsWith('tab-') && VIEWS[hash.slice(4)]) setTab(hash.slice(4));
