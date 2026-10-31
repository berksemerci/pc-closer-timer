use std::process::Command;
use tauri::{
    image::Image,
    menu::{Menu, MenuItem},
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    Manager,
};

#[tauri::command]
fn execute_power_action(action: String) -> Result<(), String> {
    let (program, arguments): (&str, Vec<&str>) = match (std::env::consts::OS, action.as_str()) {
        ("windows", "shutdown") => ("shutdown", vec!["/s", "/t", "0"]),
        ("windows", "restart") => ("shutdown", vec!["/r", "/t", "0"]),
        ("windows", "sleep") => (
            "rundll32.exe",
            vec!["powrprof.dll,SetSuspendState", "0,1,0"],
        ),
        ("linux", "shutdown") => ("systemctl", vec!["poweroff"]),
        ("linux", "restart") => ("systemctl", vec!["reboot"]),
        ("linux", "sleep") => ("systemctl", vec!["suspend"]),
        ("macos", "shutdown") => (
            "osascript",
            vec!["-e", "tell application \"System Events\" to shut down"],
        ),
        ("macos", "restart") => (
            "osascript",
            vec!["-e", "tell application \"System Events\" to restart"],
        ),
        ("macos", "sleep") => (
            "osascript",
            vec!["-e", "tell application \"System Events\" to sleep"],
        ),
        (_, known) if matches!(known, "shutdown" | "restart" | "sleep") => {
            return Err("Bu işletim sistemi henüz desteklenmiyor.".into());
        }
        _ => return Err("Geçersiz güç işlemi reddedildi.".into()),
    };

    Command::new(program)
        .args(arguments)
        .spawn()
        .map(|_| ())
        .map_err(|error| format!("Sistem komutu başlatılamadı: {error}"))
}

fn tray_icon() -> Image<'static> {
    let size = 32usize;
    let mut pixels = vec![0u8; size * size * 4];
    for y in 0..size {
        for x in 0..size {
            let dx = x as f32 - 15.5;
            let dy = y as f32 - 16.0;
            let distance = (dx * dx + dy * dy).sqrt();
            let ring = (10.0..=13.0).contains(&distance) && !(y < 8 && (12..=19).contains(&x));
            let stem = (14..=17).contains(&x) && (4..=16).contains(&y);
            if ring || stem {
                let offset = (y * size + x) * 4;
                pixels[offset] = 77;
                pixels[offset + 1] = 216;
                pixels[offset + 2] = 255;
                pixels[offset + 3] = 255;
            }
        }
    }
    Image::new_owned(pixels, size as u32, size as u32)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .setup(|app| {
            let show = MenuItem::with_id(app, "show", "PC Closer'ı göster", true, None::<&str>)?;
            let quit = MenuItem::with_id(app, "quit", "Çıkış", true, None::<&str>)?;
            let menu = Menu::with_items(app, &[&show, &quit])?;

            TrayIconBuilder::new()
                .icon(tray_icon())
                .tooltip("PC Closer — Hazır")
                .menu(&menu)
                .on_menu_event(|app, event| match event.id.as_ref() {
                    "show" => {
                        if let Some(window) = app.get_webview_window("main") {
                            let _ = window.show();
                            let _ = window.set_focus();
                        }
                    }
                    "quit" => app.exit(0),
                    _ => {}
                })
                .on_tray_icon_event(|tray, event| {
                    if let TrayIconEvent::Click {
                        button: MouseButton::Left,
                        button_state: MouseButtonState::Up,
                        ..
                    } = event
                    {
                        let app = tray.app_handle();
                        if let Some(window) = app.get_webview_window("main") {
                            let _ = window.show();
                            let _ = window.set_focus();
                        }
                    }
                })
                .build(app)?;
            Ok(())
        })
        .on_window_event(|window, event| {
            if let tauri::WindowEvent::CloseRequested { api, .. } = event {
                api.prevent_close();
                let _ = window.hide();
            }
        })
        .invoke_handler(tauri::generate_handler![execute_power_action])
        .run(tauri::generate_context!())
        .expect("PC Closer başlatılamadı");
}
