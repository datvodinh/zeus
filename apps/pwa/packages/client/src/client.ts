// The socket owner: one WebSocket to /v1/ws, requests with ids, refcounted stream subscriptions, reconnect with
// backoff and replay from the core's cursors. Every stream event goes through client-core; screens read views.

import { type Request, RequestSchema, type Response, ResponseSchema } from "@app/protocol";
import { create, fromJson, type MessageInitShape, toJson } from "@bufbuild/protobuf";
import type { RemoteTrack, Room } from "livekit-client";
import { Core, loadCore } from "./core.ts";

type Params = MessageInitShape<typeof RequestSchema>["params"];
type ParamsCase = NonNullable<Exclude<Params, undefined>>["case"];
type ParamsOf<C extends ParamsCase> = Extract<NonNullable<Params>, { case: C }>["value"];
type Result = Response["result"];
type ResultCase = NonNullable<Result["case"]>;
export type ResultOf<C extends ResultCase> = Extract<Result, { case: C }>["value"];

/** A failed request, with the broker's error code. */
export class RequestError extends Error {
  constructor(
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

export interface ScreenFrame {
  run: string;
  /** A JPEG frame over the socket; empty while video carries the screen. */
  url: string;
  width: number;
  height: number;
  frame: number;
  /** The screen as WebRTC video (LiveKit), when the broker has it. */
  video?: MediaStream;
}

export type Connection = "connecting" | "open" | "offline" | "signed_out";

interface Pending {
  resolve: (r: Response) => void;
  reject: (e: Error) => void;
  timer: ReturnType<typeof setTimeout>;
}

export class Client {
  readonly core = new Core();
  private ws: WebSocket | null = null;
  private seq = 0;
  private pending = new Map<string, Pending>();
  private queue: string[] = [];
  private wanted = new Map<string, number>();
  private listeners = new Set<(stream: string) => void>();
  private connListeners = new Set<(c: Connection) => void>();
  private frameListeners = new Map<string, Set<(f: ScreenFrame) => void>>();
  private modelListeners = new Set<(harness: string) => void>();
  private watching = new Map<string, number>();
  private live = new Map<string, { room: Room; frame?: ScreenFrame; timer: ReturnType<typeof setTimeout> }>();
  private retry = 0;
  private closed = false;
  connection: Connection = "connecting";

  private constructor(private url: string) {}

  /** Loads the core and opens the socket. */
  static async open(url = Client.defaultURL()): Promise<Client> {
    await loadCore();
    const c = new Client(url);
    c.connect();
    return c;
  }

  static defaultURL(): string {
    const l = globalThis.location;
    return `${l.protocol === "https:" ? "wss" : "ws"}://${l.host}/v1/ws`;
  }

  close(): void {
    this.closed = true;
    this.ws?.close();
  }

  private setConnection(c: Connection) {
    this.connection = c;
    for (const f of this.connListeners) f(c);
  }

  onConnection(f: (c: Connection) => void): () => void {
    this.connListeners.add(f);
    return () => this.connListeners.delete(f);
  }

  private connect() {
    if (this.closed) return;
    this.setConnection("connecting");
    const ws = new WebSocket(this.url);
    this.ws = ws;
    ws.addEventListener("open", () => {
      this.retry = 0;
      this.setConnection("open");
      const q = this.queue;
      this.queue = [];
      for (const m of q) ws.send(m);
      this.resubscribe([...this.wanted.keys()]);
      for (const run of this.watching.keys()) this.startWatch(run);
    });
    ws.addEventListener("message", (e) => this.onFrame(String(e.data)));
    ws.addEventListener("close", (e) => {
      this.ws = null;
      for (const [id, p] of this.pending) {
        clearTimeout(p.timer);
        p.reject(new RequestError("unavailable", "Lost the connection"));
        this.pending.delete(id);
      }
      if (this.closed) return;
      // 4401 or an HTTP 401 on upgrade both look like a quick close before open; check the session.
      if (e.code === 4401) {
        this.setConnection("signed_out");
        return;
      }
      this.setConnection("offline");
      const wait = Math.min(15000, 300 * 2 ** this.retry++) * (0.75 + Math.random() * 0.5);
      setTimeout(() => void this.reconnect(), wait);
    });
  }

  private async reconnect() {
    try {
      const res = await fetch("/v1/auth/state", { credentials: "same-origin" });
      const st = (await res.json()) as { signedIn: boolean };
      if (!st.signedIn) {
        this.setConnection("signed_out");
        return;
      }
    } catch {
      // Offline: keep trying.
    }
    this.connect();
  }

  private onFrame(data: string) {
    let f: { res?: unknown; event?: Record<string, unknown> };
    try {
      f = JSON.parse(data);
    } catch {
      return;
    }
    if (f.res) {
      const r = fromJson(ResponseSchema, f.res as never, { ignoreUnknownFields: true });
      const p = this.pending.get(r.id);
      if (p) {
        clearTimeout(p.timer);
        this.pending.delete(r.id);
        if (r.ok) p.resolve(r);
        else p.reject(new RequestError(r.error?.code ?? "internal", r.error?.message ?? "Request failed"));
      }
      return;
    }
    const ev = f.event;
    if (!ev) return;
    if (ev.streamEvent) {
      const se = ev.streamEvent as { kind?: string; modelsUpdated?: { harness?: string } };
      if (se.kind === "models.updated")
        for (const fn of this.modelListeners) fn(se.modelsUpdated?.harness ?? "");
      // The core keeps no project rows: the app reloads its list when one changed.
      if (se.kind === "project.changed") {
        this.emit("projects");
        return;
      }
      const changed = this.core.ingest(JSON.stringify(ev.streamEvent));
      if (changed) this.emit(changed);
    } else if (ev.screenFrame) {
      const sf = ev.screenFrame as {
        run: string;
        jpeg?: string;
        width?: number;
        height?: number;
        frame?: string;
      };
      const set = this.frameListeners.get(sf.run);
      if (set && sf.jpeg && !this.live.get(sf.run)?.frame) {
        const frame: ScreenFrame = {
          run: sf.run,
          url: `data:image/jpeg;base64,${sf.jpeg}`,
          width: sf.width ?? 0,
          height: sf.height ?? 0,
          frame: Number(sf.frame ?? 0),
        };
        for (const fn of set) fn(frame);
      }
    }
  }

  private emit(stream: string) {
    for (const f of this.listeners) f(stream);
  }

  /** Called with the harness whenever its model list changed (models.updated on the fleet stream). */
  onModels(f: (harness: string) => void): () => void {
    this.modelListeners.add(f);
    return () => this.modelListeners.delete(f);
  }

  /** Called with the stream name whenever a stream's view may have changed. */
  onChange(f: (stream: string) => void): () => void {
    this.listeners.add(f);
    return () => this.listeners.delete(f);
  }

  private send(req: Request): Promise<Response> {
    const text = JSON.stringify({ req: toJson(RequestSchema, req) });
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(req.id);
        reject(new RequestError("unavailable", "The broker didn't answer"));
      }, 30000);
      this.pending.set(req.id, { resolve, reject, timer });
      if (this.ws && this.ws.readyState === WebSocket.OPEN) this.ws.send(text);
      else this.queue.push(text);
    });
  }

  /** Sends one request and resolves with its result value. */
  async request<C extends ParamsCase>(kind: C, value: ParamsOf<C>, idem?: string): Promise<Response> {
    const id = `q${++this.seq}`;
    const req = create(RequestSchema, { id, idem: idem ?? "", params: { case: kind, value } as never });
    return this.send(req);
  }

  /** Like request, but returns the typed result of the expected case. */
  async call<C extends ParamsCase, R extends ResultCase>(
    kind: C,
    value: ParamsOf<C>,
    result: R,
  ): Promise<ResultOf<R>> {
    const r = await this.request(kind, value);
    if (r.result.case !== result)
      throw new RequestError("internal", `Expected ${result}, got ${r.result.case}`);
    return r.result.value as ResultOf<R>;
  }

  private resubscribe(streams: string[]) {
    if (streams.length === 0) return;
    const cur = new Map(this.core.cursors().map((c) => [c.stream, c.sinceSeq]));
    const cursors = streams.map((s) => ({ stream: s, sinceSeq: BigInt(cur.get(s) ?? "0") }));
    void this.request("subscribe", { streams: cursors, detail: "full" })
      .then(() => {
        for (const s of streams) {
          this.core.markLoaded(s);
          this.emit(s);
        }
      })
      .catch(() => {});
  }

  /** Keeps streams subscribed while any screen watches them. Returns the release function. */
  watch(streams: string[]): () => void {
    const fresh: string[] = [];
    for (const s of streams) {
      const n = this.wanted.get(s) ?? 0;
      this.wanted.set(s, n + 1);
      if (n === 0) fresh.push(s);
    }
    if (fresh.length && this.connection === "open") this.resubscribe(fresh);
    return () => {
      for (const s of streams) {
        const n = (this.wanted.get(s) ?? 1) - 1;
        if (n <= 0) {
          this.wanted.delete(s);
          // Keep the folded state (instant back navigation); stop the live feed after a grace period.
          setTimeout(() => {
            if (!this.wanted.has(s) && this.connection === "open")
              void this.request("unsubscribe", { streams: [s] }).catch(() => {});
          }, 30000);
        } else this.wanted.set(s, n);
      }
    };
  }

  /** Live screen frames (or video) for a run while the callback is registered. */
  watchScreen(run: string, f: (fr: ScreenFrame) => void): () => void {
    let set = this.frameListeners.get(run);
    if (!set) {
      set = new Set();
      this.frameListeners.set(run, set);
    }
    set.add(f);
    const shown = this.live.get(run)?.frame;
    if (shown) f(shown);
    const n = this.watching.get(run) ?? 0;
    this.watching.set(run, n + 1);
    if (n === 0 && !this.live.has(run)) this.startWatch(run);
    return () => {
      set.delete(f);
      const m = (this.watching.get(run) ?? 1) - 1;
      if (m <= 0) {
        this.watching.delete(run);
        this.frameListeners.delete(run);
        // Another view of the same screen often mounts right after this one unmounts: stop only if none did.
        setTimeout(() => {
          if (this.watching.has(run)) return;
          this.leaveLive(run);
          void this.request("screenWatch", { run, on: false }).catch(() => {});
        }, 1000);
      } else this.watching.set(run, m);
    };
  }

  private startWatch(run: string) {
    void this.request("screenWatch", { run, on: true })
      .then((r) => {
        if (r.result.case === "screenLive" && this.watching.has(run))
          return this.joinLive(run, r.result.value);
      })
      .catch(() => {});
  }

  /** Joins the run's LiveKit room; if no video arrives, asks for JPEG frames over the socket instead. */
  private async joinLive(run: string, live: { url: string; token: string }) {
    const { Room, RoomEvent, Track } = await import("livekit-client").catch(() => ({}) as never);
    // oxlint-disable-next-line typescript/no-unnecessary-condition -- undefined when the import failed
    if (!Room) {
      void this.request("screenWatch", { run, on: true, frames: true }).catch(() => {});
      return;
    }
    if (!this.watching.has(run)) return;
    this.leaveLive(run);
    const room = new Room({ adaptiveStream: false, dynacast: false });
    const fallback = () => {
      if (this.live.get(run)?.room !== room) return;
      this.leaveLive(run);
      if (this.watching.has(run))
        void this.request("screenWatch", { run, on: true, frames: true }).catch(() => {});
    };
    const entry: { room: Room; frame?: ScreenFrame; timer: ReturnType<typeof setTimeout> } = {
      room,
      timer: setTimeout(fallback, 10000),
    };
    this.live.set(run, entry);
    room.on(RoomEvent.TrackSubscribed, (track: RemoteTrack) => {
      if (track.kind !== Track.Kind.Video) return;
      clearTimeout(entry.timer);
      const s = track.mediaStreamTrack.getSettings();
      entry.frame = {
        run,
        url: "",
        width: s.width ?? 0,
        height: s.height ?? 0,
        frame: 0,
        video: new MediaStream([track.mediaStreamTrack]),
      };
      for (const fn of this.frameListeners.get(run) ?? []) fn(entry.frame);
    });
    room.on(RoomEvent.Disconnected, fallback);
    room.connect(live.url, live.token).catch(fallback);
  }

  private leaveLive(run: string) {
    const l = this.live.get(run);
    if (!l) return;
    this.live.delete(run);
    clearTimeout(l.timer);
    void l.room.disconnect();
  }
}
