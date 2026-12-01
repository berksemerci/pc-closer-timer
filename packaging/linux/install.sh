#!/bin/sh
# Installs PC Closer for the current user, with its icon and a menu entry.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
bin="$HOME/.local/bin"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
icons="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps"

mkdir -p "$bin" "$apps" "$icons"
install -m 755 "$here/pc-closer" "$bin/pc-closer"
install -m 644 "$here/pc-closer.png" "$icons/pc-closer.png"
sed "s|^Exec=.*|Exec=$bin/pc-closer|" "$here/pc-closer.desktop" > "$apps/pc-closer.desktop"
chmod 644 "$apps/pc-closer.desktop"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$apps" || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -q "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor" || true
echo "PC Closer is installed. Open it from your applications menu."
