# PC Closer

PC Closer is a desktop timer for shutting down, restarting, or putting a computer to sleep. It can run an action after a delay or at a local clock time. The compact widget shows the countdown, and the system tray can restore the hidden window.

The current app is written in Go with [Fyne](https://fyne.io/) and [Codnect](https://github.com/codnect) components. Procyon manages startup and shutdown, Chrono schedules actions, and Logy handles logging. Inter and JetBrains Mono are embedded for offline use.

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

## Power actions

Native power actions are disabled by default. The app can still schedule and cancel timers. To enable power actions on a computer you control, set `PC_CLOSER_ENABLE_POWER_ACTIONS=1` before launching it. The operating system's permissions still apply. Closing the app cancels pending work. Minimizing to the tray keeps the timer running.

## Development checks

```sh
go test -tags ci ./...
go test ./...
go vet ./...
```

`-tags ci` uses Fyne's headless driver. The untagged test and build commands use the native desktop toolchain. Use fake power services for tests.

[Go desktop checks](https://github.com/berksemerci/pc-closer-timer/actions/workflows/go-desktop.yml) test and build on Windows, Linux, and macOS. These jobs do not execute native power actions.

The Tauri/Rust/React application remains in the repository for migration comparisons. Its build regenerates the files under `src-tauri/gen/schemas/`. Refer to the [original README](https://github.com/berksemerci/pc-closer-timer/blob/c64c83347f7fe832bcb5e3f5dc983c390a2d9cd8/README.md) to run the legacy version.

## Licenses

There is no published project license. The bundled font notices are in [assets/fonts](assets/fonts). The major dependencies have their own licenses.
