# Velox — design system ("Default")

Guide for designing screens for the Velox **web app** (`webapp/`, React 19 + Tailwind 4).
Values come from `webapp/src/index.css` and the compiled CSS in `kit/app.css`. The Android app
(`android/…/ui/theme/Color.kt`) uses slightly different values and is not covered here.

## Using the kit in a design

```html
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700;800&display=swap">
<link rel="stylesheet" href="../systems/default/tokens.css">
<link rel="stylesheet" href="../systems/default/kit/app.css">
```

- `kit/app.css` is the real compiled stylesheet (`webapp/dist/assets/src-*.css`, Tailwind v4.2.2, built
  2026-10-06). It also sets the page base: black `body`, white text, Inter, dark scrollbars, white
  focus ring, crimson text selection. It holds **only the utilities the app's source uses**. Before you use a class, check it is
  there (`grep -F '.bg-ink-200{' kit/app.css`, escaping like `.bg-black\/70`, `.lg\:grid`). If a class is
  missing, put a small rule in the design's own `<style>` block. Don't add classes the app doesn't have.
- The font is loaded from Google Fonts, the same way `webapp/index.html` does it. app.css has no `@font-face`
  rules and no `url()`, so `kit/fonts/` is not needed.
- **Icons**: the app uses Lucide icons only, through `react-icons/lu`. The 90 icons it imports are in
  `kit/icons/<kebab-name>.svg` (`LuChevronLeft` → `chevron-left.svg`). They are 24×24 line icons that use
  `stroke="currentColor"`. Paste the SVG **inline**, which is what react-icons renders anyway. Set
  `width`/`height` to the `size` the code passes, and colour it with a `text-*` class. Filled play/pause
  icons add `fill-current` (or `fill-white`). An `<img src>` icon always renders black.
- There is no image service in the canvas. For poster or backdrop art, use the app's own placeholders.
  `poster poster-tint-0`…`poster-tint-6` are muted tints with diagonal hatching, in index.css. Or use the
  "no poster" fallback: `bg-netflix-gray` + film icon + title.

## Brand character

Velox is a self-hosted home cinema that deliberately feels like **Netflix**. It is dark-only and
content-first: posters and backdrops carry the colour. The chrome stays black, near-black and grey,
with one saturated **crimson** accent for primary actions, progress and "live" signals. The newer
surfaces (navbar, Live TV, Music) look like an editorial streaming service. They use square-ish 4px
corners, deep soft shadows, small uppercase labels with very wide letter-spacing, and tight,
heavy display type. Copy is short and plain (“Continue Watching”, “See all →”, “WATCH”).

## Colour

Dark only. There is no light theme, so never design a light variant.

### Two vocabularies for the same values (important)

`index.css` defines two token sets with **identical hex values**:

| New (ink / fog / crimson) — used by | Legacy (netflix-*) + Tailwind `gray-*` — used by |
|---|---|
| Navbar, MobileTabBar, Logo, Live TV, Music (the newest code, from 2026-04 on) | Home, Movies/Series, detail pages, Settings, Login/Setup, modals |
| `bg-ink-0` `bg-ink-50` `bg-ink-200` `text-fog-500` `bg-crimson-500` | `bg-netflix-black` `bg-netflix-dark` `bg-netflix-gray` `text-gray-400` `bg-netflix-red` |
| neutral greys, `rounded-sm`, `shadow-card` / `shadow-pop` | blue-tinted Tailwind greys, `rounded` / `rounded-lg`, Tailwind shadows |

When you redesign a screen, keep the vocabulary its source uses. **New** designs should use ink/fog/crimson.
That set is where the code has been heading (my inference from git history, not a written rule). Note that
the **fog scale runs the opposite way to Tailwind**: a higher number is *lighter*.

### Palette

