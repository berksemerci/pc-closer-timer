import { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowRight,
  Check,
  Clock3,
  Maximize2,
  Minimize2,
  Moon,
  Power,
  RefreshCw,
  ShieldCheck,
  TimerReset,
  X,
} from "lucide-react";
import { invoke, isTauri } from "@tauri-apps/api/core";
import { getCurrentWindow, LogicalSize } from "@tauri-apps/api/window";
import { ActionCard } from "./components/ActionCard";
import { DurationInput } from "./components/DurationInput";
import { TitleBar } from "./components/TitleBar";

type PowerAction = "shutdown" | "restart" | "sleep";
type Mode = "duration" | "clock";
type Phase = "idle" | "running" | "warning" | "complete";

const ACTIONS = {
  shutdown: { title: "Bilgisayarı kapat", short: "Kapatılıyor", icon: Power },
  restart: { title: "Yeniden başlat", short: "Yeniden başlatılıyor", icon: RefreshCw },
  sleep: { title: "Uykuya geçir", short: "Uykuya geçiliyor", icon: Moon },
} satisfies Record<PowerAction, { title: string; short: string; icon: typeof Power }>;

function formatTime(totalSeconds: number) {
  const safe = Math.max(0, Math.ceil(totalSeconds));
  const hours = Math.floor(safe / 3600);
  const minutes = Math.floor((safe % 3600) / 60);
  const seconds = safe % 60;
  return [hours, minutes, seconds].map((part) => String(part).padStart(2, "0"));
}

function targetForClock(clock: string) {
  const [hours, minutes] = clock.split(":").map(Number);
  const target = new Date();
  target.setHours(hours, minutes, 0, 0);
  if (target.getTime() <= Date.now()) target.setDate(target.getDate() + 1);
  return target.getTime();
}

