// The socket owner: one WebSocket to /v1/ws, requests with ids, refcounted stream subscriptions, reconnect with
// backoff and replay from the core's cursors. Every stream event goes through client-core; screens read views.

import { type Request, RequestSchema, type Response, ResponseSchema, StepsSchema } from "@app/protocol";
import { create, fromJson, type MessageInitShape, toJson, toJsonString } from "@bufbuild/protobuf";
import { Core, loadCore } from "./core.ts";
import { type RemoteCodec, type RemoteState, RemoteView } from "./remote/view.ts";
import { type ScreenFrame, Screens } from "./screens.ts";
import { STEPS_PAGE } from "./types.ts";

type Params = MessageInitShape<typeof RequestSchema>["params"];
type ParamsCase = NonNullable<Exclude<Params, undefined>>["case"];
type ParamsOf<C extends ParamsCase> = Extract<NonNullable<Params>, { case: C }>["value"];
type Result = Response["result"];
type ResultCase = NonNullable<Result["case"]>;
type ResultOf<C extends ResultCase> = Extract<Result, { case: C }>["value"];

/** A failed request, with the broker's error code and, for refusals the apps word themselves, its reason. */
export class RequestError extends Error {
  constructor(
    public code: string,
    message: string,
    public reason = "",
  ) {
    super(message);
  }
}

export type { ScreenFrame } from "./screens.ts";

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
  private revs = new Map<string, number>();
  private connListeners = new Set<(c: Connection) => void>();
  private modelListeners = new Set<(harness: string) => void>();
  private removedListeners = new Set<(project: string) => void>();
  /** Streams whose replay reached the head: what comes on them after is news. */
  private live = new Set<string>();
  private screens = new Screens((w) => this.request("screenWatch", w));
  private remotes: Promise<unknown> = Promise.resolve();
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
      this.screens.resume();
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
        else
          p.reject(
            new RequestError(
              r.error?.code ?? "internal",
              r.error?.message ?? "Request failed",
              r.error?.reason,
            ),
          );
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
      // A deleted project: the core let go of it, and the app closes what it showed of it.
      const gone = (ev.streamEvent as { projectRemoved?: { id?: string } }).projectRemoved?.id;
      if (changed && gone && this.live.has(changed)) {
        this.emit("inbox");
        for (const fn of this.removedListeners) fn(gone);
      }
    } else if (ev.screenFrame) this.screens.frame(ev.screenFrame);
  }

  private emit(stream: string) {
    this.revs.set(stream, this.rev(stream) + 1);
    for (const f of this.listeners) f(stream);
  }

  rev(stream: string): number {
    return this.revs.get(stream) ?? 0;
  }

  /** Called with the harness whenever its model list changed (models.updated on the fleet stream). */
  onModels(f: (harness: string) => void): () => void {
    this.modelListeners.add(f);
    return () => this.modelListeners.delete(f);
  }

  /** Called with the project's id when a project was deleted (project.removed), once per project. */
  onRemoved(f: (project: string) => void): () => void {
    this.removedListeners.add(f);
    return () => this.removedListeners.delete(f);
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
        const open = this.connection === "open";
        reject(
          new RequestError(
            "unavailable",
            open ? "The server didn't answer in 30 seconds" : "Not connected to the server",
          ),
        );
      }, 30000);
      this.pending.set(req.id, { resolve, reject, timer });
      if (this.ws && this.ws.readyState === WebSocket.OPEN) this.ws.send(text);
      else this.queue.push(text);
    });
  }

  /** Sends one request and resolves with its result value. */
  async request<C extends ParamsCase>(kind: C, value: ParamsOf<C>): Promise<Response> {
    const id = `q${++this.seq}`;
    const req = create(RequestSchema, { id, params: { case: kind, value } as never });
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

  /** Pages the next `thread.steps` of a thread into the core; the thread's stream then counts as changed. */
  async pageSteps(thread: string): Promise<void> {
    const { after } = this.core.steps(thread);
    const page = await this.call("threadSteps", { thread, after, limit: STEPS_PAGE }, "steps");
    this.core.addSteps(thread, toJsonString(StepsSchema, page));
    this.emit(`thread:${thread}`);
  }

  private resubscribe(streams: string[]) {
    if (streams.length === 0) return;
    const cur = new Map(this.core.cursors().map((c) => [c.stream, c.sinceSeq]));
    const cursors = streams.map((s) => ({ stream: s, sinceSeq: BigInt(cur.get(s) ?? "0") }));
    void this.request("subscribe", { streams: cursors })
      .then(() => {
        for (const s of streams) {
          this.core.markLoaded(s);
          this.live.add(s);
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

  /** Live screen frames for a run while the callback is registered. */
  watchScreen(run: string, f: (fr: ScreenFrame) => void): () => void {
    return this.screens.watch(`run:${run}`, false, f);
  }

  /** A desktop's pictures while the callback is registered: thumbnails for a tile, or the full view. One watch per
   * desktop on the wire, whatever the number of views. */
  watchDesktop(desktop: string, opts: { thumb?: boolean }, f: (fr: ScreenFrame) => void): () => void {
    return this.screens.watch(desktop, !!opts.thumb, f);
  }

  /** Opens a computer's remote desktop as video, until the view is closed. */
  openRemote(machine: string, changed: (s: RemoteState) => void, codec?: RemoteCodec): RemoteView {
    const inTurn = <T>(job: () => Promise<T>): Promise<T> => {
      const run = this.remotes.then(job);
      this.remotes = run.catch(() => {});
      return run;
    };
    return new RemoteView(
      {
        call: (kind, value, result) => this.call(kind, value, result),
        request: (kind, value) => this.request(kind, value),
        online: () => this.connection === "open",
        onConnection: (f) => this.onConnection(f),
        inTurn,
      },
      machine,
      changed,
      codec,
    );
  }
}