| Role | Token / class | Value |
|---|---|---|
| Page background | `bg-ink-0` · `bg-netflix-black` · `body` | `#000000` |
| Surface (cards, panels, episode rows, toasts) | `bg-ink-50` · `bg-netflix-dark` | `#0a0a0a` |
| Raised surface (user menu, player bar, empty states) | `bg-ink-100` | `#141414` (also `theme-color`) |
| Control (inputs, chips, icon buttons) | `bg-ink-200` · `bg-netflix-gray` | `#1c1c1c` |
| Control hover / cover placeholder | `bg-ink-300` | `#262626` |
| Scrollbar thumb | `--color-ink-400` (CSS only) | `#2e2e2e` |
| Popover menu (ActionMenu, subtitle select) | `bg-[#2a2a2a]` | `#2a2a2a` |
| Other ad-hoc greys in legacy code | `bg-[#1a1a1a]` (37×), `bg-[#0f0f0f]` (Select), `bg-[#1e1e1e]` (player menus), `bg-[#242424]` | — |
| Text | `text-white` | `#ffffff` |
| Secondary text | `text-fog-600` · legacy `text-gray-400` | `#a3a3a3` · `#99a1af` |
| Muted text | `text-fog-500` · legacy `text-gray-500` / `text-netflix-light-gray` | `#737373` · `#6a7282` |
| Strong secondary (menu items) | `text-fog-700` · legacy `text-gray-300` | `#d4d4d4` · `#d1d5dc` |
| Accent (primary button, progress, live) | `bg-crimson-500` · `bg-netflix-red` | `#e50a1e` |
| Accent hover | `hover:bg-crimson-600` · `hover:bg-netflix-red-hover` (detail pages use `hover:bg-red-700`) | `#c80918` |
| Accent soft (error box, icon chip) | `bg-netflix-red/20` + `text-netflix-red` | 20% crimson |
| Off-brand red still in code | `#e50914` (Select focus, spinners, FolderCard hover) | `#e50914` |
| Border / hairline | `border-white/5` (bars) · `ring-white/10` (popovers) · `border-netflix-gray/50` (settings) · `border-gray-700/800` (legacy) | — |
| Focus | global `:focus-visible` outline 2px white, offset 2px; inputs use `focus:ring-netflix-red` | — |
| Success | `text-green-400` / `bg-green-500/20`; completed badge `bg-green-500` | `#05df72` / `#00c950` |
| Warning | `text-amber-400` / `bg-amber-600/20`; offline dot `bg-yellow-500` | `#ffb900` |
| Danger | errors reuse crimson; destructive menu items `text-red-400 hover:bg-red-500/10` | `#ff6467` |
| Info | `text-blue-400` (toast icon) | `#51a2ff` |
| Rating | `text-yellow-500` star · `bg-yellow-500/90 text-black` chip | `#f0b100` |
| Type badges | Movie `bg-blue-500/90`, Series `bg-purple-500/90` | `#2b7fff`, `#ad46ff` |
| Favourite | `bg-pink-500` / `text-pink-500` | `#f6339a` |
| Live TV card tints | `bg-[#12234d]` `[#3d141a]` `[#2c1c08]` `[#083023]` `[#112933]` `[#1f1540]` `[#33152a]` `[#1a1a1a]` | hashed per channel |
| Text selection | `::selection` crimson background, white text | — |

Translucent black is used heavily: `bg-black/50`, `/60` (hover overlays), `/70` (navbar scrolled is `/72`),
`/75` (login card), plus `bg-white/10` → `hover:bg-white/20` for secondary buttons on imagery.

## Typography

- **Family**: Inter from Google Fonts, fallback `system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif`.
  Weights 300–800 are loaded. Classes use 400/500/600/700/800 (no `font-light`). `font-black` in channel
  wordmarks falls back to 800. Root: `line-height: 1.5`, `font-weight: 400`, antialiased,
  `font-synthesis: none`. Use `tabular-nums` for times and durations.
- **Scale** (Tailwind 4 sizes with their default line-heights):

| Use | Class | Size / line-height | Weight |
|---|---|---|---|
| Live TV hero title | `text-[2rem] sm:text-[2.8rem] md:text-5xl lg:text-6xl leading-[0.95] tracking-[-0.035em]` | 32→60px | `font-extrabold` |
| Detail title | `text-3xl lg:text-5xl` | 30/36 → 48/48 | `font-bold` |
| Music detail title | `text-3xl sm:text-5xl` | 30 → 48 | `font-bold` |
| Home hero greeting | `text-2xl lg:text-4xl` | 24 → 36 | `font-bold` |
| Page title (Movies, Music…) / Login | `text-3xl` | 30/36 | `font-bold` |
| Settings section title | `text-2xl` | 24/32 | `font-bold` |
| Row / section title | `text-lg lg:text-xl` | 18/28 → 20/28 | `font-semibold` |
| Live TV section title | `text-lg sm:text-xl tracking-[-0.02em]` | 18 → 20 | `font-bold` |
| Logo wordmark "VELOX" | `text-[22px]` (`text-[28px]` lg) `uppercase tracking-[0.22em] text-crimson-500` | 22 / 28 | `font-extrabold` |
| Body / UI default | `text-sm` | 14/20 | 400–500 |
| Overview paragraph | `text-base leading-relaxed text-gray-300` | 16/26 | 400 |
| Settings nav item | `text-[13px]` | 13 | 400 / active 500 |
| Meta, captions | `text-xs` | 12/16 | 400–500 |
| Tab bar label, EPG time | `text-[11px]` | 11 | 500 |
| Eyebrow label | `text-[10px] font-bold uppercase tracking-[0.32em] text-fog-500` | 10 | 700 |
| Badge (LIVE / PLAYING) | `text-[9px] font-bold uppercase tracking-[0.24em]` | 9 | 700 |

- Letter-spacing: `tracking-[0.02em]` nav links, `tracking-[0.04em]` the WATCH CTA, `0.18–0.36em` uppercase
  labels, `tracking-wider` settings group labels, `-0.01…-0.035em` on bold display type.

