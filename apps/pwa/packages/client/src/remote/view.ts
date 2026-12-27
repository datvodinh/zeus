// One app's view of a computer's remote desktop: a peer connection to the media process, whose offer and answer go
// over the socket, its pictures and sound as one stream, and the data channels the driver's input goes on.
import { RemoteInputSchema } from "@app/protocol";
import { create, toBinary } from "@bufbuild/protobuf";
import { type Client, RequestError } from "../client.ts";
import { stepped } from "../stepped.ts";
import { RemoteControls, type RemoteEvent } from "./controls.ts";

export interface RemoteState {
  phase: "connecting" | "live" | "failed";
  /** Video and sound, from the moment the media process sends any. */
  stream: MediaStream | null;
  codec: string;
  fps: number;
  /** Live, and no new picture for a while: a Windows computer that locked sends none. */
  stalled: boolean;
  driving: boolean;
  /** HEVC was asked for and showed nothing, so this is H.264. */
  fellBack: boolean;
  /** Why it failed: media | helper | away | off | ports | browser; empty with only a message. */
  reason: string;
  message: string;
}

/** What the view needs of its client; `inTurn` runs the remote desktop's requests one after another, so an old
 * view's leave never lands after the next one's open. */
export type RemoteHost = Pick<Client, "call" | "request" | "onConnection"> & {
  online: () => boolean;
  inTurn: <T>(job: () => Promise<T>) => Promise<T>;
};

const FIRST_PICTURE_MS = 10_000;
const STALLED_MS = 5000;
const POLL_MS = 500;
const GATHER_MS = 2000;
/** Pointer moves waiting to go out beyond this are late already. */
const LATE_BYTES = 4096;
/** How often a session that another app starts again is followed before there is a picture. */
const FOLLOWS = 3;

const start: RemoteState = {
  phase: "connecting",
  stream: null,
  codec: "",
  fps: 0,
  stalled: false,
  driving: false,
  fellBack: false,
  reason: "",
  message: "",
};

export type RemoteCodec = "h264" | "hevc";

/** The video codecs this browser decodes, best first. */
export function remoteCodecs(): RemoteCodec[] {
  if (typeof RTCRtpReceiver === "undefined") return ["h264"];
  const known = RTCRtpReceiver.getCapabilities("video")?.codecs ?? [];
  return known.some((c) => c.mimeType.toLowerCase() === "video/h265") ? ["hevc", "h264"] : ["h264"];
}

/** Resolves when the peer has its addresses, or after a while: the answer goes in one piece. */
function gathered(pc: RTCPeerConnection): Promise<void> {
  return new Promise((done) => {
    if (pc.iceGatheringState === "complete") return done();
    const t = setTimeout(done, GATHER_MS);
    pc.addEventListener("icegatheringstatechange", () => {
      if (pc.iceGatheringState !== "complete") return;
      clearTimeout(t);
      done();
    });
  });
}

export class RemoteView {
  state: RemoteState = start;
  readonly controls = new RemoteControls((e, sure) => this.send(e, sure));
  private pc: RTCPeerConnection | null = null;
  private channels = new Map<string, RTCDataChannel>();
  /** Counts connections: what an older one still says is not heard. */
  private turn = 0;
  private closed = false;
  /** The codec the broker opened the session in. */
  private sent = "";
  private follows = 0;
  private limit: ReturnType<typeof setTimeout> | undefined;
  private poll: ReturnType<typeof setInterval> | undefined;
  private offConnection: () => void;

  constructor(
    private host: RemoteHost,
    private machine: string,
    private changed: (s: RemoteState) => void,
    private codec: RemoteCodec = "h264",
  ) {
    let lost = false;
    this.offConnection = host.onConnection((c) => {
      if (c === "offline") {
        // The broker took this app off the remote desktop with its socket.
        lost = true;
        this.hangUp();
        this.set(start);
      } else if (c === "open" && lost) {
        lost = false;
        this.open();
      }
    });
    this.open();
  }

  /** Wants `codec` from now on, and connects afresh to say so unless it had and got it. It is H.264 when the browser, the
   * computer or another app that watches lacks the other. */
  use(codec: RemoteCodec): void {
    if (codec === this.codec && codec === this.state.codec) return;
    this.codec = codec;
    this.open();
  }

  /** Connects, afresh when it was connected or had failed. */
  open(): void {
    this.follows = 0;
    this.connect();
  }

  /** Another app had the session started again before this one had a picture: joins the new one. */
  private follow(): void {
    if (this.follows++ < FOLLOWS) this.connect();
    else this.fail("ports", "");
  }

  private connect(): void {
    if (this.closed) return;
    this.hangUp();
    this.set(start);
    this.limit = setTimeout(() => {
      // Connected with nothing to show: the computer has no HEVC encoder, or this browser says it decodes what it cannot.
      if (this.pc?.connectionState !== "connected" || this.sent !== "hevc") return this.fail("ports", "");
      this.codec = "h264";
      this.open();
      this.set({ fellBack: true });
    }, FIRST_PICTURE_MS);
    const turn = this.turn;
    this.join(turn).catch((e: unknown) => {
      if (turn !== this.turn) return;
      const refused = e instanceof RequestError;
      this.fail(refused && e.code === "conflict" ? "off" : refused ? e.reason : "", (e as Error).message);
    });
  }

