use libmpv2::events::{Event, PropertyData};
use libmpv2::Mpv;
use parking_lot::Mutex;
use serde::Serialize;
use std::sync::Arc;
use std::time::Duration;
use tauri::{AppHandle, Emitter};

pub struct Player {
    pub inner: Mpv,
    // Set while a DV file waits for copy-back decoding before its reshape
    // filter goes in (Linux, see set_dv_reshape).
    dv_reshape_pending: bool,
    // Where a Velox HLS session load goes once it plays (see load).
    start_seek: Option<f64>,
    // Set from such a load until that seek lands: mpv reports stray times meanwhile.
    hide_time_pos: bool,
}

// tonemapx asserts on input pixfmt yuv420p10 for the DV reshape path.
// VideoToolbox-copy (and VAAPI-copy) hands us p010le (NV12-style 10-bit), so
// prepend a swscale conversion before tonemapx; the trailing format=yuv420p
// caps the output at 8-bit SDR for the OpenGL renderer.
const DV_RESHAPE_VF: &str = "lavfi=[setparams=color_primaries=bt2020:color_trc=smpte2084:colorspace=bt2020nc,format=yuv420p10,tonemapx=tonemap=bt2390:desat=0:peak=100:t=bt709:m=bt709:p=bt709,format=yuv420p]";

impl Player {
    pub fn new() -> Result<Self, libmpv2::Error> {
        let mpv = Mpv::new()?;
        // mpv noisy diagnostics on stderr while we debug the embed pipeline.
        let _ = mpv.set_property("terminal", "yes");
        let _ = mpv.set_property("msg-level", "all=v");
        // Render-context embedding: surface is provided by host (NSOpenGLView on
        // macOS, GtkGLArea on Linux).
        #[cfg(not(target_os = "windows"))]
        mpv.set_property("vo", "libmpv")?;
        // Windows: mpv draws with its own D3D11 renderer into the window from
        // windows_embed.rs, which becomes its `wid` once the main window exists.
        #[cfg(target_os = "windows")]
        mpv.set_property("vo", "gpu-next")?;
        // -copy variant copies decoded frames back to CPU together with their
        // side data. HDR10/HLG mastering metadata travels in HEVC SEI, which
        // VideoToolbox preserves. DV P5 (IPT-PQ-C2) RPU side data also rides
        // here intact because libmpv links jellyfin-ffmpeg with `tonemapx`,
        // which consumes AV_FRAME_DATA_DOVI_METADATA and reshapes IPT→BT.709
        // on CPU. The reshape is wired below in run_event_loop, gated by the
        // observed `video-params/colormatrix` value.
        #[cfg(target_os = "macos")]
        mpv.set_property("hwdec", "videotoolbox-copy")?;
        // Linux and Windows: let mpv pick whatever the GPU offers (NVDEC, VAAPI,
        // D3D11VA, ...) and fall back to software decoding when nothing works
        // with the renderer.
        #[cfg(not(target_os = "macos"))]
        mpv.set_property("hwdec", "auto-safe")?;
        mpv.set_property("target-colorspace-hint", "yes")?;
        mpv.set_property("tone-mapping", "bt.2390")?;
        mpv.set_property("keep-open", "yes")?;
        // Velox HLS WaitForSegment may take 90-180s on cold transcode start.
        mpv.set_property("network-timeout", 300i64)?;
        mpv.set_property("cache", "yes")?;
        mpv.set_property("demuxer-max-bytes", 200_000_000i64)?;
        // Fshare CDN (and similar anti-leech CDNs) block default libmpv UA.
        mpv.set_property(
            "user-agent",
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
        )?;
        // Velox renders subtitles via DualSubtitleOverlay (React) so mpv's own
        // text render is hidden by default. Set per-load via player_sub_visible.
        let _ = mpv.set_property("sub-visibility", "yes");
        Ok(Self {
            inner: mpv,
            dv_reshape_pending: false,
            start_seek: None,
            hide_time_pos: false,
        })
    }

