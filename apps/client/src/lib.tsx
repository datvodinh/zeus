// App plumbing: the client context, a small history router, view hooks and formatting.
import type { Client, ScreenFrame } from "@app/client";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";

// ---------- client ----------

export const ClientContext = createContext<Client | null>(null);

export function useClient(): Client {
  const c = useContext(ClientContext);
  if (!c) throw new Error("no client");
  return c;
}

/** Re-renders when any of the streams changes; returns the view built by `read`. */
export function useView<T>(streams: string[], read: (c: Client) => T): T {
  const c = useClient();
  const key = streams.join("|");
  // biome-ignore lint/correctness/useExhaustiveDependencies: key stands for streams
  useEffect(() => c.watch(streams), [c, key]);
  const [, bump] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: key stands for streams
  useEffect(() => {
    const set = new Set(streams);
    let raf = 0;
    const off = c.onChange((s) => {
      if (!set.has(s) || raf) return;
      // Coalesce bursts (replays, token streams) into one render per frame.
      raf = requestAnimationFrame(() => {
        raf = 0;
        bump((n) => n + 1);
      });
    });
    return () => {
      off();
      if (raf) cancelAnimationFrame(raf);
    };
  }, [c, key]);
  return read(c);
}

/** Loads a request result and reloads it when `deps` change or reload() is called. */
export function useLoad<T>(
  load: (c: Client) => Promise<T>,
  deps: unknown[],
): { data: T | undefined; error: string; reload: () => void } {
  const c = useClient();
  const [data, setData] = useState<T>();
  const [error, setError] = useState("");
  const [n, setN] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: caller passes deps
  useEffect(() => {
    let live = true;
    load(c)
      .then((d) => live && (setData(d), setError("")))
      .catch((e: Error) => live && setError(e.message));
    return () => {
      live = false;
    };
  }, [c, n, ...deps]);
  return { data, error, reload: useCallback(() => setN((x) => x + 1), []) };
}

/** Latest frame of a run's live screen while mounted. */
// The last picture of each run, so a screen that stops (between turns, process closed) keeps its frame.
const lastFrames = new Map<string, ScreenFrame>();

export function useScreen(run: string | undefined, on = true): ScreenFrame | null {
  const c = useClient();
  const [f, setF] = useState<ScreenFrame | null>(null);
  useEffect(() => {
    setF(null);
    if (!run || !on) return;
    return c.watchScreen(run, (fr) => {
      if (fr?.url) lastFrames.set(run, fr);
      setF(fr);
    });
  }, [c, run, on]);
  if (!f && run) {
    const last = lastFrames.get(run);
    if (last?.url) return { ...last, video: undefined };
  }
  return f;
}

export function useConnection() {
  const c = useClient();
  return useSyncExternalStore(
    (f) => c.onConnection(f),
    () => c.connection,
  );
}

// ---------- router ----------

const routeListeners = new Set<() => void>();
window.addEventListener("popstate", () => {
  for (const f of routeListeners) f();
});

export function navigate(to: string, replace = false) {
  if (to === location.pathname + location.search) return;
  if (replace) history.replaceState(null, "", to);
  else history.pushState(null, "", to);
  for (const f of routeListeners) f();
}

export function usePath(): string {
  return useSyncExternalStore(
    (f) => {
      routeListeners.add(f);
      return () => routeListeners.delete(f);
    },
    () => location.pathname,
  );
}

/** Matches "/p/:project/threads" style patterns. */
export function match(pattern: string, path: string): Record<string, string> | null {
  const a = pattern.split("/").filter(Boolean);
  const b = path.split("/").filter(Boolean);
  if (a.length !== b.length) return null;
  const out: Record<string, string> = {};
  for (let i = 0; i < a.length; i++) {
    const p = a[i] as string;
    const v = b[i] as string;
    if (p.startsWith(":")) out[p.slice(1)] = decodeURIComponent(v);
    else if (p !== v) return null;
  }
  return out;
}

