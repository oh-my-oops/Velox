// Songs saved on this computer, to play without the server. The webview
// decides what to download and when (it holds the list of downloads and the
// sign-in); this only moves the files and serves them to its player.

use serde::Serialize;
use std::collections::BTreeMap;
use std::fs::{self, File};
use std::io::{BufWriter, Read, Seek, SeekFrom, Write};
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex, OnceLock};
use std::time::{Duration, Instant};
use tauri::ipc::Channel;
use tauri::{AppHandle, Manager};
use tiny_http::{Header, Request, Response, ResponseBox, Server, StatusCode};

const DIRECTORY: &str = "music";
const PROGRESS_EVERY: Duration = Duration::from_millis(500);

// Downloads running, by file name, with the flag that stops them.
static RUNNING: Mutex<BTreeMap<String, Arc<AtomicBool>>> = Mutex::new(BTreeMap::new());

#[derive(Clone, Serialize)]
pub struct Progress {
    bytes: u64,
    total: u64, // 0 when the server doesn't say
}

#[derive(Debug, Serialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Failure {
    Cancelled,
    Status { code: u16 },
    Failed { message: String },
}

impl Failure {
    fn failed(e: impl std::fmt::Display) -> Self {
        Failure::Failed {
            message: e.to_string(),
        }
    }
}

fn dir(app: &AppHandle) -> Result<PathBuf, Failure> {
    let base = app.path().app_local_data_dir().map_err(Failure::failed)?;
    Ok(base.join(DIRECTORY))
}

// The webview names the files; a name can't reach outside the folder.
fn valid_name(name: &str) -> bool {
    !name.is_empty()
        && !name.starts_with('.')
        && name
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || matches!(c, '.' | '_' | '-'))
}

// Saves url as file, reporting progress. Returns the size of the file.
#[tauri::command]
pub async fn music_download(
    app: AppHandle,
    file: String,
    url: String,
    on_progress: Channel<Progress>,
) -> Result<u64, Failure> {
    if !valid_name(&file) {
        return Err(Failure::failed(format!("bad file name {file:?}")));
    }
    let dir = dir(&app)?;
    let cancelled = Arc::new(AtomicBool::new(false));
    RUNNING
        .lock()
        .unwrap()
        .insert(file.clone(), cancelled.clone());
    let name = file.clone();
    let result = tauri::async_runtime::spawn_blocking(move || {
        download(&url, &dir, &name, &cancelled, |p| {
            let _ = on_progress.send(p);
        })
    })
    .await;
    RUNNING.lock().unwrap().remove(&file);
    result.map_err(Failure::failed)?
}

// Stops a download; it fails with Cancelled and leaves no file.
#[tauri::command]
pub fn music_download_cancel(file: String) {
    if let Some(cancelled) = RUNNING.lock().unwrap().get(&file) {
        cancelled.store(true, Ordering::Relaxed);
    }
}

// The files in the folder, unfinished ones included.
#[tauri::command]
pub fn music_files(app: AppHandle) -> Result<Vec<String>, Failure> {
    let entries = match fs::read_dir(dir(&app)?) {
        Ok(entries) => entries,
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(Vec::new()),
        Err(e) => return Err(Failure::failed(e)),
    };
    Ok(entries
        .filter_map(|e| e.ok()?.file_name().into_string().ok())
        .collect())
}

#[tauri::command]
pub fn music_files_delete(app: AppHandle, files: Vec<String>) -> Result<(), Failure> {
    let dir = dir(&app)?;
    for file in files.iter().filter(|f| valid_name(f)) {
        match fs::remove_file(dir.join(file)) {
            Err(e) if e.kind() != std::io::ErrorKind::NotFound => return Err(Failure::failed(e)),
            _ => {}
        }
    }
    Ok(())
}

fn download(
    url: &str,
    dir: &Path,
    file: &str,
    cancelled: &AtomicBool,
    progress: impl Fn(Progress),
) -> Result<u64, Failure> {
    let response = ureq::AgentBuilder::new()
        .timeout_connect(Duration::from_secs(15))
        // A FLAC copy is made on the server before its first byte arrives.
        .timeout_read(Duration::from_secs(11 * 60))
        .build()
        .get(url)
        .call()
        .map_err(|e| match e {
            ureq::Error::Status(code, _) => Failure::Status { code },
            e => Failure::failed(e),
        })?;
    let total = response
        .header("Content-Length")
        .and_then(|v| v.parse().ok())
        .unwrap_or(0);
    fs::create_dir_all(dir).map_err(Failure::failed)?;
    let part = dir.join(format!("{file}.part"));
    let saved = save(response.into_reader(), &part, total, cancelled, progress)
        // Stopped as it ended: it must not be kept.
        .and_then(|bytes| match cancelled.load(Ordering::Relaxed) {
            true => Err(Failure::Cancelled),
            false => Ok(bytes),
        })
        .and_then(|bytes| {
            fs::rename(&part, dir.join(file)).map_err(Failure::failed)?;
            Ok(bytes)
        });
    if saved.is_err() {
        let _ = fs::remove_file(&part);
    }
    saved
}