function App() {
  const [action, setAction] = useState<PowerAction>("shutdown");
  const [mode, setMode] = useState<Mode>("duration");
  const [hours, setHours] = useState(1);
  const [minutes, setMinutes] = useState(30);
  const [seconds, setSeconds] = useState(0);
  const [clock, setClock] = useState("23:30");
  const [phase, setPhase] = useState<Phase>("idle");
  const [target, setTarget] = useState<number | null>(null);
  const [remaining, setRemaining] = useState(0);
  const [initialSeconds, setInitialSeconds] = useState(1);
  const [compact, setCompact] = useState(false);
  const [error, setError] = useState("");
  const executing = useRef(false);

  const selected = ACTIONS[action];
  const [displayHours, displayMinutes, displaySeconds] = formatTime(remaining);
  const progress = Math.min(1, Math.max(0, 1 - remaining / initialSeconds));
  const circumference = 2 * Math.PI * 54;

  const plannedLabel = useMemo(() => {
    if (!target) return "";
    return new Intl.DateTimeFormat("tr-TR", {
      weekday: "short",
      hour: "2-digit",
      minute: "2-digit",
    }).format(new Date(target));
  }, [target]);

  useEffect(() => {
    if (!target || phase === "idle" || phase === "complete") return;
    const update = () => {
      const value = Math.max(0, (target - Date.now()) / 1000);
      setRemaining(value);
      if (value <= 10 && value > 0) setPhase("warning");
      if (value <= 0 && !executing.current) {
        executing.current = true;
        setPhase("complete");
        if (isTauri()) {
          invoke("execute_power_action", { action }).catch((reason: unknown) => {
            executing.current = false;
            setPhase("idle");
            setError(String(reason));
          });
        } else {
          executing.current = false;
          setPhase("idle");
          setError("Tarayıcı önizlemesinde sistem işlemi çalıştırılmaz.");
        }
      }
    };
    update();
    const interval = window.setInterval(update, 200);
    return () => window.clearInterval(interval);
  }, [action, phase, target]);

  const begin = () => {
    setError("");
    const durationSeconds = hours * 3600 + minutes * 60 + seconds;
    const nextTarget = mode === "duration" ? Date.now() + durationSeconds * 1000 : targetForClock(clock);
    const total = (nextTarget - Date.now()) / 1000;
    if (total <= 0) {
      setError("Lütfen sıfırdan büyük bir süre seçin.");
      return;
    }
    executing.current = false;
    setTarget(nextTarget);
    setInitialSeconds(total);
    setRemaining(total);
    setPhase(total <= 10 ? "warning" : "running");
  };

  const cancel = () => {
    executing.current = false;
    setTarget(null);
    setRemaining(0);
    setPhase("idle");
    setError("");
  };

  const toggleCompact = async () => {
    const next = !compact;
    setCompact(next);
    if (!isTauri()) return;
    const window = getCurrentWindow();
    await window.setAlwaysOnTop(next);
    await window.setSize(next ? new LogicalSize(360, 220) : new LogicalSize(480, 760));
    await window.center();
  };

  if (compact) {
    return (
      <main className="app-shell compact-shell">
        <TitleBar />
        <section className="compact-content">
          <div className="compact-status">
            <span className={`status-pulse ${phase === "idle" ? "muted" : ""}`} />
            <div>
              <small>{phase === "idle" ? "ZAMANLAYICI HAZIR" : selected.title.toLocaleUpperCase("tr-TR")}</small>
              <strong>{phase === "idle" ? "00:00:00" : `${displayHours}:${displayMinutes}:${displaySeconds}`}</strong>
            </div>
          </div>
          <div className="compact-actions">
            {phase !== "idle" && (
              <button type="button" onClick={cancel} aria-label="İptal"><X size={18} /></button>
            )}
            <button type="button" onClick={toggleCompact} aria-label="Tam görünüm"><Maximize2 size={18} /></button>
          </div>
        </section>
      </main>
    );
  }

  return (
    <main className="app-shell">
      <TitleBar />
      <div className="ambient ambient-one" />
      <div className="ambient ambient-two" />

      {phase === "idle" ? (
        <section className="main-content">
          <div className="hero-copy">
            <div>
              <span className="eyebrow"><span /> GÜÇ ZAMANLAYICI</span>
              <h1>Ne yapmak<br />istiyorsunuz?</h1>
            </div>
            <button className="widget-toggle" type="button" onClick={toggleCompact} title="Widget modu">
              <Minimize2 size={17} />
            </button>
          </div>

          <div className="action-list">
            <ActionCard icon={Power} title="Bilgisayarı kapat" description="Tüm uygulamaları güvenle sonlandır" tone="cyan" active={action === "shutdown"} onClick={() => setAction("shutdown")} />
            <ActionCard icon={RefreshCw} title="Yeniden başlat" description="Sistemi temiz biçimde yeniden yükle" tone="violet" active={action === "restart"} onClick={() => setAction("restart")} />
            <ActionCard icon={Moon} title="Uykuya geçir" description="Oturumu koru, enerji tüketimini azalt" tone="amber" active={action === "sleep"} onClick={() => setAction("sleep")} />
          </div>

          <section className="schedule-panel">
            <div className="segmented-control">
              <button type="button" className={mode === "duration" ? "active" : ""} onClick={() => setMode("duration")}><TimerReset size={15} /> Geri sayım</button>
              <button type="button" className={mode === "clock" ? "active" : ""} onClick={() => setMode("clock")}><Clock3 size={15} /> Belirli saat</button>
            </div>

            {mode === "duration" ? (
              <div className="duration-row">
                <DurationInput label="SAAT" value={hours} max={99} onChange={setHours} />
                <span className="time-divider">:</span>
                <DurationInput label="DAKİKA" value={minutes} max={59} onChange={setMinutes} />
                <span className="time-divider">:</span>
                <DurationInput label="SANİYE" value={seconds} max={59} onChange={setSeconds} />
              </div>
            ) : (
              <div className="clock-picker">
                <span>ÇALIŞTIRILACAK SAAT</span>
                <input type="time" value={clock} onChange={(event) => setClock(event.target.value)} />
                <small>Saat geçmişse işlem yarın uygulanır.</small>
              </div>
            )}
          </section>

          {error && <div className="error-banner">{error}</div>}

          <button className="primary-action" type="button" onClick={begin}>
            <span className="primary-icon"><selected.icon size={20} /></span>
            <span><small>ZAMANLAYICIYI BAŞLAT</small><strong>{selected.title}</strong></span>
            <ArrowRight size={20} />
          </button>

          <div className="security-note"><ShieldCheck size={14} /><span>İşlem son 10 saniyeye kadar iptal edilebilir.</span></div>
        </section>
      ) : (
        <section className="running-view">
          <div className="running-top">
            <span className="live-badge"><i /> ZAMANLAYICI AKTİF</span>
            <button type="button" className="widget-toggle" onClick={toggleCompact}><Minimize2 size={17} /></button>
          </div>

          <div className="progress-ring">
            <svg viewBox="0 0 128 128" aria-hidden="true">
              <circle className="track" cx="64" cy="64" r="54" />
              <circle className="progress" cx="64" cy="64" r="54" style={{ strokeDasharray: circumference, strokeDashoffset: circumference * (1 - progress) }} />
            </svg>
            <span className="ring-icon"><selected.icon size={28} /></span>
          </div>

          <div className="countdown-copy">
            <span>{phase === "warning" ? "İŞLEM HAZIRLANIYOR" : selected.title.toLocaleUpperCase("tr-TR")}</span>
            <div className="large-countdown">
              <strong>{displayHours}</strong><i>:</i><strong>{displayMinutes}</strong><i>:</i><strong>{displaySeconds}</strong>
            </div>
            <small>{plannedLabel} tarihinde uygulanacak</small>
          </div>

          {phase === "warning" && (
            <div className="warning-card">
              <span><ShieldCheck size={18} /></span>
              <div><strong>Son kontrol</strong><small>İşlem birkaç saniye içinde başlayacak.</small></div>
            </div>
          )}

          <button className="cancel-action" type="button" onClick={cancel}><X size={17} /> Zamanlayıcıyı iptal et</button>
          <div className="running-foot"><Check size={13} /> Sistem işlemi güvenli biçimde planlandı</div>
        </section>
      )}
    </main>
  );
}

export default App;
