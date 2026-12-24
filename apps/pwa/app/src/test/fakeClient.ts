// The client boundary, faked: views a test sets, requests it answers, and a record of what the screen sent.
import {
  type ArtifactBodyVm,
  type ArtifactCommentsVm,
  type ArtifactVm,
  type ChatView,
  type Client,
  type Connection,
  type FleetView,
  type InboxView,
  type PullVm,
  RequestError,
  type ScreenFrame,
  STEPS_PAGE,
  type StepsView,
  type ThreadView,
} from "@app/client";
import { type Response, ResponseSchema } from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { bodyVm } from "./kindsKit.ts";
import { chatView, fleetView, inboxView, stepsView, threadView } from "./vm.ts";

/** What a faked request answers with: one case of the Response's result. */
export type Reply = NonNullable<MessageInitShape<typeof ResponseSchema>["result"]>;
// oxlint-disable-next-line typescript/no-explicit-any -- a handler reads the params of its own request kind
type Handler = (value: any) => Reply | undefined | Promise<Reply | undefined>;

export interface Sent {
  kind: string;
  // oxlint-disable-next-line typescript/no-explicit-any -- tests assert on the fields they sent
  value: any;
}

export class FakeClient {
  connection: Connection = "open";
  /** Every request the screen sent, in order. */
  sent: Sent[] = [];
  /** Streams currently watched, with their watcher counts. */
  watched = new Map<string, number>();
  chats = new Map<string, ChatView>();
  threads = new Map<string, ThreadView>();
  pulls = new Map<string, PullVm[]>();
  steps = new Map<string, StepsView>();
  inbox: InboxView = inboxView();
  fleet: FleetView = fleetView();
  /** What the core reads from an entry, by the entry's text. */
  bodies = new Map<string, ArtifactBodyVm>();
  /** An artifact's comments, by project/name. */
  comments = new Map<string, ArtifactCommentsVm>();
  closed = false;

  private handlers = new Map<string, Handler>();
  private listeners = new Set<(stream: string) => void>();
  private revs = new Map<string, number>();
  private connListeners = new Set<(c: Connection) => void>();
  private modelListeners = new Set<(harness: string) => void>();
  private removedListeners = new Set<(project: string) => void>();
  private frameListeners = new Map<string, Set<(f: ScreenFrame) => void>>();
  private deskListeners = new Map<string, Set<{ thumb: boolean; f: (f: ScreenFrame) => void }>>();
  private seq = 0;

  readonly core = {
    chat: (project: string): ChatView => this.chats.get(project) ?? chatView({ project }),
    thread: (id: string): ThreadView => this.threads.get(id) ?? threadView(),
    steps: (id: string): StepsView => this.steps.get(id) ?? stepsView({ thread: id }),
    threads: (project: string) => this.core.chat(project).threads,
    pulls: (project: string): PullVm[] => this.pulls.get(project) ?? this.core.chat(project).pulls,
    artifacts: (project: string): ArtifactVm[] => this.core.chat(project).artifacts,
    artifact: (project: string, name: string): ArtifactVm | null =>
      this.core.chat(project).artifacts.find((a) => a.name === name) ?? null,
    artifactBody: (kind: string, _entry: string, text: string): ArtifactBodyVm =>
      this.bodies.get(text) ?? bodyVm({ kind, error: "This test set no body for the entry." }),
    artifactComments: (project: string, name: string, _present: string[]): ArtifactCommentsVm =>
      this.comments.get(`${project}/${name}`) ?? { comments: [], pins: [] },
    inbox: (): InboxView => this.inbox,
    fleet: (): FleetView => this.fleet,
    cursors: (): { stream: string; sinceSeq: string }[] => [],
  };

  /** Answers every request of this kind. */
  on(kind: string, handler: Handler): this {
    this.handlers.set(kind, handler);
    return this;
  }

  /** Refuses every request of this kind, as the broker would. */
  fail(kind: string, code: string, message: string, reason = ""): this {
    return this.on(kind, () => {
      throw new RequestError(code, message, reason);
    });
  }

  /** The requests of one kind the screen sent. */
  sentOf(kind: string): Sent["value"][] {
    return this.sent.filter((s) => s.kind === kind).map((s) => s.value);
  }