## Spacing, radii, shadows, borders

- **Spacing**: Tailwind 4 uses a 4px unit (`--spacing: .25rem`). Common values:
  - gaps: `gap-1` 4, `gap-2` 8, `gap-3` 12 (card rows), `gap-4` 16 (grids), `gap-7` 28 (nav links), `gap-8` 32.
  - vertical rhythm: `space-y-3` (title → row), `space-y-6` (page sections), `space-y-8` (home rows), `gap-8 sm:gap-10` (Live TV).
  - padding: buttons `px-5/6 py-2.5`; cards `p-3`/`p-4`/`p-6`; login card `p-8 md:p-12`.
- **Radii**: `rounded-sm` and `rounded` are **both 4px** in Tailwind 4. New chrome uses `rounded-sm`, legacy uses
  `rounded`. `rounded-md` 6px (album covers, selects, track rows). `rounded-lg` 8px (media cards, panels,
  toasts, season tabs). `rounded-xl` 12px (modals, login card, home empty state). `rounded-full` for round
  icon buttons, pills, Music tabs/search, and play buttons. Live TV channel/EPG cards are almost square
  (`rounded-sm` or none).
- **Shadows**:
  - `shadow-card` = `0 10px 30px -12px rgb(0 0 0/.9)`: resting cards, navbar, icon buttons.
  - `shadow-pop` = `0 24px 60px -18px rgb(0 0 0/.95)` + 1px `rgb(255 255 255/.04)` ring: hover lift, menus, active channel.
  - Legacy code uses `shadow-lg`, `shadow-xl` (toasts, menus) and `shadow-2xl` (posters, modals).
- **Borders**: few, and mostly hairlines. `border-t border-white/5` (tab bar, player bar), `border-r border-netflix-gray/50`
  (settings sidebar), `ring-1 ring-white/10` (popovers), `ring-2 ring-crimson-500` (active channel),
  `border-2 border-netflix-red` (selected option card).
- **Motion**: `transition-colors` (150ms default). Cards use `duration-300 group-hover:scale-105`. Channel card
  lift: `hover:-translate-y-0.5` over 260ms `cubic-bezier(.2,.7,.2,1)`. `live-dot` pulses every 1.6s.
  `animate-pulse` skeletons, `animate-spin` spinners.

## Core components (recipes)

| Component | Markup pattern |
|---|---|
| Primary button | `rounded bg-netflix-red px-6 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-netflix-red-hover` (+ `flex items-center gap-2` + play icon) · music: `rounded-full bg-crimson-500 … hover:bg-crimson-600` |
| Secondary button (on imagery) | `rounded bg-white/10 px-5 py-2.5 text-sm font-semibold text-white backdrop-blur-sm hover:bg-white/20` |
| White CTA (Live TV) | `flex h-11 items-center gap-2 rounded-sm bg-white px-6 text-sm font-bold tracking-[0.04em] text-black hover:bg-fog-800` |
| Neutral small button | `rounded bg-netflix-gray px-3 py-1.5 text-sm text-white hover:bg-netflix-red` |
| Icon button (chrome) | `flex h-11 w-11 items-center justify-center rounded-sm bg-ink-200/80 text-fog-700 shadow-card hover:bg-ink-300 hover:text-white` |
| Icon button (plain) | `p-2 text-gray-400 transition-colors hover:text-white` · kebab `rounded-full p-1.5 text-gray-400 hover:bg-white/10 hover:text-white` |
| Text input | `w-full rounded bg-netflix-gray px-4 py-3 text-white placeholder-gray-400 outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red` (settings: `py-2.5 text-sm placeholder:text-gray-500`) |
| Search pill (Music) | `w-full rounded-full bg-ink-200 py-2 pl-9 pr-9 text-sm text-white ring-1 ring-white/10 placeholder:text-fog-500 focus:ring-white/30` |
| Select (`ui/Select.tsx`) | `appearance-none rounded-md bg-[#0f0f0f] border border-gray-700 text-white focus:border-[#e50914] text-sm pl-3 pr-8 py-2` + inline chevron `background-image` (stroke `#9ca3af`) |
| Toggle (`ui/Toggle.tsx`) | track `relative inline-flex h-6 w-11 rounded-full bg-netflix-red` (off `bg-gray-600`), knob `h-4 w-4 rounded-full bg-white shadow translate-x-6` (off `translate-x-1`) |
| Chip / pill filter | selected `rounded-sm bg-white px-4 py-2 text-sm font-medium text-black`; idle `bg-ink-200 text-fog-600 hover:bg-ink-300 hover:text-white` (Music tabs: `rounded-full px-4 py-1.5`) |
| Badge | type `rounded px-1.5 py-0.5 text-xs font-medium bg-blue-500/90 text-white`; rating `bg-yellow-500/20 text-yellow-400`; LIVE `bg-black/70 px-1.5 py-0.5 text-[9px] font-bold uppercase tracking-[0.24em]` + `live-dot` |
| Progress bar | track `h-1 rounded-full bg-gray-700`, fill `h-1 rounded-full bg-netflix-red` (detail page uses `bg-green-500`) |
| Card / panel | `rounded-lg bg-netflix-dark p-6` (settings), `rounded-lg bg-netflix-dark p-4` (list row), new: `bg-ink-50 p-4 shadow-card` |
| Menu / popover | `rounded-lg bg-[#2a2a2a] py-1 shadow-xl ring-1 ring-white/10`; item `flex w-full items-center gap-3 px-4 py-2 text-sm text-gray-200 hover:bg-white/10` |
| Modal | overlay `fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-4`; box `w-full max-w-lg rounded-xl bg-netflix-dark p-6 shadow-2xl` |
| Toast | `flex items-start gap-3 rounded-lg bg-netflix-dark border border-netflix-gray px-4 py-3 shadow-xl min-w-[280px] max-w-sm`, at `fixed bottom-6 right-6` |
| Alert | error `rounded bg-netflix-red/20 p-3 text-sm text-netflix-red`; success `rounded-lg bg-green-500/20 p-3 text-sm text-green-400` |
| Spinner | `h-8 w-8 animate-spin rounded-full border-2 border-netflix-red border-t-transparent` (music: `loader-circle` icon `animate-spin text-fog-500`) |
| Skeleton | `animate-pulse rounded bg-netflix-gray` |
| Eyebrow + title | `text-[10px] font-bold uppercase tracking-[0.32em] text-fog-500` over `text-lg font-bold tracking-[-0.02em] text-white` |

