import { Minus, MoonStar, X } from "lucide-react";
import { getCurrentWindow } from "@tauri-apps/api/window";
import { isTauri } from "@tauri-apps/api/core";

export function TitleBar() {
  const minimize = () => isTauri() && void getCurrentWindow().minimize();
  const hide = () => isTauri() && void getCurrentWindow().hide();

  return (
    <header className="titlebar">
      <div className="brand" data-tauri-drag-region>
        <span className="brand-mark">
          <MoonStar size={16} strokeWidth={2.2} />
        </span>
        <span>PC CLOSER</span>
        <span className="version">02</span>
      </div>
      <div className="window-controls">
        <button type="button" aria-label="Küçült" onClick={minimize}>
          <Minus size={15} />
        </button>
        <button type="button" className="close" aria-label="Gizle" onClick={hide}>
          <X size={15} />
        </button>
      </div>
    </header>
  );
}