  private async join(turn: number): Promise<void> {
    if (typeof RTCPeerConnection === "undefined") {
      this.fail("browser", "");
      return;
    }
    const codecs = this.codec === "hevc" ? remoteCodecs() : ["h264"];
    const live = await this.host.inTurn(async () =>
      turn === this.turn
        ? this.host.call("remoteWatch", { machine: this.machine, on: true, codecs }, "screenLive")
        : null,
    );
    if (!live || turn !== this.turn) return;
    this.sent = live.codec;
    const pc = new RTCPeerConnection({
      iceServers: live.iceServers.map((s) => ({
        urls: s.urls,
        username: s.username,
        credential: s.credential,
      })),
    });
    this.pc = pc;
    this.listen(pc, turn, live.codec);
    await pc.setRemoteDescription({ type: "offer", sdp: live.offer });
    await pc.setLocalDescription(await pc.createAnswer());
    await gathered(pc);
    if (turn !== this.turn) return;
    const sdp = pc.localDescription?.sdp ?? "";
    try {
      await this.host.request("remoteAnswer", { session: live.session, sdp });
    } catch (e) {
      if (turn !== this.turn || !(e instanceof RequestError) || e.code !== "not_found") throw e;
      this.follow();
    }
  }

  private listen(pc: RTCPeerConnection, turn: number, codec: string) {
    const lost = () => {
      if (turn !== this.turn) return;
      if (this.state.phase === "live") this.open();
      else if (pc.connectionState === "failed") this.fail("ports", "");
      else this.follow();
    };
    pc.addEventListener("track", (e) => {
      if (turn === this.turn && e.streams[0]) this.set({ stream: e.streams[0], codec });
    });
    pc.addEventListener("connectionstatechange", () => {
      if (pc.connectionState === "failed") lost();
    });
    pc.addEventListener("datachannel", ({ channel }) => {
      if (turn !== this.turn) return;
      this.channels.set(channel.label, channel);
      channel.addEventListener("close", lost);
    });
    let frames = 0;
    let since = Date.now();
    this.poll = setInterval(() => {
      void pc.getStats().then((report) => {
        if (turn !== this.turn) return;
        const video = [...report.values()].find((s) => s.type === "inbound-rtp" && s.kind === "video");
        const now = Date.now();
        if ((video?.framesDecoded ?? 0) > frames) {
          frames = video.framesDecoded;
          since = now;
          clearTimeout(this.limit);
        }
        if (!frames) return;
        this.set({
          phase: "live",
          fps: Math.round(video?.framesPerSecond ?? 0),
          stalled: now - since >= STALLED_MS,
        });
      });
    }, POLL_MS);
  }

  /** Takes control; the broker asks for your passkey first. */
  async take(): Promise<void> {
    const turn = this.turn;
    await stepped(() => this.control(true));
    if (turn === this.turn) this.set({ driving: true });
  }

  /** Lets go of what is held and hands the computer back. */
  async handBack(): Promise<void> {
    if (!this.state.driving) return;
    this.controls.release();
    this.set({ driving: false });
    await this.control(false);
  }

  private control(takeOver: boolean) {
    return this.host.request("screenControl", { desktop: `remote:${this.machine}`, takeOver });
  }

  /** Leaves the remote desktop, which hands it back too. */
  close(): void {
    if (this.closed) return;
    this.closed = true;
    this.offConnection();
    this.controls.release();
    this.hangUp();
    this.leave();
  }

  private leave() {
    if (!this.host.online()) return;
    this.host
      .inTurn(() => this.host.request("remoteWatch", { machine: this.machine, on: false }))
      .catch(() => {});
  }

  private fail(reason: string, message: string) {
    this.hangUp();
    this.leave();
    this.set({ ...start, phase: "failed", reason, message });
  }

  private hangUp() {
    this.turn++;
    clearTimeout(this.limit);
    clearInterval(this.poll);
    this.channels.clear();
    this.pc?.close();
    this.pc = null;
  }

  private set(over: Partial<RemoteState>) {
    const next = { ...this.state, ...over };
    const same = (Object.keys(next) as (keyof RemoteState)[]).every((k) => next[k] === this.state[k]);
    if (same) return;
    this.state = next;
    if (!this.closed) this.changed(next);
  }

  private send(e: RemoteEvent, sure = false) {
    const move = e.op === "move" && !sure;
    const ch = this.channels.get(move ? "moves" : "input");
    if (!this.state.driving || ch?.readyState !== "open" || (move && ch.bufferedAmount > LATE_BYTES)) return;
    ch.send(toBinary(RemoteInputSchema, create(RemoteInputSchema, e)));
  }
}