## Layout

- App shell: fixed **Navbar** (72px, transparent gradient that turns `topbar bg-black/72 shadow-card` once
  scrolled), and on `<lg` a fixed **MobileTabBar** at the bottom. The content wrapper is
  `mx-auto max-w-[1600px] px-4 sm:px-6 lg:px-10`, with `pt-[72px]` and bottom room `pb-28 lg:pb-10`
  (`pb-44 lg:pb-28` while music plays).
- Breakpoints are Tailwind defaults: `sm` 640, `md` 768, `lg` 1024 (desktop nav appears, tab bar hides), `xl` 1280.
- Poster grid: `grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6`
  (music: `gap-x-4 gap-y-6`). Horizontal rows: `hide-scrollbar flex gap-3 overflow-x-auto pb-2`, with item
  widths `w-36 lg:w-40` (posters), `w-48 lg:w-56` (16:9 cards) and `w-44 lg:w-48` (channels).
- Heroes break out of the gutter with negative margins (`-mx-4 sm:-mx-6 lg:-mx-10`). Detail pages use a fixed
  full-bleed backdrop with `from-netflix-black` gradients from the bottom and the left.
- Aspect ratios: poster `aspect-[2/3]`, thumbnail `aspect-video`, channel `aspect-[4/3]`, album `aspect-square`,
  Live TV hero `aspect-video lg:aspect-[21/9]`.

## Do / Don't

- **Do** keep chrome black and grey and let artwork carry colour. Use crimson for one primary action
  per view, progress, the selected state and live signals.
- **Do** use white-on-black chips (`bg-white text-black`) for the selected filter, as Live TV and Music do.
- **Do** reveal secondary actions on hover over media (`opacity-0 group-hover:opacity-100`), with a dark
  overlay (`bg-black/60`).
- **Do** use small uppercase eyebrows with wide tracking above section titles in new editorial screens.
- **Don't** introduce new accent hues. Blue, purple, pink and yellow appear only as semantic badges
  (movie, series, favourite, rating).
- **Don't** add borders around cards. Separation comes from surface steps (`ink-0 → ink-50 → ink-200`) and shadows.
- **Don't** design a light theme or a white page.
- Known inconsistencies, so don't copy them into new work. These are from reading the code:
  - three reds: `#e50a1e` (token), `#e50914` (hard-coded) and Tailwind `red-700` (detail page hover).
  - ad-hoc greys: `#1a1a1a`, `#2a2a2a`, `#0f0f0f`.
  - `Sidebar.tsx` is not mounted anywhere.
  - `.poster-tint-*` is defined but not used by any component.
  - `index.html` links a `/logo.svg` that doesn't exist.

## Screens and components

Paths are relative to `webapp/src/`. The snippets are trimmed. Icons are `kit/icons/<name>.svg`, pasted inline.

