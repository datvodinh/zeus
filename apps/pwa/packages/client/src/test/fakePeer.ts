// A peer connection the test drives: what the media process would send comes when the test says so.
type Listener = (e: unknown) => void;

class Target {
  private listeners = new Map<string, Listener[]>();
  addEventListener(type: string, f: Listener): void {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), f]);
  }
  fire(type: string, e: unknown = {}): void {
    for (const f of this.listeners.get(type) ?? []) f(e);
  }
}

export class FakeChannel extends Target {
  readyState = "open";
  bufferedAmount = 0;
  sent: Uint8Array[] = [];
  constructor(public label: string) {
    super();
  }
  send(data: Uint8Array): void {
    this.sent.push(data);
  }
}

export class FakePeer extends Target {
  static all: FakePeer[] = [];
  connectionState = "new";
  iceGatheringState = "complete";
  localDescription: { sdp: string } | null = null;
  offer = "";
  frames = 0;
  closed = false;
  moves = new FakeChannel("moves");
  input = new FakeChannel("input");

  constructor(public config: unknown) {
    super();
    FakePeer.all.push(this);
  }
  setRemoteDescription(d: { sdp: string }): Promise<void> {
    this.offer = d.sdp;
    return Promise.resolve();
  }
  createAnswer(): Promise<{ sdp: string }> {
    return Promise.resolve({ sdp: "answer" });
  }
  setLocalDescription(d: { sdp: string }): Promise<void> {
    this.localDescription = d;
    return Promise.resolve();
  }
  getStats(): Promise<Map<string, unknown>> {
    const video = { type: "inbound-rtp", kind: "video", framesDecoded: this.frames, framesPerSecond: 60 };
    return Promise.resolve(new Map([["v", video]]));
  }
  close(): void {
    this.closed = true;
  }
  /** The media process connecting: its tracks and its two channels. */
  connect(): void {
    this.fire("track", { streams: [{ id: "remote-desktop" }] });
    for (const channel of [this.moves, this.input]) this.fire("datachannel", { channel });
  }
}