    /// `hls_session`: a Velox HLS session, which the server may start mid-movie.
    pub fn load(
        &mut self,
        path: &str,
        start_time: Option<f64>,
        hls_session: bool,
    ) -> Result<(), libmpv2::Error> {
        let mut opts = Vec::new();
        self.start_seek = None;
        self.hide_time_pos = false;
        if let Some(t) = start_time {
            if hls_session {
                // In a session that starts mid-movie, this libmpv takes `start` on to the next
                // keyframe, seconds late. An exact seek once it plays is precise.
                self.start_seek = Some(t);
                self.hide_time_pos = true;
            } else {
                opts.push(format!("start={}", t));
            }
        }
        if hls_session {
            // The session's segments carry the movie's timestamps: keep them, so seeks and
            // time-pos are times in the movie (mpv counts from the session's first frame
            // otherwise). The playlist is still growing, which makes it a live one, and those
            // are read from near their end unless told otherwise.
            opts.push("rebase-start-time=no".to_string());
            opts.push("demuxer-lavf-o=live_start_index=0".to_string());
            // Read ahead about as far as hls.js and ExoPlayer do. The server pauses its encoder
            // once it is far enough ahead of the requests; mpv would ask for every segment as
            // soon as it is listed, so the encoder would run to the end of the movie, and a
            // finished session restarts and deletes its segments on the next request.
            opts.push("cache-secs=60".to_string());
        }
        if opts.is_empty() {
            self.inner.command("loadfile", &[path])
        } else {
            // libmpv loadfile syntax: loadfile <url> [<flags>] [<options>]
            // options is a comma-separated key=value string.
            self.inner
                .command("loadfile", &[path, "replace", "0", &opts.join(",")])
        }
    }

    pub fn pause(&mut self) -> Result<(), libmpv2::Error> {
        self.inner.set_property("pause", true)
    }

    pub fn resume(&mut self) -> Result<(), libmpv2::Error> {
        self.inner.set_property("pause", false)
    }

    pub fn stop(&mut self) -> Result<(), libmpv2::Error> {
        self.inner.command("stop", &[])
    }

    pub fn seek(&mut self, seconds: f64) -> Result<(), libmpv2::Error> {
        // The user's seek replaces the one a load is waiting to make.
        self.start_seek = None;
        self.inner
            .command("seek", &[&seconds.to_string(), "absolute"])
    }

    pub fn set_volume(&mut self, v: f64) -> Result<(), libmpv2::Error> {
        // mpv volume is 0..100; IPlayer uses 0..1.
        let pct = (v * 100.0).clamp(0.0, 100.0);
        self.inner.set_property("volume", pct)
    }

    pub fn set_muted(&mut self, m: bool) -> Result<(), libmpv2::Error> {
        self.inner.set_property("mute", m)
    }

    pub fn set_rate(&mut self, r: f64) -> Result<(), libmpv2::Error> {
        self.inner.set_property("speed", r)
    }

    pub fn sub_add(&mut self, url: &str, lang: &str, label: &str) -> Result<(), libmpv2::Error> {
        // sub-add <url> [<flags> [<title> [<lang>]]]
        // flags=select makes it the active subtitle.
        self.inner.command("sub-add", &[url, "select", label, lang])
    }

    pub fn sub_remove(&mut self) -> Result<(), libmpv2::Error> {
        // sub-remove without ID removes the currently selected subtitle track.
        self.inner.command("sub-remove", &[])
    }

    pub fn set_sub_delay(&mut self, ms: f64) -> Result<(), libmpv2::Error> {
        self.inner.set_property("sub-delay", ms / 1000.0)
    }

    pub fn set_sub_visible(&mut self, visible: bool) -> Result<(), libmpv2::Error> {
        self.inner
            .set_property("sub-visibility", if visible { "yes" } else { "no" })
    }