### App shell — `components/Layout.tsx`, `components/Navbar.tsx`, `components/MobileTabBar.tsx`, `components/Logo.tsx`
```html
<div class="min-h-screen bg-ink-0">
  <header class="fixed top-0 left-0 right-0 z-50 transition-all duration-300 topbar bg-black/72 shadow-card"><!-- top: bg-gradient-to-b from-black/70 to-transparent -->
    <div class="mx-auto max-w-[1600px] px-4 sm:px-6 lg:px-10"><div class="flex h-[72px] items-center justify-between gap-4">
      <div class="flex min-w-0 items-center gap-8">
        <a class="font-extrabold uppercase tracking-[0.22em] text-crimson-500 text-[22px] shrink-0">VELOX</a>
        <nav class="hidden items-center gap-7 lg:flex">
          <a class="relative inline-flex items-center gap-2 whitespace-nowrap pb-1 text-sm font-medium tracking-[0.02em] transition-colors tab-active text-white">Home</a>
          <a class="… text-fog-500 hover:text-white"><span class="live-dot h-1.5 w-1.5 rounded-full bg-crimson-500"></span>Live TV</a>
        </nav></div>
      <div class="flex shrink-0 items-center gap-2 sm:gap-3">
        <button class="flex h-11 w-11 items-center justify-center rounded-sm bg-ink-200/80 text-fog-700 shadow-card hover:bg-ink-300 hover:text-white"><!-- search.svg h-[18px] w-[18px] --></button>
        <div class="flex h-11 w-11 items-center justify-center rounded-sm bg-crimson-500 text-sm font-bold shadow-card">T</div>
      </div></div></div>
  </header>
  <main class="min-h-screen pt-[72px]"><div class="mx-auto max-w-[1600px] px-4 sm:px-6 lg:px-10 pb-28 lg:pb-10">…</div></main>
  <nav class="fixed inset-x-0 bottom-0 z-50 border-t border-white/5 bg-black/95 px-2 pb-[max(env(safe-area-inset-bottom),0.75rem)] pt-2 backdrop-blur-md lg:hidden">
    <div class="mx-auto grid max-w-md gap-1 md:max-w-3xl grid-cols-6">
      <a class="relative flex flex-col items-center gap-1 rounded-sm px-2 py-2 text-[11px] font-medium transition-colors text-white"><!-- house.svg 19 -->Home</a>
    </div></nav>
</div>
```
User menu popover: `absolute right-0 top-full mt-3 w-52 rounded-sm bg-ink-100 p-2 shadow-pop`. Items are
`flex items-center gap-2 rounded-sm px-3 py-2 text-sm text-fog-700 hover:bg-ink-200 hover:text-white`.
Notifications: `components/NotificationBell.tsx` (panel `rounded-lg bg-[#1a1a1a] shadow-2xl ring-1 ring-white/10 sm:w-[360px]`).

### Home — `pages/HomePage.tsx`, `components/ContinueWatchingCard.tsx`, `components/NextUpCard.tsx`, `components/ScrollRow.tsx`, `components/MediaRow.tsx`
```html
<div class="space-y-8">
  <section class="relative -mt-4 -mx-4 lg:-mx-8"><div class="relative bg-gradient-to-b from-netflix-dark to-netflix-black px-6 pb-8 pt-12 lg:px-16 lg:pb-12 lg:pt-20">
    <h1 class="mb-2 max-w-2xl text-2xl font-bold text-white lg:text-4xl">Welcome back, Thang</h1>
    <p class="mb-5 max-w-lg text-sm text-gray-400 lg:text-base">Your personal media server.</p>
    <div class="flex gap-3"><a class="flex items-center gap-2 rounded bg-netflix-red px-5 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-netflix-red-hover"><!-- play 16 -->Movies</a></div>
  </div></section>
  <section class="space-y-3">
    <div class="flex items-center justify-between"><h2 class="text-lg font-semibold text-white lg:text-xl">Continue Watching</h2><a class="text-sm text-gray-400 hover:text-white transition-colors">See all →</a></div>
    <div class="hide-scrollbar flex gap-3 overflow-x-auto pb-2"><div class="w-48 shrink-0 lg:w-56">
      <a class="group relative block w-full shrink-0 overflow-hidden rounded-lg bg-netflix-dark transition-transform hover:scale-105">
        <div class="aspect-video w-full overflow-hidden">…</div>
        <div class="absolute bottom-0 left-0 right-0 h-1 bg-gray-700"><div class="h-full bg-netflix-red" style="width:40%"></div></div>
        <div class="absolute bottom-1 left-0 right-0 bg-gradient-to-t from-black/80 to-transparent p-3 pt-6"><p class="truncate text-sm font-medium text-white">S04E23 · Friends</p><p class="text-xs text-gray-400">18m remaining</p></div>
      </a></div></div>
  </section>
</div>
```