export function useWide(): boolean {
  const mq = useMemo(() => matchMedia("(min-width: 700px)"), []);
  return useSyncExternalStore(
    (f) => {
      mq.addEventListener("change", f);
      return () => mq.removeEventListener("change", f);
    },
    () => mq.matches,
  );
}

// ---------- toasts ----------

type ToastT = { text: string; action?: string; onAction?: () => void; id: number };
const toastListeners = new Set<(t: ToastT | null) => void>();
let toastSeq = 0;
export function toast(text: string, action?: string, onAction?: () => void) {
  const t = { text, action, onAction, id: ++toastSeq };
  for (const f of toastListeners) f(t);
}
export function useToast(): ToastT | null {
  const [t, setT] = useState<ToastT | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => {
    const f = (x: ToastT | null) => {
      setT(x);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setT(null), 4000);
    };
    toastListeners.add(f);
    return () => {
      toastListeners.delete(f);
    };
  }, []);
  return t;
}

// ---------- formatting ----------

export function useNow(everyMs = 30000): number {
  const [n, setN] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setN(Date.now()), everyMs);
    return () => clearInterval(t);
  }, [everyMs]);
  return n;
}

export function clock(ms: number): string {
  if (!ms) return "";
  return new Date(ms).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

export function age(ms: number, now = Date.now()): string {
  const s = Math.max(0, Math.round((now - ms) / 1000));
  if (s < 60) return "now";
  const m = Math.round(s / 60);
  if (m < 60) return `${m}m`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h}h`;
  return `${Math.round(h / 24)}d`;
}

export function dayTime(ms: number, now = Date.now()): string {
  if (!ms) return "";
  const d = new Date(ms);
  const t = clock(ms);
  const today = new Date(now);
  const sameDay = d.toDateString() === today.toDateString();
  const tomorrow = new Date(now + 86400000).toDateString() === d.toDateString();
  const yesterday = new Date(now - 86400000).toDateString() === d.toDateString();
  if (sameDay) return d.getHours() >= 18 ? `Tonight ${t}` : `Today, ${t}`;
  if (tomorrow) return `Tomorrow ${t}`;
  if (yesterday) return `Yesterday, ${t}`;
  return `${d.toLocaleDateString([], { month: "short", day: "numeric" })}, ${t}`;
}

export function minutesLeft(ms: number, now = Date.now()): string {
  const m = Math.max(0, Math.round((ms - now) / 60000));
  return m >= 60 ? `${Math.round(m / 60)} h left` : `${m} min left`;
}

export const envWord: Record<string, string> = { dev: "Dev", staging: "Staging", prod: "Prod" };
export const envLong: Record<string, string> = { dev: "Development", staging: "Staging", prod: "Production" };

export const harnessName: Record<string, string> = {
  "claude-code": "Claude Code",
  codex: "Codex",
  opencode: "OpenCode",
  "computer-use": "Computer Use",
  "gemini-cli": "Gemini CLI",
  "grok-build": "Grok Build",
  script: "Script",
};

export function modelName(m: string): string {
  const map: Record<string, string> = {
    opus: "Claude Opus 5",
    sonnet: "Claude Sonnet 5",
    haiku: "Claude Haiku 5",
    "claude-opus-5": "Claude Opus 5",
    "claude-sonnet-5": "Claude Sonnet 5",
  };
  return map[m] ?? m;
}

/** Models a thread may switch to: same provider only. */
export const modelsByProvider: Record<string, string[]> = {
  anthropic: ["opus", "sonnet", "haiku"],
  openai: ["gpt-5", "gpt-5-mini", "gpt-5-codex"],
  google: ["gemini-3.1-pro-preview", "gemini-3.8-flash", "gemini-3.5-flash-lite"],
  xai: ["grok-4.6", "grok-4.5"],
};

export function initials(name: string): string {
  const p = name.trim().split(/\s+/);
  return ((p[0]?.[0] ?? "") + (p[1]?.[0] ?? p[0]?.[1] ?? "")).toUpperCase();
}