    /// Switch audio track by language. Walks the `track-list` and finds the
    /// audio track whose `lang` (or `title`) matches; activates by setting `aid`.
    /// Of the tracks in that language, the one titled `name` wins.
    pub fn set_audio_track_by_lang(
        &mut self,
        lang: &str,
        name: Option<&str>,
    ) -> Result<(), libmpv2::Error> {
        // Untitled tracks have an empty title, which an empty name would match.
        let name = name.filter(|n| !n.is_empty());
        let mut first = None;
        let count: i64 = self.inner.get_property("track-list/count").unwrap_or(0);
        for i in 0..count {
            let track_type: String = self
                .inner
                .get_property(&format!("track-list/{}/type", i))
                .unwrap_or_default();
            if track_type != "audio" {
                continue;
            }
            let track_lang: String = self
                .inner
                .get_property(&format!("track-list/{}/lang", i))
                .unwrap_or_default();
            let track_title: String = self
                .inner
                .get_property(&format!("track-list/{}/title", i))
                .unwrap_or_default();
            let by_lang = track_lang.eq_ignore_ascii_case(lang)
                || (!track_title.is_empty() && track_title.eq_ignore_ascii_case(lang));
            let by_name = name.is_some_and(|n| track_title.eq_ignore_ascii_case(n));
            if !by_lang && !by_name {
                continue;
            }
            let id: i64 = self
                .inner
                .get_property(&format!("track-list/{}/id", i))
                .unwrap_or(-1);
            if id < 0 {
                continue;
            }
            if by_lang && by_name {
                return self.inner.set_property("aid", id);
            }
            first.get_or_insert(id);
        }
        match first {
            Some(id) => self.inner.set_property("aid", id),
            None => Ok(()),
        }
    }

    pub fn position(&self) -> Result<f64, libmpv2::Error> {
        self.inner.get_property("time-pos")
    }

    pub fn duration(&self) -> Result<f64, libmpv2::Error> {
        self.inner.get_property("duration")
    }

    pub fn paused(&self) -> Result<bool, libmpv2::Error> {
        self.inner.get_property("pause")
    }

    pub fn get_str(&self, key: &str) -> Result<String, libmpv2::Error> {
        self.inner.get_property(key)
    }

    // Windows hands mpv a window (`wid`) instead of a render context.
    #[cfg(not(target_os = "windows"))]
    pub fn raw_handle(&self) -> *mut libmpv2_sys::mpv_handle {
        self.inner.ctx.as_ptr()
    }

    /// Subscribe to property changes that the front-end cares about. Called
    /// once at startup; the event loop translates these into `player-event`.
    pub fn observe_properties(&mut self) -> Result<(), libmpv2::Error> {
        // Reply IDs (arbitrary, used to identify which property changed).
        const ID_TIME_POS: u64 = 1;
        const ID_PAUSE: u64 = 2;
        const ID_DURATION: u64 = 3;
        const ID_BUFFERING: u64 = 4;
        const ID_COLORMATRIX: u64 = 5;
        const ID_HWDEC_CURRENT: u64 = 6;
        self.inner
            .observe_property("time-pos", libmpv2::Format::Double, ID_TIME_POS)?;
        self.inner
            .observe_property("pause", libmpv2::Format::Flag, ID_PAUSE)?;
        self.inner
            .observe_property("duration", libmpv2::Format::Double, ID_DURATION)?;
        self.inner
            .observe_property("paused-for-cache", libmpv2::Format::Flag, ID_BUFFERING)?;
        // Used to gate the DV P5 reshape filter chain — see set_dv_reshape.
        self.inner.observe_property(
            "video-params/colormatrix",
            libmpv2::Format::String,
            ID_COLORMATRIX,
        )?;
        // Tells when a DV decoder switch has finished — see on_hwdec_current.
        self.inner
            .observe_property("hwdec-current", libmpv2::Format::String, ID_HWDEC_CURRENT)?;
        Ok(())
    }