fn save(
    mut body: impl Read,
    to: &Path,
    total: u64,
    cancelled: &AtomicBool,
    progress: impl Fn(Progress),
) -> Result<u64, Failure> {
    let mut out = BufWriter::new(File::create(to).map_err(Failure::failed)?);
    let mut buf = vec![0; 64 * 1024];
    let mut bytes = 0;
    let mut reported = Instant::now();
    loop {
        if cancelled.load(Ordering::Relaxed) {
            return Err(Failure::Cancelled);
        }
        let n = body.read(&mut buf).map_err(Failure::failed)?;
        if n == 0 {
            break;
        }
        out.write_all(&buf[..n]).map_err(Failure::failed)?;
        bytes += n as u64;
        if reported.elapsed() >= PROGRESS_EVERY {
            progress(Progress { bytes, total });
            reported = Instant::now();
        }
    }
    out.flush().map_err(Failure::failed)?;
    if total > 0 && bytes != total {
        return Err(Failure::failed(format!("got {bytes} of {total} bytes")));
    }
    Ok(bytes)
}

// Where the webview's player finds the downloaded songs:
// http://127.0.0.1:<port>/<token>/<file>. Only this computer reaches it, and
// only with the token. Not a custom scheme: WebKitGTK plays media only over
// http(s) and blob URLs.
static FILES_URL: OnceLock<String> = OnceLock::new();

#[tauri::command]
pub fn music_files_url() -> Option<String> {
    FILES_URL.get().cloned()
}

pub fn serve(app: &AppHandle) -> Result<(), String> {
    let dir = dir(app).map_err(|e| format!("{e:?}"))?;
    let _ = FILES_URL.set(listen(dir)?);
    Ok(())
}

// Serves the files of dir on a new port; returns their base URL.
fn listen(dir: PathBuf) -> Result<String, String> {
    let server = Server::http("127.0.0.1:0").map_err(|e| e.to_string())?;
    let port = server.server_addr().to_ip().ok_or("no port")?.port();
    let mut token = [0u8; 16];
    getrandom::getrandom(&mut token).map_err(|e| e.to_string())?;
    let token: String = token.iter().map(|b| format!("{b:02x}")).collect();
    let prefix = format!("/{token}/");
    let url = format!("http://127.0.0.1:{port}{prefix}");
    std::thread::spawn(move || {
        for request in server.incoming_requests() {
            let (dir, prefix) = (dir.clone(), prefix.clone());
            // A song holds its connection while it plays; the next one, or a
            // seek, comes on another.
            std::thread::spawn(move || {
                let response = song(&dir, &prefix, &request);
                let _ = request.respond(response);
            });
        }
    });
    Ok(url)
}

// The file a request names, by ranges so the player can seek.
fn song(dir: &Path, prefix: &str, request: &Request) -> ResponseBox {
    let name = request.url().strip_prefix(prefix).unwrap_or_default();
    if !valid_name(name) {
        return status(404);
    }
    let Ok(mut file) = File::open(dir.join(name)) else {
        return status(404);
    };
    let Ok(len) = file.metadata().map(|m| m.len()) else {
        return status(500);
    };
    let range = request
        .headers()
        .iter()
        .find(|h| h.field.equiv("Range"))
        .map(|h| byte_range(h.value.as_str(), len));
    let (code, start, end) = match range {
        None => (200, 0, len.saturating_sub(1)),
        Some(Some((start, end))) => (206, start, end),
        Some(None) => {
            return status(416).with_header(header("Content-Range", &format!("bytes */{len}")))
        }
    };
    let size = if len == 0 { 0 } else { end + 1 - start };
    if file.seek(SeekFrom::Start(start)).is_err() {
        return status(500);
    }
    let mut response = Response::new(
        StatusCode(code),
        vec![
            header("Access-Control-Allow-Origin", "*"),
            header("Accept-Ranges", "bytes"),
            header("Content-Type", content_type(name)),
        ],
        Box::new(file.take(size)) as Box<dyn Read + Send>,
        Some(size as usize),
        None,
    );
    if code == 206 {
        response.add_header(header(
            "Content-Range",
            &format!("bytes {start}-{end}/{len}"),
        ));
    }
    response
}

fn status(code: u16) -> ResponseBox {
    Response::empty(code)
        .with_header(header("Access-Control-Allow-Origin", "*"))
        .boxed()
}

fn header(name: &str, value: &str) -> Header {
    Header::from_bytes(name, value).unwrap()
}

