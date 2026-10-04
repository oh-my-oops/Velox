// Embed a GtkGLArea underneath the Tauri WebKitWebView so libmpv can render
// directly into the same window the webview lives in — the Linux counterpart
// of mac_embed.rs + gl_view.rs.
//
// Widget tree after install:
//
//   GtkWindow
//     └── GtkOverlay
//           ├── GtkBox (Tauri's default vbox; main child → drawn at the bottom)
//           │     └── GtkGLArea
//           └── WebKitWebView  (overlay child → drawn on top; the
//                               `transparent` window config already
//                               clears its background)
//
// The webview's grandparent must stay the GtkWindow: Tauri's click handler for
// resizing undecorated windows downcasts it and panics otherwise.

#![cfg(target_os = "linux")]

use gtk::glib;
use gtk::glib::translate::ToGlibPtr;
use gtk::prelude::*;
use libmpv2::render::{OpenGLInitParams, RenderContext, RenderParam, RenderParamApiType};
use std::cell::RefCell;
use std::ffi::{c_char, c_void, CString};
use std::rc::Rc;
use tauri::WebviewWindow;

const GL_FRAMEBUFFER_BINDING: u32 = 0x8CA6;

type GetProcAddressFn = unsafe extern "C" fn(*const c_char) -> *mut c_void;
type GetIntegervFn = unsafe extern "C" fn(u32, *mut i32);

thread_local! {
    // GTK widgets are main-thread only. mpv's update callback fires on its own
    // thread and reaches the area through this slot via the main context.
    static GL_AREA: RefCell<Option<gtk::GLArea>> = const { RefCell::new(None) };
}

struct Renderer {
    ctx: RenderContext,
    get_integerv: GetIntegervFn,
}

pub fn install_video_layer(
    window: &WebviewWindow,
    mpv: *mut libmpv2_sys::mpv_handle,
) -> Result<(), String> {
    // Raw pointers are not Send. The handle outlives the window: it lives in AppState.
    let mpv_addr = mpv as usize;
    window
        .with_webview(
            move |webview| match embed(webview.inner().upcast(), mpv_addr as *mut _) {
                Ok(()) => eprintln!("[linux_embed] video layer installed"),
                Err(e) => eprintln!("[linux_embed] failed to install video layer: {e}"),
            },
        )
        .map_err(|e| e.to_string())
}

fn embed(webview: gtk::Widget, mpv: *mut libmpv2_sys::mpv_handle) -> Result<(), String> {
    let vbox = webview
        .parent()
        .and_then(|p| p.downcast::<gtk::Box>().ok())
        .ok_or("webview is not inside a GtkBox")?;
    let window = vbox
        .parent()
        .and_then(|p| p.downcast::<gtk::Window>().ok())
        .ok_or("GtkBox is not inside a GtkWindow")?;

    let gl_area = gtk::GLArea::new();
    // Render only when mpv has a new frame (or the area resizes), not on every
    // repaint of the webview above it.
    gl_area.set_auto_render(false);

    let renderer: Rc<RefCell<Option<Renderer>>> = Rc::default();

    let slot = renderer.clone();
    let mpv_addr = mpv as usize;
    gl_area.connect_realize(move |area| {
        area.make_current();
        if let Some(e) = area.error() {
            eprintln!("[linux_embed] GL context unavailable: {e}");
            return;
        }
        match create_renderer(mpv_addr as *mut _) {
            Ok(r) => *slot.borrow_mut() = Some(r),
            Err(e) => eprintln!("[linux_embed] mpv render context: {e}"),
        }
    });

    let slot = renderer.clone();
    gl_area.connect_unrealize(move |area| {
        // mpv frees its GL objects here, so the context must still be current.
        area.make_current();
        slot.borrow_mut().take();
    });

    gl_area.connect_render(move |area, _| {
        if let Some(r) = renderer.borrow().as_ref() {
            // GtkGLArea renders into its own FBO, not the default framebuffer.
            let mut fbo = 0;
            unsafe { (r.get_integerv)(GL_FRAMEBUFFER_BINDING, &mut fbo) };
            let scale = area.scale_factor();
            let (w, h) = (
                area.allocated_width() * scale,
                area.allocated_height() * scale,
            );
            let _ = r.ctx.update();
            if let Err(e) = r.ctx.render::<()>(fbo, w, h, true) {
                eprintln!("[linux_embed] render failed: {e}");
            }
        }
        glib::Propagation::Stop
    });

    GL_AREA.with(|slot| *slot.borrow_mut() = Some(gl_area.clone()));

    // `webview` and `vbox` keep their own references, so they survive removal.
    vbox.remove(&webview);
    window.remove(&vbox);
    vbox.pack_start(&gl_area, true, true, 0);
    let overlay = gtk::Overlay::new();
    overlay.add(&vbox);
    overlay.add_overlay(&webview);
    window.add(&overlay);
    overlay.show_all();
    webview.grab_focus();
    Ok(())
}

