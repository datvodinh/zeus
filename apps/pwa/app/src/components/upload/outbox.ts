import { type Client, type Item, RequestError } from "@app/client";
import { useSyncExternalStore } from "react";
import { refs } from "./send.ts";
import { type Uploads, uploads } from "./uploads.ts";

type PostState = "waits" | "sending" | "failed" | "sent";

export interface Post {
  id: string;
  project: string;
  text: string;
  files: string[];
  replyTo: string;
  after: string;
  atMs: number;
  state: PostState;
  why: string;
  accepted: string;
}

const PAUSES = [1000, 2000];
const LINGERS = 8000;

const newId = () => `m-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;

const sleep = (ms: number) =>
  new Promise<void>((done) => {
    setTimeout(done, ms);
  });

const opened = (c: Client) =>
  new Promise<void>((done) => {
    if (c.connection === "open") return done();
    const off = c.onConnection((now) => {
      if (now !== "open") return;
      off();
      done();
    });
  });

export class Outbox {
  posts: Post[] = [];
  private names = new Map<string, string>();
  private pumps = new Set<string>();
  private listeners = new Set<() => void>();

  constructor(
    private u: Uploads,
    private pause: (ms: number) => Promise<void> = sleep,
  ) {}

  subscribe = (f: () => void) => {
    this.listeners.add(f);
    return () => {
      this.listeners.delete(f);
    };
  };

  private put(posts: Post[]) {
    this.posts = posts;
    for (const f of this.listeners) f();
  }

  private set(id: string, next: Partial<Post>) {
    this.put(this.posts.map((p) => (p.id === id ? { ...p, ...next } : p)));
  }

  send(c: Client, project: string, text: string, { replyTo = "", after = "" } = {}) {
    const failed = this.u.tray(project).find((it) => it.state === "failed");
    if (failed) throw new Error(failed.error || "Upload failed");
    const files = this.u.take(project);
    const state = "waits" as const;
    const post = {
      id: newId(),
      project,
      text,
      files,
      replyTo,
      after,
      atMs: Date.now(),
      state,
      why: "",
      accepted: "",
    };
    this.put([...this.posts, post]);
    void this.pump(c, project);
  }

  retry(c: Client, id: string) {
    const p = this.posts.find((x) => x.id === id);
    if (p?.state !== "failed") return;
    for (const it of this.u.of(p.files)) if (it.state === "failed") this.u.retry(it.id);
    this.set(id, { state: "waits", why: "" });
    void this.pump(c, p.project);
  }

  take(id: string): string {
    const p = this.posts.find((x) => x.id === id);
    if (!p) return "";
    this.u.giveBack(p.files);
    this.put(this.posts.filter((x) => x.id !== id));
    return p.text;
  }

  drop(id: string) {
    const p = this.posts.find((x) => x.id === id);
    if (!p) return;
    this.put(this.posts.filter((x) => x.id !== id));
    this.u.release(p.files);
  }

  keyOf = (message: string) => this.names.get(message) ?? message;

  pair(items: Item[], posts: Post[]): Map<string, string> {
    const found = new Map<string, string>();
    for (const p of posts) {
      if (p.state !== "sending" && p.state !== "sent") continue;
      const from = p.after ? items.findIndex((it) => it.id === p.after) + 1 : 0;
      const real = items
        .slice(from)
        .find((it) =>
          p.accepted
            ? it.id === p.accepted
            : it.type === "message" &&
              it.author === "human" &&
              it.text === p.text &&
              !this.names.has(it.id) &&
              !found.has(it.id),
        );
      if (real) found.set(real.id, p.id);
    }
    return found;
  }

  /** The posts a feed still draws by themselves: their message is not there yet. */
  late(items: Item[], posts: Post[]): Post[] {
    const landed = new Set(this.pair(items, posts).values());
    return posts.filter((p) => !landed.has(p.id));
  }

  arrived(found: Map<string, string>) {
    if (!found.size) return;
    for (const [message, post] of found) this.names.set(message, post);
    const gone = new Set(found.values());
    const sent = this.posts.filter((p) => gone.has(p.id));
    this.put(this.posts.filter((p) => !gone.has(p.id)));
    for (const p of sent) this.u.release(p.files);
  }

  private async pump(c: Client, project: string) {
    if (this.pumps.has(project)) return;
    this.pumps.add(project);
    await this.next(c, project);
    this.pumps.delete(project);
  }

  private async next(c: Client, project: string): Promise<void> {
    const p = this.posts.find((x) => x.project === project && x.state === "waits");
    if (!p) return;
    await this.deliver(c, p);
    return this.next(c, project);
  }

  private async deliver(c: Client, p: Post, tries = 0): Promise<void> {
    const here = () => this.posts.some((x) => x.id === p.id);
    if (!here()) return;
    await opened(c);
    const why = await this.u.settled(p.files);
    if (!here()) return;
    if (why) return this.set(p.id, { state: "failed", why });
    this.set(p.id, { state: "sending" });
    try {
      const attachments = refs(this.u, p.files);
      const { id } = await c.call(
        "chatSend",
        {
          project: p.project,
          text: p.text,
          clientId: p.id,
          ...(attachments.length > 0 && { attachments }),
          ...(p.replyTo && { replyTo: p.replyTo }),
        },
        "accepted",
      );
      this.set(p.id, { state: "sent", accepted: id });
      setTimeout(() => this.arrived(new Map([[id, p.id]])), LINGERS);
      return;
    } catch (e) {
      const wait = e instanceof RequestError && e.code === "unavailable" ? PAUSES[tries] : undefined;
      if (!wait) return this.set(p.id, { state: "failed", why: (e as Error).message });
      this.set(p.id, { state: "waits" });
      await this.pause(wait);
    }
    return this.deliver(c, p, tries + 1);
  }
}

export const outbox = new Outbox(uploads);

export function usePosts(project: string, box: Outbox = outbox): Post[] {
  const all = useSyncExternalStore(box.subscribe, () => box.posts);
  return all.filter((p) => p.project === project);
}
