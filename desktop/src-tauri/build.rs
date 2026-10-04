fn main() {
    // macOS links a self-built libmpv. On Linux, prefer the jellyfin-ffmpeg
    // libmpv that scripts/build-linux.sh puts in libmpv-linux/ (it carries the
    // Dolby Vision reshape filter) and fall back to the distro libmpv.
    let target_os = std::env::var("CARGO_CFG_TARGET_OS").unwrap_or_default();
    let manifest_dir = std::env::var("CARGO_MANIFEST_DIR").unwrap();
    let bundled = std::path::Path::new(&manifest_dir).join("libmpv-linux");
    let libdir = std::env::var("MPV_LIB_DIR")
        .ok()
        .or_else(|| match target_os.as_str() {
            "macos" => Some("/Users/thawng/Desktop/source/mpv-poc/libmpv/lib".into()),
            "linux" if bundled.join("libmpv.so.2").exists() => Some(bundled.display().to_string()),
            // libmpv-2.dll and its import library, from scripts/build-windows.sh.
            "windows" => Some(format!("{manifest_dir}/libmpv-win")),
            _ => None,
        });
    if target_os == "linux" {
        // Where the deb/rpm bundles install the libmpv-linux libraries.
        println!("cargo:rustc-link-arg=-Wl,-rpath,$ORIGIN/../lib/velox-desktop");
        if libdir.is_none() {
            println!("cargo:warning=linking the distro libmpv: Dolby Vision P5 will show wrong colors (run desktop/scripts/build-linux.sh)");
        }
    }
    if let Some(libdir) = libdir {
        println!("cargo:rustc-link-search=native={}", libdir);
        // Windows finds the DLL next to the exe; there is no rpath.
        if target_os != "windows" {
            println!("cargo:rustc-link-arg=-Wl,-rpath,{}", libdir);
        }
    }
    println!("cargo:rustc-link-lib=dylib=mpv");
    println!("cargo:rerun-if-env-changed=MPV_LIB_DIR");
    println!("cargo:rerun-if-changed=libmpv-linux");
    println!("cargo:rerun-if-changed=libmpv-win");

    tauri_build::build()
}