### Movies / Series catalog — `pages/MoviesPage.tsx`, `pages/SeriesPage.tsx`, `components/MediaCard.tsx`, `components/FilterBar.tsx`, `components/AlphaIndex.tsx`, `components/Skeleton.tsx`
```html
<div><h1 class="text-3xl font-bold text-white">Movies</h1><p class="text-gray-400">128 movies</p></div>
<div class="flex flex-wrap items-center justify-end gap-3"><div class="flex items-center gap-2"><!-- sliders-horizontal w-4 h-4 text-gray-400 --><select class="appearance-none rounded-md bg-[#0f0f0f] border border-gray-700 text-white …">…</select></div></div>
<div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
  <div class="group relative cursor-pointer"><a class="block">
    <div class="aspect-[2/3] relative overflow-hidden rounded-lg bg-netflix-dark transition-transform duration-300 group-hover:scale-105 text-sm">
      <!-- poster img -->
      <div class="absolute inset-0 flex flex-col items-center justify-center bg-black/60 transition-opacity duration-200 opacity-0"><div class="mb-4 rounded-full bg-netflix-red p-3 shadow-lg"><!-- play 32 text-white fill-white --></div></div>
      <div class="absolute left-2 top-2"><span class="rounded px-1.5 py-0.5 text-xs font-medium bg-blue-500/90 text-white">Movie</span></div>
    </div></a>
    <div class="mt-2"><h3 class="truncate font-medium text-white group-hover:text-netflix-red transition-colors">Dune: Part Two</h3><p class="text-xs text-gray-500">2024</p></div>
  </div>
</div>
```

### Movie detail — `pages/MediaDetailPage.tsx` (+ `components/ActionMenu.tsx`, `components/ui/Select.tsx`, `components/YouTubeBackground.tsx`)
Full-bleed backdrop (`fixed inset-0 h-screen`) with `bg-gradient-to-t from-netflix-black via-netflix-black/80 to-netflix-black/30`
and `bg-gradient-to-r from-netflix-black via-netflix-black/50 to-transparent`. On top sits
`container mx-auto px-4 py-24 lg:px-8` › `flex flex-col gap-8 lg:flex-row`, holding a poster
`w-64 lg:w-80 rounded-lg shadow-2xl` and the info block:
```html
<h1 class="mb-2 text-3xl font-bold text-white lg:text-5xl">Title</h1>
<div class="mb-4 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-400"><span>2024</span><span>2h 46m</span><span class="rounded bg-yellow-500/20 px-1.5 py-0.5 text-xs font-medium text-yellow-400">IMDb 8.6</span></div>
<p class="mb-6 max-w-2xl text-base leading-relaxed text-gray-300">Overview…</p>
<div class="mb-6 flex flex-wrap items-center gap-3">
  <a class="flex items-center gap-2 rounded bg-netflix-red px-6 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-red-700"><!-- play 18 fill-current -->Play</a>
  <button class="p-2 transition-colors text-gray-400 hover:text-white"><!-- check 22 --></button>
  <button class="rounded-full p-1.5 text-gray-400 transition-colors hover:bg-white/10 hover:text-white"><!-- ellipsis-vertical 20 --></button>
</div>
```
Back button: `fixed left-4 top-20 z-20 flex items-center gap-2 rounded-full bg-black/50 p-3 text-white backdrop-blur-sm hover:bg-black/70`.

### Series detail — `pages/SeriesDetailPage.tsx`, `components/EpisodeCard.tsx`
Same hero as the movie page. Season tabs are `rounded-lg px-4 py-2 text-sm font-medium` (active `bg-netflix-red text-white`,
idle `bg-netflix-dark text-gray-300 hover:bg-netflix-gray`). Episode row:
`group flex items-start gap-3 rounded-lg bg-netflix-dark/80 p-3 backdrop-blur-sm hover:bg-netflix-gray sm:items-center sm:gap-4 sm:p-4`,
with a thumbnail `h-16 w-24 rounded bg-netflix-black sm:h-20 sm:w-32`, a number `text-base font-bold text-gray-500 sm:text-lg` and a title `truncate font-semibold text-white`.

### Watch (video player) — `pages/WatchPage.tsx`, `components/watch/*`, `components/QualityPicker.tsx`, `components/SubtitlePicker.tsx`, `components/AudioPicker.tsx`, `components/TrickplayPreview.tsx`
Full-screen and without Layout. The top bar is `components/watch/WatchTopBar.tsx` (`flex items-center justify-between px-5 py-4`,
back link `text-white/80 hover:text-white`). Popover menus are `rounded-xl bg-[#1e1e1e] py-2 shadow-2xl ring-1 ring-white/10 sm:w-44`.
The scrubber is a `rounded-full bg-white/20` track with a `rounded-full bg-white` fill.