// Called from the realize handler, with the area's GL context current.
fn create_renderer(mpv: *mut libmpv2_sys::mpv_handle) -> Result<Renderer, String> {
    let get_proc_address = current_get_proc_address()?;
    let get_integerv =
        load_gl_fn(get_proc_address, "glGetIntegerv").ok_or("glGetIntegerv not found")?;

    let mut params = vec![
        RenderParam::ApiType(RenderParamApiType::OpenGl),
        RenderParam::InitParams(OpenGLInitParams {
            get_proc_address: mpv_get_proc_address,
            ctx: get_proc_address,
        }),
    ];
    // VAAPI needs the native display to hand decoded frames to GL without a
    // copy through system memory; without it mpv falls back to vaapi-copy.
    if let Some(wl_display) = wayland_display() {
        params.push(RenderParam::WaylandDisplay(wl_display));
    }
    let mut ctx = RenderContext::new(unsafe { &mut *mpv }, params).map_err(|e| format!("{e:?}"))?;

    // mpv calls this from its own thread when a new frame is ready.
    ctx.set_update_callback(|| {
        glib::MainContext::default().invoke(|| {
            GL_AREA.with(|slot| {
                if let Some(area) = slot.borrow().as_ref() {
                    area.queue_render();
                }
            });
        });
    });

    Ok(Renderer {
        ctx,
        get_integerv: unsafe { std::mem::transmute::<*mut c_void, GetIntegervFn>(get_integerv) },
    })
}

extern "C" {
    // Exported by libgdk-3, which gtk already links.
    fn gdk_wayland_display_get_wl_display(display: *mut gtk::gdk::ffi::GdkDisplay) -> *mut c_void;
}

fn wayland_display() -> Option<*const c_void> {
    let display = gtk::gdk::Display::default()?;
    if display.type_().name() != "GdkWaylandDisplay" {
        return None;
    }
    let wl_display = unsafe { gdk_wayland_display_get_wl_display(display.to_glib_none().0) };
    (!wl_display.is_null()).then_some(wl_display as *const c_void)
}

fn mpv_get_proc_address(get_proc_address: &GetProcAddressFn, name: &str) -> *mut c_void {
    load_gl_fn(*get_proc_address, name).unwrap_or(std::ptr::null_mut())
}

fn load_gl_fn(get_proc_address: GetProcAddressFn, name: &str) -> Option<*mut c_void> {
    let name = CString::new(name).ok()?;
    let f = unsafe { get_proc_address(name.as_ptr()) };
    (!f.is_null()).then_some(f)
}

/// Picks the loader for whichever GL API GDK created the area's context with:
/// EGL on Wayland (and EGL-on-X11), GLX on classic X11.
fn current_get_proc_address() -> Result<GetProcAddressFn, String> {
    unsafe {
        if let Some(egl) = open_lib("libEGL.so.1") {
            let current_context = egl
                .get::<unsafe extern "C" fn() -> *mut c_void>(b"eglGetCurrentContext\0")
                .map_err(|e| e.to_string())?;
            if !current_context().is_null() {
                let f = egl
                    .get::<GetProcAddressFn>(b"eglGetProcAddress\0")
                    .map_err(|e| e.to_string())?;
                return Ok(*f);
            }
        }
        let glx = open_lib("libGL.so.1").ok_or("no current EGL context and no libGL for GLX")?;
        let f = glx
            .get::<GetProcAddressFn>(b"glXGetProcAddressARB\0")
            .map_err(|e| e.to_string())?;
        Ok(*f)
    }
}

// GTK has already loaded these, so this only takes another reference. It is
// leaked on purpose: the function pointers handed to mpv must stay valid.
fn open_lib(name: &str) -> Option<&'static libloading::Library> {
    unsafe { libloading::Library::new(name).ok() }.map(|lib| &*Box::leak(Box::new(lib)))
}
