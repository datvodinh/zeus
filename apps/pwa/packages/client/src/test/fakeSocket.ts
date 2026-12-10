// A WebSocket the test drives: it opens, delivers frames and closes when told, and keeps what the client sent.
type Listener = (e: { data?: string; code?: number }) => void;

export interface SentRequest {
  id: string;
  idem?: string;
  [kind: string]: unknown;
}

export class FakeSocket {
  static readonly OPEN = 1;
  static all: FakeSocket[] = [];

  readyState = 0;
  sent: string[] = [];
  private listeners = new Map<string, Listener[]>();

  constructor(public url: string) {
    FakeSocket.all.push(this);
  }

  static last(): FakeSocket {
    const s = FakeSocket.all.at(-1);
    if (!s) throw new Error("no socket was opened");
    return s;
  }

  addEventListener(type: string, f: Listener): void {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), f]);
  }

  send(text: string): void {
    this.sent.push(text);
  }

  /** The client closing its own socket. */
  close(): void {
    this.drop(1000);
  }

  private fire(type: string, e: { data?: string; code?: number }): void {
    for (const f of this.listeners.get(type) ?? []) f(e);
  }

  /** The server accepting the connection. */
  open(): void {
    this.readyState = FakeSocket.OPEN;
    this.fire("open", {});
  }

  /** The connection ending with a close code. */
  drop(code: number): void {
    this.readyState = 3;
    this.fire("close", { code });
  }

  /** Raw text arriving from the server. */
  text(data: string): void {
    this.fire("message", { data });
  }

  frame(frame: unknown): void {
    this.text(JSON.stringify(frame));
  }

  /** An ok response carrying one result case, e.g. reply("q1", { done: {} }). */
  reply(id: string, result: Record<string, unknown> = { done: {} }): void {
    this.frame({ res: { id, ok: true, ...result } });
  }

  refuse(id: string, error?: { code?: string; message?: string; reason?: string }): void {
    this.frame({ res: { id, ok: false, error } });
  }

  event(event: Record<string, unknown>): void {
    this.frame({ event });
  }

  /** The requests the client put on the wire, as protojson. */
  requests(): SentRequest[] {
    return this.sent.map((t) => (JSON.parse(t) as { req: SentRequest }).req);
  }

  /** The requests of one kind, with their params. */
  of(kind: string): SentRequest[] {
    return this.requests().filter((r) => kind in r);
  }
}