  async request(kind: string, value: unknown): Promise<Response> {
    this.sent.push({ kind, value });
    const result = (await this.handlers.get(kind)?.(value)) ?? { case: "done", value: {} };
    return create(ResponseSchema, { id: `q${++this.seq}`, ok: true, result });
  }

  async call(kind: string, value: unknown, result: string): Promise<unknown> {
    const r = await this.request(kind, value);
    if (r.result.case !== result)
      throw new RequestError("internal", `Expected ${result}, got ${r.result.case}`);
    return r.result.value;
  }

  /** Sends `thread.steps` for the next page; a test's handler sets what the steps view becomes. */
  async pageSteps(thread: string): Promise<void> {
    await this.request("threadSteps", { thread, after: this.core.steps(thread).after, limit: STEPS_PAGE });
    this.emit(`thread:${thread}`);
  }

  watch(streams: string[]): () => void {
    for (const s of streams) this.watched.set(s, (this.watched.get(s) ?? 0) + 1);
    return () => {
      for (const s of streams) {
        const n = (this.watched.get(s) ?? 1) - 1;
        if (n <= 0) this.watched.delete(s);
        else this.watched.set(s, n);
      }
    };
  }

  onChange(f: (stream: string) => void): () => void {
    this.listeners.add(f);
    return () => this.listeners.delete(f);
  }

  /** Tells the screens a stream's view changed, as a folded event would. */
  emit(stream: string): void {
    this.revs.set(stream, this.rev(stream) + 1);
    for (const f of this.listeners) f(stream);
  }

  rev(stream: string): number {
    return this.revs.get(stream) ?? 0;
  }

  onRemoved(f: (project: string) => void): () => void {
    this.removedListeners.add(f);
    return () => this.removedListeners.delete(f);
  }

  /** A project was deleted, as project.removed tells every app. */
  emitRemoved(project: string): void {
    for (const f of this.removedListeners) f(project);
  }

  onConnection(f: (c: Connection) => void): () => void {
    this.connListeners.add(f);
    return () => this.connListeners.delete(f);
  }

  setConnection(c: Connection): void {
    this.connection = c;
    for (const f of this.connListeners) f(c);
  }

  onModels(f: (harness: string) => void): () => void {
    this.modelListeners.add(f);
    return () => this.modelListeners.delete(f);
  }

  emitModels(harness: string): void {
    for (const f of this.modelListeners) f(harness);
  }

  watchScreen(run: string, f: (fr: ScreenFrame) => void): () => void {
    let set = this.frameListeners.get(run);
    if (!set) {
      set = new Set();
      this.frameListeners.set(run, set);
    }
    set.add(f);
    const listeners = set;
    return () => {
      listeners.delete(f);
      if (listeners.size === 0) this.frameListeners.delete(run);
    };
  }

  /** The runs whose screen is being watched. */
  screens(): string[] {
    return [...this.frameListeners.keys()];
  }

  pushFrame(frame: ScreenFrame): void {
    for (const f of this.frameListeners.get(frame.run) ?? []) f(frame);
  }

  watchDesktop(desktop: string, opts: { thumb?: boolean }, f: (fr: ScreenFrame) => void): () => void {
    let set = this.deskListeners.get(desktop);
    if (!set) {
      set = new Set();
      this.deskListeners.set(desktop, set);
    }
    const w = { thumb: !!opts.thumb, f };
    set.add(w);
    const listeners = set;
    return () => {
      listeners.delete(w);
      if (listeners.size === 0) this.deskListeners.delete(desktop);
    };
  }

  /** The desktops being watched, each as "id thumb" or "id full", one per view. */
  desktops(): string[] {
    return [...this.deskListeners].flatMap(([d, ws]) =>
      [...ws].map((w) => `${d} ${w.thumb ? "thumb" : "full"}`),
    );
  }

  pushDesktop(desktop: string, frame: ScreenFrame): void {
    for (const w of this.deskListeners.get(desktop) ?? []) w.f(frame);
  }

  close(): void {
    this.closed = true;
  }

  /** The fake, typed as the client the app's context holds. */
  asClient(): Client {
    return this as unknown as Client;
  }
}