    /// Toggle the libavfilter `tonemapx` IPT-PQ-C2 reshape chain on or off.
    ///
    /// macOS's libmpv embed surface is OpenGL 4.1 (no compute shaders), so
    /// libplacebo cannot run the DV reshape itself. Instead we route the
    /// frame through jellyfin-ffmpeg's CPU SIMD `tonemapx` filter, which
    /// reads `AV_FRAME_DATA_DOVI_METADATA` from each frame, reshapes
    /// IPT-PQ-C2 → BT.2020/PQ, then tonemaps to BT.709 SDR (matching the
    /// server-side fallback that used to handle DV P5 for this client).
    /// Toggle is observed in run_event_loop via `video-params/colormatrix`.
    pub fn set_dv_reshape(&mut self, enable: bool) -> Result<(), libmpv2::Error> {
        // `tonemapx` only exists in jellyfin-ffmpeg. The macOS build always links
        // it; on Linux only the libmpv from scripts/build-libmpv-linux.sh does. A
        // distro libmpv uses stock FFmpeg, so there is nothing to toggle there.
        // Windows' libmpv uses stock FFmpeg too, and its gpu-next renderer
        // reshapes DV on the GPU by itself.
        if cfg!(not(target_os = "macos"))
            && !self
                .get_str("ffmpeg-version")
                .is_ok_and(|v| v.contains("Jellyfin"))
        {
            return Ok(());
        }
        if !enable {
            self.dv_reshape_pending = false;
            // Back to zero-copy decoding; a no-op unless a DV file switched it.
            #[cfg(not(target_os = "macos"))]
            self.inner.set_property("hwdec", "auto-safe")?;
            return self.inner.set_property("vf", "");
        }
        // Linux decodes straight into GPU surfaces, which tonemapx can't read,
        // and mpv disables the filter for good on the first such frame. Switch
        // to copy-back decoding first; on_hwdec_current adds the filter once
        // the decoder has switched.
        #[cfg(not(target_os = "macos"))]
        if !decodes_to_ram(&self.get_str("hwdec-current").unwrap_or_default()) {
            self.dv_reshape_pending = true;
            return self.inner.set_property("hwdec", "auto-copy-safe");
        }
        self.inner.set_property("vf", DV_RESHAPE_VF)
    }

    /// Finishes a DV switch started by set_dv_reshape once `hwdec-current`
    /// shows that decoded frames land in RAM.
    pub fn on_hwdec_current(&mut self, current: &str) -> Result<(), libmpv2::Error> {
        if self.dv_reshape_pending && decodes_to_ram(current) {
            self.dv_reshape_pending = false;
            return self.inner.set_property("vf", DV_RESHAPE_VF);
        }
        Ok(())
    }
}

// "no" is software decoding; the "-copy" modes copy decoded frames back to RAM.
fn decodes_to_ram(hwdec_current: &str) -> bool {
    hwdec_current == "no" || hwdec_current.ends_with("-copy")
}

#[derive(Serialize, Clone)]
struct PlayerEvent {
    kind: &'static str,
    detail: Option<String>,
    f: Option<f64>,
    b: Option<bool>,
}

impl PlayerEvent {
    fn simple(kind: &'static str) -> Self {
        Self {
            kind,
            detail: None,
            f: None,
            b: None,
        }
    }
    fn float(kind: &'static str, v: f64) -> Self {
        Self {
            kind,
            detail: None,
            f: Some(v),
            b: None,
        }
    }
    fn flag(kind: &'static str, v: bool) -> Self {
        Self {
            kind,
            detail: None,
            f: None,
            b: Some(v),
        }
    }
}

