import { calm, join, lastPointer, wake } from "./clock.ts";
import { draw } from "./draw.ts";
import { mix } from "./math.ts";
import { type Mood, moods, type Pose } from "./moods.ts";
import { bodyUrl, hatUrl, itemUrl, type Picture, picture, type Wanted } from "./pictures.ts";
import { madeFor, spins, spots } from "./places.gen.ts";

export interface HeadLook {
  hat: string;
  color: string;
  item: string;
  theme: "dark" | "light";
  mood: Mood;
  still: boolean;
  hand: boolean;
  follow: boolean;
}

class Spring {
  velocity = 0;
  constructor(public value: number) {}
  pull(to: number, stiff: number, damp: number, seconds: number, steps = 2) {
    const h = seconds / steps;
    for (let i = 0; i < steps; i++) {
      this.velocity += ((to - this.value) * stiff - this.velocity * damp) * h;
      this.value += this.velocity * h;
    }
  }
  rest(at: number) {
    this.value = at;
    this.velocity = 0;
  }
  settled = (at: number) => Math.abs(at - this.value) < 0.002 && Math.abs(this.velocity) < 0.02;
}

const near = (rate: number, seconds: number) => 1 - Math.exp(-seconds * rate);

export class Head {
  look: HeadLook;
  mood: Mood;
  pose: Pose;
  open: [number, number] = [1, 1];
  wide = 0;
  body = { sy: new Spring(0), lean: new Spring(0), roll: new Spring(0), ears: new Spring(0) };
  lift = 0;
  dim = 0;
  flat: number;
  hat = { y: new Spring(0), roll: 0, on: new Spring(1), spin: 0, speed: 0 };
  tool = { grown: new Spring(1), y: 0, roll: 0, sway: 0, use: 0, used: 0 };
  leaving: { item: string; picture: Picture; grown: number; y: number; roll: number } | null = null;
  aside: number;
  t = 0;
  pictures: { body: Picture | null; asleep: Picture | null; hat: Picture | null; item: Picture | null };
  private turn = 1;
  private seen = false;
  private fresh = true;
  private drawn = "";
  private leave: () => void;
  private watch: IntersectionObserver | null = null;

  constructor(
    readonly canvas: HTMLCanvasElement,
    look: HeadLook,
    private readonly shown: () => void,
  ) {
    this.look = look;
    this.mood = look.mood;
    this.flat = look.mood === "sleep" ? 1 : 0;
    this.pose = moods[look.mood](0.1);
    this.aside = this.room();
    this.pictures = this.dress();
    this.leave = join(this);
    if (typeof IntersectionObserver === "function") {
      this.watch = new IntersectionObserver(
        (list) => {
          this.seen = list.at(-1)?.isIntersecting ?? false;
          if (this.seen) wake();
        },
        { rootMargin: "40px" },
      );
      this.watch.observe(canvas);
    } else this.seen = true;
  }

  get alive() {
    return this.seen && (this.fresh || !this.look.still);
  }

  get ready() {
    const { body, asleep, hat, item } = this.pictures;
    return (
      !!body?.image &&
      (!hat || !!hat.image) &&
      (!item || !!item.image || this.look.hand) &&
      (this.flat === 0 || !!asleep?.image)
    );
  }

  stop() {
    this.leave();
    this.watch?.disconnect();
  }

  size(pixels: number, wide: number) {
    this.wide = wide;
    if (this.canvas.width === pixels) return;
    this.canvas.width = pixels;
    this.canvas.height = pixels;
    this.pictures = this.dress();
    this.again();
  }

  change(next: HeadLook) {
    const was = this.look;
    this.look = next;
    if (next.item !== was.item) {
      const old = this.pictures.item;
      if (was.item && old?.image && this.tool.grown.value > 0.1)
        this.leaving = {
          item: was.item,
          picture: old,
          grown: Math.min(1, this.tool.grown.value),
          y: this.tool.y,
          roll: this.tool.roll,
        };
      this.tool.grown.rest(0);
    }
    if (next.hat !== was.hat) this.hat.on.rest(0);
    if (next.mood !== was.mood) {
      this.turn = 0;
      if (calm() || next.still) this.arrive();
    }
    this.pictures = this.dress();
    this.again();
  }

  private again() {
    this.fresh = true;
    this.drawn = "";
    wake();
  }

  private arrive() {
    this.mood = this.look.mood;
    this.t = 0;
    this.turn = 1;
    this.flat = this.look.mood === "sleep" ? 1 : 0;
  }

  private room() {
    if (this.look.hand) return 22;
    return this.look.item && (spots[this.look.item]?.x ?? 0) > 300 ? 22 : 0;
  }

  private dress() {
    const w: Wanted = { ...this.look, asleep: false, small: this.canvas.width <= 350 };
    const then = () => this.again();
    return {
      body: picture(bodyUrl(w, "ready"), then),
      asleep: this.mood === "sleep" || this.look.mood === "sleep" ? picture(bodyUrl(w, "sleep"), then) : null,
      hat: picture(hatUrl(w), then),
      item: picture(itemUrl(w), then),
    };
  }

  private toward(): readonly [number, number] | undefined {
    const p = this.look.follow ? lastPointer() : null;
    if (!p) return undefined;
    const box = this.canvas.getBoundingClientRect();
    const x = (p.x - box.left) / box.width - 0.5;
    const y = 0.58 - (p.y - box.top) / box.height;
    const far = Math.hypot(x, y) || 1;
    const k = Math.min(1, far * 1.7);
    return [(x / far) * k * 0.55, (y / far) * k * 0.5];
  }