### Live TV — `pages/LiveTvPage.tsx`, `components/livetv/LiveTVPlayer.tsx`, `EpgTimeline.tsx`, `CategoryPills.tsx`, `ChannelCard.tsx`; player page `pages/WatchLivePage.tsx`
```html
<div class="flex flex-col gap-8 pb-8 sm:gap-10">
  <section class="-mx-4 sm:-mx-6 lg:-mx-10"><!-- hero: group relative overflow-hidden bg-black aspect-video lg:aspect-[21/9] -->
    <span class="inline-flex items-center gap-2 bg-crimson-500 px-2.5 py-1 text-[10px] font-bold tracking-[0.28em] text-white shadow-card"><span class="live-dot h-1.5 w-1.5 rounded-full bg-white"></span>LIVE</span>
    <p class="mb-2 text-[10px] font-bold uppercase tracking-[0.36em] text-crimson-500 sm:text-[11px]">Now Watching</p>
    <h1 class="text-[2rem] font-extrabold leading-[0.95] tracking-[-0.035em] text-white drop-shadow-xl sm:text-[2.8rem] md:text-5xl lg:text-6xl">VTV1 HD</h1>
    <button class="flex h-11 items-center gap-2 rounded-sm bg-white px-6 text-sm font-bold tracking-[0.04em] text-black transition-colors hover:bg-fog-800 sm:h-12 sm:px-7"><!-- play 16 fill=currentColor -->WATCH</button>
  </section>
  <article class="relative flex min-w-[260px] flex-1 flex-col justify-between overflow-hidden bg-ink-50 p-4 shadow-card ring-1 ring-crimson-500">…EPG…</article>
  <button class="flex-none whitespace-nowrap rounded-sm px-4 py-2 text-sm font-medium transition-colors bg-white text-black">All</button>
  <div class="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
    <div class="group relative flex w-full flex-col overflow-hidden rounded-sm text-left transition-all duration-[260ms] shadow-card hover:z-10 hover:-translate-y-0.5 hover:shadow-pop">
      <div class="relative flex aspect-[4/3] w-full items-center justify-center p-4 bg-[#12234d]">…</div>
      <div class="flex flex-col justify-center bg-ink-50 px-3 py-2.5"><p class="line-clamp-1 text-sm font-bold leading-tight tracking-[-0.01em] text-white">VTV1 HD</p><p class="mt-0.5 line-clamp-1 text-[11px] font-medium text-fog-500 sm:text-xs">News</p></div>
    </div>
  </div>
</div>
```

### Music — `pages/music/index.tsx`, `pages/music/{AlbumPage,ArtistPage,PlaylistPage}.tsx`, `pages/music/components/*`, `components/music/*`
```html
<div class="space-y-6">
  <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"><h1 class="text-3xl font-bold text-white">Music</h1>
    <div class="relative w-full sm:w-72"><!-- search 16 absolute left-3 text-fog-500 --><input class="w-full rounded-full bg-ink-200 py-2 pl-9 pr-9 text-sm text-white outline-none ring-1 ring-white/10 …"></div></div>
  <div class="flex gap-2 overflow-x-auto"><button class="shrink-0 rounded-full px-4 py-1.5 text-sm font-medium transition-colors bg-white text-black">Albums</button><button class="… bg-ink-200 text-fog-700 hover:bg-ink-300">Artists</button></div>
  <div class="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
    <a class="group block min-w-0"><div class="relative"><div class="flex aspect-square items-center justify-center bg-ink-300 text-fog-500 rounded-md"><!-- disc-3 h-1/3 w-1/3 --></div>
      <button class="absolute bottom-2 right-2 flex h-11 w-11 translate-y-1 items-center justify-center rounded-full bg-crimson-500 text-white opacity-0 shadow-lg transition-all group-hover:translate-y-0 group-hover:opacity-100"><!-- play 20 --></button></div>
      <p class="mt-2 truncate text-sm font-medium text-white">Album</p><p class="truncate text-xs text-fog-500">Artist · 2023</p></a>
  </div>
</div>
```
- Track row (`TrackList.tsx`): `group grid cursor-pointer items-center gap-3 rounded-md px-3 py-2 hover:bg-white/5 grid-cols-[2rem_minmax(0,1fr)_auto_auto]`.
  The current track is `text-crimson-500`.
- Detail header (`pages/music/components/shared.tsx`): eyebrow `text-xs font-semibold uppercase tracking-widest text-fog-500`,
  title `text-3xl font-bold text-white sm:text-5xl`.
- Player bar (`MusicPlayer.tsx`):
  - `fixed inset-x-0 bottom-0 z-40 hidden h-20 grid-cols-[minmax(0,1fr)_minmax(0,2fr)_minmax(0,1fr)] items-center gap-4 border-t border-white/5 bg-ink-100/95 px-4 backdrop-blur-md lg:grid`.
  - play button `flex items-center justify-center rounded-full bg-white text-black h-9 w-9`.
  - range inputs use `accent-crimson-500`.
- Full screen: `components/music/NowPlaying.tsx`, `LyricsView.tsx`, `QueueView.tsx`.

