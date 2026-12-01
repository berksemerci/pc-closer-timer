<div align="center">

<img src="assets/app-icon.png" alt="PC Closer icon" width="112" height="112">

# PC Closer

**Schedule a shutdown, restart, or sleep — then forget about it.**

A small, native, offline desktop timer for Windows, Linux, and macOS, written in Go.

[![Go desktop builds](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml/badge.svg)](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml)
[![Latest release](https://img.shields.io/github/v/release/berksemerci/pc-closer-timer?label=release&color=7de8c9)](https://github.com/berksemerci/pc-closer-timer/releases/latest)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)
![Fyne](https://img.shields.io/badge/UI-Fyne%20v2.8-5c6bc0)
![Built with Codnect](https://img.shields.io/badge/built%20with-Codnect-111827)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-555)

[Download](#download) · [Features](#features) · [Build from source](#build-from-source) · [Architecture](#architecture) · [Acknowledgements](#acknowledgements)

<br>

<img src="docs/screenshots/main-delay.png" alt="PC Closer main window with the shutdown action selected and a 1 hour 30 minute delay" width="760">

</div>

---

## About

PC Closer turns your computer off, restarts it, or puts it to sleep at the moment you choose. Pick an action, set a delay or a clock time, and the app counts down in a clean window or in a tiny always-visible widget. Hide it to the system tray and it keeps working in the background.

> [!NOTE]
> **PC Closer is my first application developed with Go.** It started life as a Tauri app (Rust + React + TypeScript) and was rewritten from the ground up in Go, using [Fyne](https://fyne.io/) for the interface and the [Codnect](https://github.com/codnect) ecosystem for the application runtime, scheduling, and logging.

## Features

- **Three power actions** — shut down, restart, or sleep.
- **Two ways to schedule** — after a delay (hours / minutes / seconds) or at a local 24-hour clock time. If that time has already passed today, it rolls over to tomorrow.
- **Live estimate** — see exactly when the action will run (“Runs around Mon, Nov 30 · 22:00”) before you commit.
- **Countdown ring** — a progress ring with a monospaced timer and the exact scheduled time.
- **Final warning** — the last 10 seconds turn amber, and you can still cancel.
- **Compact widget** — a slim 320 × 52 bar that shows the remaining time, with cancel and restore buttons.
- **System tray** — minimize to the tray and the timer keeps running. Restore or quit from the tray menu.
- **Safe by design** — only fixed, allowlisted system commands are used, closing the app cancels any pending action, and a dry-run mode lets you test without running anything (see [Power actions](#power-actions)).
- **Dark and light themes** — switch at any time in Settings. The choice is remembered.
- **English and Turkish** — the whole interface, including dates and messages, is available in both languages. English is the default.
- **Update check** — check GitHub Releases for a new version on demand, or automatically at startup.
- **Force close** — optionally close apps that are still running instead of waiting for them on shutdown or restart (Windows and Linux).
- **Offline first** — no network access unless you check for updates, and no HTTP listener. Inter and JetBrains Mono are embedded in the binary.
- **Cross-platform** — native builds for Windows x64, Linux x64, macOS Apple Silicon, and macOS Intel.

## Screenshots

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/main-clock.png" alt="Scheduling at a local clock time"></td>
    <td width="50%"><img src="docs/screenshots/running.png" alt="Countdown running for a scheduled shutdown"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>At a clock time</b> — schedule for a specific local time</sub></td>
    <td align="center"><sub><b>Countdown</b> — progress ring and exact target time</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/warning.png" alt="Final 10 second warning in amber"></td>
    <td width="50%"><img src="docs/screenshots/about.png" alt="About window with Codnect credits"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Final warning</b> — the last 10 seconds, still cancellable</sub></td>
    <td align="center"><sub><b>About</b> — credits and licenses</sub></td>
  </tr>
</table>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/settings.png" alt="Settings window with theme, language, update and force close options"></td>
    <td width="50%"><img src="docs/screenshots/main-light-tr.png" alt="Main window in the light theme and Turkish"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Settings</b> — theme, language, updates, and force close</sub></td>
    <td align="center"><sub><b>Light theme in Turkish</b></sub></td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshots/compact.png" alt="Compact countdown widget" width="480"><br>
  <sub><b>Compact widget</b> — keep an eye on the countdown without the full window</sub>
</p>

## Download

Get the latest version from [**GitHub Releases**](https://github.com/berksemerci/pc-closer-timer/releases/latest). Each release includes a `SHA256SUMS.txt` file so you can verify your download.

| Platform | Archive | Launch after extracting |
| --- | --- | --- |
| Windows x64 | `PC-Closer-v1.0.0-windows-amd64.zip` | Open `PC Closer.exe` |
| Linux x64 | `PC-Closer-v1.0.0-linux-amd64.tar.gz` | Run `./pc-closer` from a desktop session |
| macOS Apple Silicon | `PC-Closer-v1.0.0-darwin-arm64.tar.gz` | Open `PC Closer.app` |
| macOS Intel | `PC-Closer-v1.0.0-darwin-amd64.tar.gz` | Open `PC Closer.app` |

- **Linux** builds target Ubuntu 24.04 and compatible distributions with the desktop graphics libraries installed.
- **macOS** builds are ad-hoc signed and not notarized, so Gatekeeper may block them on first launch. Right-click the app and choose **Open**, or allow it in **System Settings → Privacy & Security**.
- **Development builds** are available as artifacts on successful [Go desktop builds](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml) runs (GitHub sign-in required, kept for 30 days).

## Settings

Open **Settings** from the title bar. Changes apply immediately, keep any running timer, and are saved for the next launch.

| Setting | Options | Default |
| --- | --- | --- |
| Appearance | Dark or Light | Dark |
| Language | English or Türkçe | English |
| Updates | **Check now**, and *Check for updates when the app starts* | Off |
| Force close open apps | On or off | Off |

**Updates.** PC Closer only contacts the network when you click **Check now** or turn on the startup check. It reads the latest release from the GitHub API and, when a newer version exists, shows a download link to the release page. Nothing is downloaded or installed automatically.

**Force close open apps.** Normally, apps can delay a shutdown or restart — for example, to ask you to save a document. With this option on, PC Closer closes them without waiting. Unsaved work in those apps will be lost. It does not affect sleep.

| Platform | Force close behavior |
| --- | --- |
| Windows | Adds `/f` to `shutdown.exe`, which closes running apps without warning them |
| Linux | Adds `-i` to `systemctl`, which ignores inhibitor locks held by apps |
| macOS | Not available. macOS always lets apps ask to save, and forcing past that needs administrator rights |

## Power actions

When the countdown reaches zero, PC Closer runs the selected action right away. Cancel the timer before then if you change your mind — the last 10 seconds are highlighted as a final warning.

To try the app without touching your computer, start it in **dry-run mode** by setting `PC_CLOSER_DRY_RUN=1`. Timers schedule and count down as usual, but the action is skipped and the app shows a notice instead:

```powershell
# Windows (PowerShell)
$env:PC_CLOSER_DRY_RUN = "1"; & ".\PC Closer.exe"
```

```sh
# Linux
PC_CLOSER_DRY_RUN=1 ./pc-closer

# macOS
PC_CLOSER_DRY_RUN=1 "PC Closer.app/Contents/MacOS/pc-closer"
```

Each action maps to a fixed, allowlisted system command. Your operating system's permissions still apply. The commands below are the defaults; [Force close](#settings) adds a flag on Windows and Linux.

| Action | Windows | Linux | macOS |
| --- | --- | --- | --- |
| Shut down | `shutdown.exe /s /t 0` | `systemctl poweroff` | `osascript` → System Events `shut down` |
| Restart | `shutdown.exe /r /t 0` | `systemctl reboot` | `osascript` → System Events `restart` |
| Sleep | `rundll32.exe powrprof.dll,SetSuspendState` | `systemctl suspend` | `osascript` → System Events `sleep` |

> [!IMPORTANT]
> Closing the app cancels any pending action. Minimizing to the tray keeps the timer running.

## Build from source

**Requirements**

- Go 1.25 or newer
- The [Fyne prerequisites](https://docs.fyne.io/started/quick/) for your platform:
  - **Windows:** a C compiler such as MinGW-w64 on `PATH`
  - **macOS:** Xcode command-line tools
  - **Linux:** graphics headers, for example `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`

**Run and build**

```sh
git clone https://github.com/berksemerci/pc-closer-timer.git
cd pc-closer-timer

go run ./cmd/pc-closer                       # run from source
go build -o dist-go/ ./cmd/pc-closer         # build a binary into dist-go/
```

For a Windows executable that opens without a console window:

```powershell
go build -ldflags=-H=windowsgui -o dist-go/pc-closer.exe ./cmd/pc-closer
```

To produce a release-style archive locally, run `pwsh -File scripts/package-desktop.ps1` on the target OS. The script also needs `objdump` on Windows, `tar` and `ldd` on Linux, or `tar` and the Xcode command-line tools on macOS.

**Tests**

```sh
go test ./...                 # native desktop toolchain
go test -tags ci ./...        # headless Fyne driver
go vet ./...
go test -race ./internal/timer ./internal/scheduler ./internal/power
```

Tests use fake power services and never shut down the machine. CI runs the same checks and packages the app on Windows, Linux, and macOS for every push.

## Architecture

```text
cmd/pc-closer          Entry point: creates the Procyon application
internal/bootstrap     Procyon runner that owns the Fyne event loop and app lifecycle
internal/timer         Timer state machine: single source of truth, final warning, at-most-once execution
internal/scheduler     Chrono adapter with exact-deadline precision and cancellation
internal/power         Allowlisted native power commands and force close, behind build constraints
internal/update        GitHub Releases update check
internal/logging       Logy-backed structured logger
internal/ui            Fyne views: main window, compact widget, clock picker, Settings, About, themes, translations
packaging              Version number and platform packaging files
assets                 App icon and embedded Inter / JetBrains Mono fonts
```

How it fits together:

1. **Procyon** starts the application and registers a singleton runner. Its blocking `Run` method owns the Fyne main loop, and `Dispose` cancels everything cleanly on exit.
2. The **timer engine** holds one immutable scheduled action with an absolute deadline. Each schedule gets a new generation, so stale callbacks are rejected and an action can run at most once.
3. **Chrono** schedules the one-shot deadline. The adapter corrects Chrono's whole-second truncation so the action fires at the exact deadline, and a single cancellation handle stops both timers.
4. **Logy** records lifecycle events. Power actions go through a typed, allowlisted service. Tests use fake services, and `PC_CLOSER_DRY_RUN=1` skips the action.

## Acknowledgements

PC Closer would not exist in its current form without the open-source work of [**@codnect**](https://github.com/codnect). Huge thanks to the Codnect team and contributors for building a clean, well-designed Go ecosystem. It made my first Go application a genuinely enjoyable experience.

| Component | Role in PC Closer | License |
| --- | --- | --- |
| [**Procyon**](https://github.com/codnect/procyon) by [@codnect](https://github.com/codnect) (`go.codnect.io/procyon`) | Application framework: component registration, lifecycle, and clean shutdown | Apache 2.0 |
| [**Chrono**](https://github.com/codnect/chrono) by [@codnect](https://github.com/codnect) (`codnect.io/chrono`) | Task scheduler for the one-shot power action deadline | MIT |
| [**Logy**](https://github.com/codnect/logy) by [@codnect](https://github.com/codnect) (`codnect.io/logy`) | Fast, structured logging | MIT |
| [**Tag**](https://github.com/codnect/tag) by [@codnect](https://github.com/codnect) (`codnect.io/tag`) | Declarative struct tag parsing, used through the Codnect stack | Apache 2.0 |

Thanks also to:

- [**Fyne**](https://fyne.io/) ([@fyne-io](https://github.com/fyne-io)) — the cross-platform GUI toolkit behind every window, widget, and tray menu (BSD 3-Clause).
- [**Inter**](https://rsms.me/inter/) and [**JetBrains Mono**](https://www.jetbrains.com/lp/mono/) — the embedded typefaces (SIL Open Font License 1.1). Their notices are in [`assets/fonts`](assets/fonts).
- The **Go team** for a language and toolchain that make native, single-binary desktop apps this approachable.

## Project history

The first version of PC Closer was built with Tauri, Rust, React, and TypeScript. Version 1.0.0 is a full rewrite in Go that keeps the same features and design while shipping a single native binary for each platform. The legacy Tauri source remains in the repository (`src/`, `src-tauri/`) for comparison. See the [original README](https://github.com/berksemerci/pc-closer-timer/blob/c64c83347f7fe832bcb5e3f5dc983c390a2d9cd8/README.md) to run it.

## Support

If PC Closer is useful to you, you can support its development on [**Buy Me a Coffee**](https://buymeacoffee.com/berksemerci). Bug reports and suggestions are welcome in [Issues](https://github.com/berksemerci/pc-closer-timer/issues).

## License

No project license has been published yet, so all rights are reserved by the author. Bundled fonts and third-party dependencies are distributed under their own licenses, listed in [Acknowledgements](#acknowledgements).

<div align="center">
<br>
<sub>Made with Go by <a href="https://github.com/berksemerci">Berk Semerci</a> · Powered by <a href="https://github.com/codnect">Codnect</a> and <a href="https://fyne.io/">Fyne</a></sub>
</div>
