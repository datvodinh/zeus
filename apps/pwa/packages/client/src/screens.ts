// Live screens: who watches which desktop, one screen.watch per desktop however many views show it. A run's own
// screen is the desktop "run:<id>"; its full view joins the LiveKit room when the broker has one, everything else is
// JPEG frames over the socket.

import type { Response } from "@app/protocol";
import type { RemoteTrack, Room } from "livekit-client";

export interface ScreenFrame {
  run: string;
  /** A JPEG frame over the socket; empty while video carries the screen. */
  url: string;
  width: number;
  height: number;
  frame: number;
  /** The screen as WebRTC video (LiveKit), when the broker has it. */
  video?: MediaStream;
  /** The desktop the frame is of, when the broker named one. */
  desktop?: string;
  /** A 320 px thumbnail for tiles. */
  thumb?: boolean;
}

/** What a view wants of a desktop: 0 nothing, 1 thumbnails, 2 the full view. */
type Mode = 0 | 1 | 2;

interface Watcher {
  thumb: boolean;
  f: (fr: ScreenFrame) => void;
}

interface Live {
  room: Room;
  frame?: ScreenFrame;
  timer: ReturnType<typeof setTimeout>;
}

export interface WatchParams {
  run?: string;
  desktop?: string;
  on?: boolean;
  frames?: boolean;
  thumb?: boolean;
}

interface FrameEvent {
  run?: string;
  desktop?: string;
  jpeg?: string;
  width?: number;
  height?: number;
  frame?: string;
  thumb?: boolean;
}

const runOf = (key: string) => (key.startsWith("run:") ? key.slice(4) : "");

export class Screens {
  private watchers = new Map<string, Set<Watcher>>();
  private sent = new Map<string, Mode>();
  private live = new Map<string, Live>();

  constructor(private ask: (w: WatchParams) => Promise<Response>) {}

  /** Frames of a desktop while the callback is registered; returns the release function. */
  watch(key: string, thumb: boolean, f: (fr: ScreenFrame) => void): () => void {
    let set = this.watchers.get(key);
    if (!set) {
      set = new Set();
      this.watchers.set(key, set);
    }
    const w = { thumb, f };
    set.add(w);
    const shown = this.live.get(runOf(key))?.frame;
    if (shown) f(shown);
    this.sync(key);
    const mine = set;
    return () => {
      mine.delete(w);
      if (mine.size === 0 && this.watchers.get(key) === mine) this.watchers.delete(key);
      this.sync(key);
    };
  }

  /** After a reconnect: asks again for every desktop still watched. */
  resume(): void {
    for (const key of this.watchers.keys()) {
      const want = this.wanted(key);
      if (want) this.apply(key, want);
    }
  }

  /** A screenFrame event: to every watcher of its desktop, thumbnails only to those that asked for them. */
  frame(sf: FrameEvent): void {
    const key = sf.desktop || `run:${sf.run ?? ""}`;
    const set = this.watchers.get(key);
    if (!set || !sf.jpeg || this.live.get(runOf(key))?.frame) return;
    const fr: ScreenFrame = {
      run: sf.run ?? "",
      url: `data:image/jpeg;base64,${sf.jpeg}`,
      width: sf.width ?? 0,
      height: sf.height ?? 0,
      frame: Number(sf.frame ?? 0),
      ...(sf.desktop && { desktop: sf.desktop }),
      ...(sf.thumb && { thumb: true }),
    };
    for (const w of set) if (!sf.thumb || w.thumb) w.f(fr);
  }

  private wanted(key: string): Mode {
    const set = this.watchers.get(key);
    if (!set?.size) return 0;
    for (const w of set) if (!w.thumb) return 2;
    return 1;
  }

  private sync(key: string) {
    const want = this.wanted(key);
    const sent = this.sent.get(key) ?? 0;
    if (want > sent) this.apply(key, want);
    else if (want < sent)
      // Another view of the same screen often mounts right after this one unmounts: ask for less only if none did.
      setTimeout(() => {
        const now = this.wanted(key);
        if (now < (this.sent.get(key) ?? 0)) this.apply(key, now);
      }, 1000);
  }

  private apply(key: string, mode: Mode, frames = false) {
    const was = this.sent.get(key) ?? 0;
    if (mode) this.sent.set(key, mode);
    else this.sent.delete(key);
    const run = runOf(key);
    if (run && was === 2 && mode < 2) this.leaveLive(run);
    void this.ask({
      ...(run ? { run } : { desktop: key }),
      on: mode > 0,
      thumb: mode === 1,
      // A desktop that is not a run's has no room of its own: its full view is frames.
      frames: frames || (mode === 2 && !run),
    })
      .then((r) => {
        if (run && r.result.case === "screenLive" && this.wanted(key) === 2)
          return this.joinLive(run, r.result.value);
      })
      .catch(() => {});
  }

  /** Joins the run's LiveKit room; if no video arrives, asks for JPEG frames over the socket instead. */
  private async joinLive(run: string, live: { url: string; token: string }) {
    const key = `run:${run}`;
    const { Room, RoomEvent, Track } = await import("livekit-client").catch(() => ({}) as never);
    // oxlint-disable-next-line typescript/no-unnecessary-condition -- undefined when the import failed
    if (!Room) {
      this.apply(key, 2, true);
      return;
    }
    if (this.wanted(key) !== 2) return;
    this.leaveLive(run);
    const room = new Room({ adaptiveStream: false, dynacast: false });
    const fallback = () => {
      if (this.live.get(run)?.room !== room) return;
      this.leaveLive(run);
      if (this.wanted(key) === 2) this.apply(key, 2, true);
    };
    const entry: Live = { room, timer: setTimeout(fallback, 10000) };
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
      for (const w of this.watchers.get(key) ?? []) w.f(entry.frame);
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