// The first and last byte of a Range header ("bytes=0-", "bytes=10-20",
// "bytes=-500"); None when it can't be served.
fn byte_range(header: &str, len: u64) -> Option<(u64, u64)> {
    let (start, end) = header.strip_prefix("bytes=")?.split_once('-')?;
    if len == 0 {
        return None;
    }
    let (start, end) = match (start.trim(), end.trim()) {
        ("", suffix) => (len.saturating_sub(suffix.parse().ok()?), len - 1),
        (start, "") => (start.parse().ok()?, len - 1),
        (start, end) => (start.parse().ok()?, end.parse::<u64>().ok()?.min(len - 1)),
    };
    (start <= end).then_some((start, end))
}

// The player picks its decoder by the type: m4a must not come as audio/m4a.
fn content_type(name: &str) -> &'static str {
    match name.rsplit('.').next().unwrap_or("") {
        "flac" => "audio/flac",
        "mp3" => "audio/mpeg",
        "m4a" => "audio/mp4",
        "aac" => "audio/aac",
        "ogg" | "opus" => "audio/ogg",
        "wav" => "audio/wav",
        "aiff" => "audio/aiff",
        _ => "application/octet-stream",
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn names_stay_in_the_folder() {
        assert!(valid_name("12-lq3x9.flac"));
        assert!(!valid_name(""));
        assert!(!valid_name(".."));
        assert!(!valid_name("../x.flac"));
        assert!(!valid_name("a/b.flac"));
        assert!(!valid_name("a\\b.flac"));
        assert!(!valid_name("a%2Fb.flac"));
    }

    #[test]
    fn ranges() {
        assert_eq!(byte_range("bytes=0-", 100), Some((0, 99)));
        assert_eq!(byte_range("bytes=10-20", 100), Some((10, 20)));
        assert_eq!(byte_range("bytes=90-200", 100), Some((90, 99)));
        assert_eq!(byte_range("bytes=-30", 100), Some((70, 99)));
        assert_eq!(byte_range("bytes=-300", 100), Some((0, 99)));
        assert_eq!(byte_range("bytes=100-", 100), None);
        assert_eq!(byte_range("bytes=20-10", 100), None);
        assert_eq!(byte_range("bytes=0-", 0), None);
        assert_eq!(byte_range("items=0-", 100), None);
        assert_eq!(byte_range("bytes=x-", 100), None);
    }

    #[test]
    fn saves_and_stops() {
        let dir = std::env::temp_dir().join(format!("velox-music-test-{}", std::process::id()));
        fs::create_dir_all(&dir).unwrap();
        let to = dir.join("a.part");
        let running = AtomicBool::new(false);
        let data = vec![7u8; 200_000];
        assert_eq!(
            save(&data[..], &to, 200_000, &running, |_| {}).unwrap(),
            200_000
        );
        assert_eq!(fs::read(&to).unwrap(), data);
        // Cut short by the connection.
        assert!(matches!(
            save(&data[..10], &to, 200_000, &running, |_| {}),
            Err(Failure::Failed { .. })
        ));
        let stopped = AtomicBool::new(true);
        assert!(matches!(
            save(&data[..], &to, 0, &stopped, |_| {}),
            Err(Failure::Cancelled)
        ));
        fs::remove_dir_all(&dir).unwrap();
    }

    #[test]
    fn serves_files_by_range() {
        let dir = std::env::temp_dir().join(format!("velox-music-serve-{}", std::process::id()));
        fs::create_dir_all(&dir).unwrap();
        let data: Vec<u8> = (0..1000).map(|i| i as u8).collect();
        fs::write(dir.join("a.flac"), &data).unwrap();
        let base = listen(dir.clone()).unwrap();
        let get = |path: &str| ureq::get(&format!("{base}{path}"));

        let part = get("a.flac").set("Range", "bytes=10-19").call().unwrap();
        assert_eq!(part.status(), 206);
        assert_eq!(part.header("Content-Range"), Some("bytes 10-19/1000"));
        assert_eq!(part.header("Content-Type"), Some("audio/flac"));
        assert_eq!(part.header("Access-Control-Allow-Origin"), Some("*"));
        let mut body = Vec::new();
        part.into_reader().read_to_end(&mut body).unwrap();
        assert_eq!(body, &data[10..20]);

        let whole = get("a.flac").call().unwrap();
        assert_eq!(whole.status(), 200);
        assert_eq!(whole.header("Content-Length"), Some("1000"));

        let status = |r: Result<ureq::Response, ureq::Error>| match r {
            Err(ureq::Error::Status(code, _)) => code,
            r => panic!("{r:?}"),
        };
        assert_eq!(
            status(get("a.flac").set("Range", "bytes=1000-").call()),
            416
        );
        assert_eq!(status(get("b.flac").call()), 404);
        assert_eq!(status(get("..%2Fa.flac").call()), 404);
        // Without the token.
        let host = base.split('/').nth(2).unwrap();
        assert_eq!(
            status(ureq::get(&format!("http://{host}/a.flac")).call()),
            404
        );
        fs::remove_dir_all(&dir).unwrap();
    }
}