pub fn run_event_loop(player: Arc<Mutex<Player>>, handle: AppHandle) {
    // Subscribe to property changes once.
    if let Err(e) = player.lock().observe_properties() {
        eprintln!("[velox-desktop] observe_properties failed: {e}");
    }

    loop {
        let (events, shutdown) = {
            let mut p = player.lock();
            let mut batch: Vec<PlayerEvent> = Vec::new();
            let mut shutdown = false;
            // Drain events without blocking too long; 0.1s wait is the upper bound.
            for _ in 0..20 {
                // colormatrix flips between yuv709/bt2020nc/dolbyvision as files
                // load. The Event borrows from p.inner, so we capture the new
                // value into a flag and defer set_dv_reshape until after the
                // match drops the borrow.
                let mut dv_reshape: Option<bool> = None;
                let mut hwdec_current: Option<String> = None;
                let mut drained = false;
                let payload = match p.inner.wait_event(0.0) {
                    Some(Ok(event)) => match event {
                        Event::PropertyChange {
                            name: "video-params/colormatrix",
                            change: PropertyData::Str(s),
                            ..
                        } => {
                            dv_reshape = Some(s == "dolbyvision");
                            None
                        }
                        Event::PropertyChange {
                            name: "hwdec-current",
                            change: PropertyData::Str(s),
                            ..
                        } => {
                            hwdec_current = Some(s.to_string());
                            None
                        }
                        other => translate_event(other),
                    },
                    Some(Err(_)) => None,
                    None => {
                        drained = true;
                        None
                    }
                };
                if drained {
                    break;
                }
                if let Some(enable) = dv_reshape {
                    if let Err(e) = p.set_dv_reshape(enable) {
                        eprintln!("[velox-desktop] set_dv_reshape failed: {e}");
                    }
                }
                if let Some(current) = hwdec_current {
                    if let Err(e) = p.on_hwdec_current(&current) {
                        eprintln!("[velox-desktop] on_hwdec_current failed: {e}");
                    }
                }
                if let Some(payload) = payload {
                    if payload.kind == "shutdown" {
                        shutdown = true;
                    }
                    if payload.kind == "playback-restart" {
                        match p.start_seek.take() {
                            Some(t) => {
                                if let Err(e) =
                                    p.inner.command("seek", &[&t.to_string(), "absolute+exact"])
                                {
                                    eprintln!("[velox-desktop] start seek failed: {e}");
                                    p.hide_time_pos = false;
                                }
                            }
                            None => p.hide_time_pos = false,
                        }
                    }
                    if payload.kind == "time-pos" && p.hide_time_pos {
                        continue;
                    }
                    let file_loaded = payload.kind == "file-loaded";
                    batch.push(payload);
                    // mpv reports `pause` once when it is observed, before the
                    // webview listens, and keeps it across loads. Re-send it per
                    // file so the front-end's play/pause state starts out right.
                    if file_loaded {
                        if let Ok(paused) = p.paused() {
                            batch.push(PlayerEvent::flag("pause", paused));
                        }
                    }
                }
            }
            (batch, shutdown)
        };

        for payload in events {
            let _ = handle.emit("player-event", payload);
        }

        if shutdown {
            return;
        }
        std::thread::sleep(Duration::from_millis(50));
    }
}

fn translate_event(event: Event) -> Option<PlayerEvent> {
    match event {
        Event::StartFile => Some(PlayerEvent::simple("start-file")),
        Event::FileLoaded => Some(PlayerEvent::simple("file-loaded")),
        Event::PlaybackRestart => Some(PlayerEvent::simple("playback-restart")),
        Event::EndFile(_) => Some(PlayerEvent::simple("end-file")),
        Event::Shutdown => Some(PlayerEvent::simple("shutdown")),
        Event::Seek => Some(PlayerEvent::simple("seek")),
        Event::PropertyChange { name, change, .. } => match (name, change) {
            ("time-pos", PropertyData::Double(v)) => Some(PlayerEvent::float("time-pos", v)),
            ("duration", PropertyData::Double(v)) => Some(PlayerEvent::float("duration", v)),
            ("pause", PropertyData::Flag(v)) => Some(PlayerEvent::flag("pause", v)),
            ("paused-for-cache", PropertyData::Flag(v)) => Some(PlayerEvent::flag("buffering", v)),
            _ => None,
        },
        _ => None,
    }
}