  beat(seconds: number) {
    this.fresh = false;
    const rest = calm() || this.look.still;
    const dt = rest ? 0 : seconds;
    if (rest && this.mood !== this.look.mood) this.arrive();
    this.t += dt;
    let lids = 1;
    if (this.turn < 1) {
      const before = this.turn;
      this.turn = Math.min(1, before + dt / 0.3);
      if (before < 0.3 && this.turn >= 0.3) {
        this.mood = this.look.mood;
        this.t = 0;
        this.body.sy.velocity -= 0.9;
      }
      lids =
        this.turn < 0.3 ? 1 - (0.8 * this.turn) / 0.3 : 0.2 + 0.8 * Math.min(1, (this.turn - 0.3) / 0.35);
    }
    this.pose = moods[this.mood](rest ? 0.1 : this.t, this.toward());
    this.open = [
      Math.max(0.05, this.pose.eyes[0].open * lids),
      Math.max(0.05, this.pose.eyes[1].open * lids),
    ];
    this.moveBody(dt);
    this.moveHat(dt);
    this.moveTool(dt, rest);
    const key = this.key();
    if (key === this.drawn || !this.ready || !draw(this)) return;
    this.drawn = key;
    this.shown();
  }

  private moveBody(dt: number) {
    const to = this.pose.body;
    for (const part of ["sy", "lean", "roll", "ears"] as const) {
      const want = (to[part] ?? 0) - (part === "ears" ? this.body.lean.velocity * 0.5 : 0);
      if (dt) this.body[part].pull(want, 210, 15, dt);
      else this.body[part].rest(want);
    }
    const asleep = this.look.mood === "sleep" ? 1 : 0;
    this.lift = mix(this.lift, to.lift ?? 0, dt ? near(40, dt) : 1);
    this.dim = mix(this.dim, to.dim ?? 0, dt ? near(9, dt) : 1);
    this.flat = mix(this.flat, asleep, dt ? near(13, dt) : 1);
    if (Math.abs(this.flat - asleep) < 0.004) this.flat = asleep;
  }

  private moveHat(dt: number) {
    const hat = this.hat;
    const sits = this.lift + this.body.sy.value * 0.8;
    if (dt && this.pictures.hat) {
      hat.y.pull(sits, 320, 17, dt, 1);
      hat.roll = mix(hat.roll, this.body.roll.value, near(13, dt));
    } else {
      hat.y.rest(sits);
      hat.roll = this.body.roll.value;
    }
    if (this.look.hat === "propeller") {
      hat.speed = mix(hat.speed, spins[this.mood] ?? 4, near(3, dt));
      hat.spin = (hat.spin + hat.speed * dt) % 12;
    }
    this.grow(hat.on, this.pictures.hat, 230, dt, false);
  }

  private grow(spring: Spring, shown: Picture | null, stiff: number, dt: number, waits: boolean) {
    if (!dt || !shown) spring.rest(1);
    else if (shown.image && !waits && (spring.value !== 1 || spring.velocity)) {
      spring.pull(1, stiff, 19, dt);
      if (spring.settled(1)) spring.rest(1);
    }
  }

  private moveTool(dt: number, rest: boolean) {
    const tool = this.tool;
    this.grow(tool.grown, this.pictures.item, 250, dt, this.leaving !== null);
    if (this.leaving) {
      this.leaving.grown = dt ? this.leaving.grown - dt / 0.12 : 0;
      if (this.leaving.grown <= 0) this.leaving = null;
    }
    this.aside = dt ? mix(this.aside, this.room(), near(12, dt)) : this.room();
    const at = spots[this.look.item];
    if (!at) return;
    const inUse = madeFor[this.look.item] === this.mood;
    tool.use = mix(tool.use, inUse ? 1 : 0, dt ? near(6, dt) : 1);
    tool.sway += dt * 1.7;
    tool.used += dt * (inUse ? (this.mood === "search" ? 3.2 : 8.5) : 0);
    tool.y = 0;
    tool.roll = 0;
    if (!at.floats) return;
    if (!rest) {
      const idle = (1 - tool.use) * (1 - this.dim) * (1 - 0.6 * this.flat);
      tool.y = 3 * Math.sin(tool.sway) * idle;
      tool.roll =
        0.035 * Math.sin(tool.sway * 0.8) * idle +
        (this.mood === "search" ? 0.16 : 0.12) * Math.sin(tool.used) * tool.use;
    }
    tool.y -= this.lift * (this.look.item === "balloon" ? 70 : 36);
  }

  private key(): string {
    const q = this.canvas.width * 2;
    const eyes = this.pose.eyes.flatMap((e, i) => [
      Math.round(e.gaze[0] * 40),
      Math.round(e.gaze[1] * 40),
      Math.round(e.x * 80),
      Math.round(e.z * 80),
      Math.round(this.open[i as 0 | 1] * q * 0.2),
      ...[0, 5, 10, 15, 20, 30].flatMap(
        (j) => e.points[j]?.map((v) => Math.round(v * this.canvas.width * 0.4)) ?? [],
      ),
    ]);
    const { sy, lean, roll, ears } = this.body;
    const rest = [
      this.tool.y / 200,
      this.tool.roll / 3,
      this.hat.y.value,
      this.hat.roll,
      this.tool.grown.value * 0.3,
      (this.leaving?.grown ?? 0) * 0.3,
      this.hat.on.value * 0.2,
      this.aside / 400,
      sy.value,
      lean.value,
      roll.value,
      ears.value,
      this.lift,
      this.dim,
      this.flat,
    ].map((v) => Math.round(v * q));
    const halo = this.look.hat === "halo" ? Math.round(9 * Math.sin(this.t * 2.1)) : 0;
    return [...eyes, ...rest, Math.floor(this.hat.spin), halo, this.canvas.width].join();
  }
}