### Browse (folders) — `pages/BrowsePage.tsx`, `components/FolderCard.tsx`, `components/Breadcrumb.tsx`, `components/library/LibraryContent.tsx`
Folder card: `aspect-[2/3] overflow-hidden rounded-lg bg-[#1a1a1a] border border-gray-800 group-hover:border-[#e50914]`
with `folder` icon `h-16 w-16 text-gray-600`. Breadcrumb: `flex items-center gap-1 text-sm text-gray-400`, with `chevron-right w-4 h-4 mx-1 text-gray-600` between items.

### Search, Favorites, Recently watched — `pages/SearchPage.tsx`, `pages/FavoritesPage.tsx`, `pages/RecentlyWatchedPage.tsx`
These follow the catalog pattern: `text-3xl font-bold` title + `text-gray-400` count + poster grid. Empty state is
`flex h-64 flex-col items-center justify-center rounded-lg bg-[#1a1a1a]` (or `bg-netflix-dark`) with a 48px `text-gray-600` icon.

### Settings — `pages/settings/index.tsx`, `pages/settings/components/shared.tsx`, `pages/settings/components/*Section.tsx`
```html
<div class="flex min-h-[calc(100vh-4rem)] flex-col md:flex-row">
  <aside class="hidden w-56 shrink-0 border-r border-netflix-gray/50 bg-netflix-black/50 md:block"><div class="sticky top-16 overflow-y-auto py-4">
    <p class="px-4 py-1.5 text-[10px] font-semibold uppercase tracking-wider text-gray-500">Web Settings</p>
    <button class="flex w-full items-center gap-2.5 px-4 py-2 text-[13px] transition-colors bg-netflix-red/90 text-white font-medium"><!-- user 18 --><span class="flex-1 text-left">Profile</span></button>
    <button class="… text-gray-400 hover:bg-netflix-gray/40 hover:text-white">…</button>
  </div></aside>
  <main class="flex-1 overflow-y-auto p-4 md:p-6 lg:p-8"><div class="max-w-2xl space-y-6">
    <div><h2 class="text-2xl font-bold text-white">Playback</h2><p class="text-sm text-gray-400">Description</p></div>
    <div class="rounded-lg bg-netflix-dark p-6">
      <button class="flex w-full items-start gap-3 rounded-lg border-2 p-4 text-left transition-colors border-netflix-red bg-netflix-red/10">…radio…</button>
    </div>
  </div></main>
</div>
```
Shared helpers in `shared.tsx`:
- `inputClass`: `w-full rounded bg-netflix-gray px-4 py-2.5 text-sm text-white … focus:ring-netflix-red`.
- `Field` label: `mb-1.5 block text-sm font-medium text-gray-400`.
- `SaveButton`: `rounded bg-netflix-red px-6 py-2 text-sm font-semibold`.
- also `Modal`, `ErrorMsg`, `SuccessMsg` and `Spinner`.

On mobile, the sidebar becomes a `Select` dropdown.

### Login, Setup, Onboarding — `pages/LoginPage.tsx`, `pages/SetupPage.tsx`, `pages/OnboardingPage.tsx`; wizard `pages/SetupWizardPage.tsx`
```html
<div class="flex min-h-screen flex-col bg-netflix-black">
  <div class="absolute inset-0 bg-gradient-to-b from-netflix-black/50 via-netflix-black/80 to-netflix-black"></div>
  <header class="relative z-10 p-6"><a class="font-extrabold uppercase tracking-[0.22em] text-crimson-500 text-[28px]">VELOX</a></header>
  <main class="relative z-10 flex flex-1 items-center justify-center px-4"><div class="w-full max-w-md rounded-xl bg-black/75 p-8 backdrop-blur-sm md:p-12">
    <h1 class="mb-8 text-3xl font-bold text-white">Sign In</h1>
    <form class="space-y-4"><input class="w-full rounded bg-netflix-gray px-4 py-3 text-white placeholder-gray-400 outline-none ring-1 ring-transparent transition-all focus:ring-netflix-red">
      <button class="w-full rounded bg-netflix-red py-3 font-semibold text-white transition-colors hover:bg-netflix-red-hover">Sign In</button></form>
  </div></main>
</div>
```

### Shared components
| Component | Source |
|---|---|
| Toast / `useToast` | `components/Toast.tsx` (icons `circle-check` text-green-400, `circle-x` text-netflix-red, `info` text-blue-400) |
| ActionMenu (kebab) | `components/ActionMenu.tsx` |
| Select, Toggle | `components/ui/Select.tsx`, `components/ui/Toggle.tsx` |
| Skeletons | `components/Skeleton.tsx` |
| Modal, Field, SaveButton, alerts | `pages/settings/components/shared.tsx` |
| Library modal | `components/library/CreateLibraryModal.tsx` |
| Language switcher | `components/LanguageSwitcher.tsx` |
| Subtitle modals | `components/Subtitle{Search,Upload,Manager}Modal.tsx`, `SubtitleTranslate.tsx` |
| Metadata editor | `components/metadata/*` |
| Error boundary / 404 / page loader | `components/ErrorBoundary.tsx`, `providers/Router.tsx` |
