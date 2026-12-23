use std::sync::Mutex;
use std::time::{Duration, Instant};

use tauri::webview::{PageLoadEvent, PageLoadPayload};
use tauri::{AppHandle, Emitter, Manager, Runtime, Webview, WebviewWindow, Window, WindowEvent};

const ASK_LIMIT: Duration = Duration::from_secs(8);

#[derive(Default)]
pub struct CloseGuard {
    armed: Mutex<bool>,
    allowed: Mutex<bool>,
    asked: Mutex<Option<Instant>>,
}

#[tauri::command]
pub fn close_guard(window: WebviewWindow, action: String) -> Result<(), String> {
    let guard = window.state::<CloseGuard>();
    match action.as_str() {
        "ready" => *guard.armed.lock().unwrap() = true,
        "off" => *guard.armed.lock().unwrap() = false,
        "ask" => crate::focus_main(window.app_handle()),
        "close" => {
            *guard.allowed.lock().unwrap() = true;
            *guard.asked.lock().unwrap() = None;
            window.close().map_err(|e| e.to_string())?;
        }
        "stay" => *guard.asked.lock().unwrap() = None,
        _ => return Err(format!("close_guard: no action {action}")),
    }
    Ok(())
}

pub fn on_load(webview: &Webview, load: &PageLoadPayload<'_>) {
    if load.event() == PageLoadEvent::Started {
        let guard = webview.state::<CloseGuard>();
        *guard.armed.lock().unwrap() = false;
        *guard.asked.lock().unwrap() = None;
    }
}

pub fn quit<R: Runtime>(app: &AppHandle<R>) {
    let armed = *app.state::<CloseGuard>().armed.lock().unwrap();
    match app.get_webview_window("main") {
        Some(window) if armed => {
            let _ = window.close();
        }
        _ => app.exit(0),
    }
}

pub fn on_event(window: &Window, event: &WindowEvent) {
    let WindowEvent::CloseRequested { api, .. } = event else { return };
    if window.label() != "main" {
        return;
    }
    let guard = window.state::<CloseGuard>();
    if *guard.allowed.lock().unwrap() || !*guard.armed.lock().unwrap() {
        return;
    }
    let mut asked = guard.asked.lock().unwrap();
    if asked.is_some_and(|at| at.elapsed() > ASK_LIMIT) {
        return;
    }
    api.prevent_close();
    if asked.is_none() {
        *asked = Some(Instant::now());
        let _ = window.emit_to("main", "fm-close-requested", ());
    }
}
