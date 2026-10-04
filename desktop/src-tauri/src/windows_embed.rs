// Hosts mpv's video window underneath the WebView2 — the Windows counterpart
// of mac_embed.rs and linux_embed.rs.
//
// libmpv's render API only renders through OpenGL, so on Windows mpv keeps its
// own D3D11 renderer (vo=gpu-next) and draws into a window it creates inside
// the host window made here, which becomes its `wid`. Children of the main
// window after install:
//
//   main window
//     ├── WebView2 container (wry)   on top; transparent background
//     └── VeloxVideoHost             at the bottom; black
//           └── mpv's window         created by mpv, follows the host's size

#![cfg(target_os = "windows")]

use tauri::{WebviewWindow, WindowEvent};
use windows::core::{w, PCWSTR};
use windows::Win32::Foundation::{HWND, LPARAM, LRESULT, RECT, WPARAM};
use windows::Win32::Graphics::Gdi::{GetStockObject, BLACK_BRUSH, HBRUSH};
use windows::Win32::System::LibraryLoader::GetModuleHandleW;
use windows::Win32::UI::WindowsAndMessaging::{
    CreateWindowExW, DefWindowProcW, GetClientRect, RegisterClassW, SetWindowPos, HWND_BOTTOM,
    SWP_NOACTIVATE, WINDOW_EX_STYLE, WNDCLASSW, WS_CHILD, WS_CLIPCHILDREN, WS_VISIBLE,
};

/// Creates the host window and returns its handle, for mpv's `wid` option.
pub fn install_video_layer(window: &WebviewWindow) -> Result<i64, String> {
    let parent = window.hwnd().map_err(|e| e.to_string())?;
    let host = unsafe { create_host(parent) }.map_err(|e| e.to_string())?;

    // Raw handles are not Send. The host lives as long as the main window.
    let host_addr = host.0 as isize;
    window.on_window_event(move |event| {
        if let WindowEvent::Resized(size) = event {
            let host = HWND(host_addr as *mut _);
            let (w, h) = (size.width as i32, size.height as i32);
            let _ = unsafe { SetWindowPos(host, Some(HWND_BOTTOM), 0, 0, w, h, SWP_NOACTIVATE) };
        }
    });
    Ok(host_addr as i64)
}

unsafe fn create_host(parent: HWND) -> windows::core::Result<HWND> {
    let instance = GetModuleHandleW(PCWSTR::null())?;
    let class_name = w!("VeloxVideoHost");
    RegisterClassW(&WNDCLASSW {
        lpfnWndProc: Some(host_proc),
        hInstance: instance.into(),
        hbrBackground: HBRUSH(GetStockObject(BLACK_BRUSH).0),
        lpszClassName: class_name,
        ..Default::default()
    });

    let mut rect = RECT::default();
    GetClientRect(parent, &mut rect)?;
    // No WS_CLIPSIBLINGS, so the webview above, which covers the whole window,
    // doesn't clip the video away.
    let host = CreateWindowExW(
        WINDOW_EX_STYLE::default(),
        class_name,
        PCWSTR::null(),
        WS_CHILD | WS_VISIBLE | WS_CLIPCHILDREN,
        0,
        0,
        rect.right,
        rect.bottom,
        Some(parent),
        None,
        Some(instance.into()),
        None,
    )?;
    // The webview stays on top: it draws the UI and takes the input.
    SetWindowPos(
        host,
        Some(HWND_BOTTOM),
        0,
        0,
        rect.right,
        rect.bottom,
        SWP_NOACTIVATE,
    )?;
    Ok(host)
}

unsafe extern "system" fn host_proc(
    hwnd: HWND,
    msg: u32,
    wparam: WPARAM,
    lparam: LPARAM,
) -> LRESULT {
    DefWindowProcW(hwnd, msg, wparam, lparam)
}
