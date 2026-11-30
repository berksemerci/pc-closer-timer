# PC Closer

PC Closer is a desktop timer for shutting down, restarting, or putting a computer to sleep. It can run an action after a delay or at a local clock time. The compact widget shows the countdown, and the system tray can restore the hidden window.

The current app is written in Go with [Fyne](https://fyne.io/) and [Codnect](https://github.com/codnect) components. Procyon manages startup and shutdown, Chrono schedules actions, and Logy handles logging. Inter and JetBrains Mono are embedded for offline use.

## Download a build

For a versioned download, use [GitHub Releases](https://github.com/berksemerci/pc-closer-timer/releases). For a development build, open a successful [Go desktop builds](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml) run and select your archive under **Artifacts**. CI artifacts require GitHub sign-in and are retained for 30 days.

| Platform | Artifact | Launch after extracting |
| --- | --- | --- |
| Windows x64 | `PC-Closer-v1.0.0-windows-amd64.zip` | Open `PC Closer.exe` |
| Linux x64 | `PC-Closer-v1.0.0-linux-amd64.tar.gz` | Run `./pc-closer` from a desktop session |
| macOS Apple Silicon | `PC-Closer-v1.0.0-darwin-arm64.tar.gz` | Open `PC Closer.app` |
| macOS Intel | `PC-Closer-v1.0.0-darwin-amd64.tar.gz` | Open `PC Closer.app` |

Linux builds target Ubuntu 24.04 and compatible distributions with the desktop graphics libraries installed. macOS builds use an ad-hoc signature and are not notarized. Gatekeeper may block downloaded CI builds.

## Build and run

Install a supported Go release (the module minimum is Go 1.25) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). Windows needs a C compiler such as MinGW-w64 on PATH, macOS needs the Xcode command-line tools, and Linux needs graphics development headers.

```sh
go run ./cmd/pc-closer
go build -o dist-go/ ./cmd/pc-closer
```

The build produces `dist-go/pc-closer.exe` on Windows or `dist-go/pc-closer` on Linux and macOS.

For a Windows executable that opens without a console:

```powershell
go build -ldflags=-H=windowsgui -o dist-go/pc-closer.exe ./cmd/pc-closer
```

To reproduce a package locally, run `pwsh -File scripts/package-desktop.ps1` on the target OS. The script also needs the platform tools `objdump` on Windows, `tar` and `ldd` on Linux, or `tar` and the Xcode command-line tools on macOS.

## Power actions

Native power actions are disabled by default. The app can still schedule and cancel timers. To enable power actions on a computer you control, set `PC_CLOSER_ENABLE_POWER_ACTIONS=1` before launching it. The operating system's permissions still apply. Closing the app cancels pending work. Minimizing to the tray keeps the timer running.

## Development checks

```sh
go test -tags ci ./...
go test ./...
go vet ./...
```

`-tags ci` uses Fyne's headless driver. The untagged test and build commands use the native desktop toolchain. Use fake power services for tests.

[Go desktop builds](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml) test and package on Windows, Linux, and macOS. These jobs do not execute native power actions.

The Tauri/Rust/React application remains in the repository for migration comparisons. Its build regenerates the files under `src-tauri/gen/schemas/`. Refer to the [original README](https://github.com/berksemerci/pc-closer-timer/blob/c64c83347f7fe832bcb5e3f5dc983c390a2d9cd8/README.md) to run the legacy version.

## Licenses

There is no published project license. The bundled font notices are in [assets/fonts](assets/fonts). The major dependencies have their own licenses.
