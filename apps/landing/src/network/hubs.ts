import { Head } from "../glass/head.ts";
import type { Mood } from "../glass/moods.ts";
import type { GraphNode } from "./layout.ts";

export interface HubFace {
  color: string;
  hat?: string;
}

export const BROKERS: HubFace[] = [
  "clear",
  "sky",
  "coral",
  "mint",
  "grape",
  "honey",
  "rose",
  "sky",
  "mint",
].map((color) => ({ color }));

const ROUND: Mood[] = ["ready", "work", "think", "listen", "write", "search"];
const TURN = 5.2;
const WIDE = 116;
const MIDDLE = 281 / 440;
const CLEAR = 32;

export class Hubs {
  private heads: Head[] = [];
  private hubs: GraphNode[] = [];
  private wide = 0;
  private frame = 0;

  constructor(
    private readonly faces: HubFace[],
    private readonly loaded: () => void,
  ) {}

  seat(nodes: GraphNode[], scale: number, ratio: number) {
    this.stop();
    this.hubs = nodes.filter((node) => node.kind === "hub").toSorted((a, b) => a.t - b.t);
    this.wide = WIDE * scale;
    this.heads = this.hubs.map((_, i) => {
      const face = this.faces[i % this.faces.length];
      const head = new Head(
        document.createElement("canvas"),
        {
          hat: face?.hat ?? "classic",
          color: face?.color ?? "clear",
          item: "",
          theme: "dark",
          mood: "ready",
          still: false,
          hand: false,
          follow: false,
        },
        () => {},
      );
      head.size(Math.round(this.wide * ratio), this.wide);
      for (const picture of Object.values(head.pictures))
        if (picture && !picture.image) picture.waiting.push(this.loaded);
      return head;
    });
  }

  beat(t: number, seconds: number, hover: GraphNode | null, still: boolean) {
    this.frame++;
    for (const [i, head] of this.heads.entries()) {
      const hub = this.hubs[i];
      if (!hub || t < hub.t) continue;
      const step = Math.floor((t - hub.t) / TURN + i * 0.37);
      let mood = still ? "ready" : (ROUND[(step + (step > 0 ? i : 0)) % ROUND.length] as Mood);
      if (hub === hover) mood = "hello";
      else if (hub.askUntil > t) mood = "ask";
      if (mood !== head.look.mood) head.change({ ...head.look, mood });
      const lively = still || mood === "ask" || mood === "hello";
      if (lively) head.beat(seconds);
      else if ((this.frame + i) % 2 === 0) head.beat(seconds * 2);
    }
  }

  paint(ctx: CanvasRenderingContext2D, hub: GraphNode, at: { x: number; y: number; scale: number }) {
    const head = this.heads[this.hubs.indexOf(hub)];
    if (!head) return;
    ctx.save();
    ctx.translate(at.x, at.y);
    ctx.scale(at.scale, at.scale);
    const reach = (CLEAR * this.wide) / WIDE;
    ctx.globalCompositeOperation = "destination-out";
    ctx.fillStyle = "#000";
    ctx.beginPath();
    ctx.arc(0, 0, reach, 0, Math.PI * 2);
    ctx.fill();
    ctx.globalCompositeOperation = "source-over";
    if (head.ready) ctx.drawImage(head.canvas, -this.wide / 2, -this.wide * MIDDLE, this.wide, this.wide);
    ctx.restore();
  }

  stop() {
    for (const head of this.heads) head.stop();
    this.heads = [];
  }
}
