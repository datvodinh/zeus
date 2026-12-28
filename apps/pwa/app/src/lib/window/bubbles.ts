const HANGS = "inset(-9999px -9999px -14px)";
const DRAWN = ".says, .me, .brief, .told, .askcard";

/** What the messages of a chat are drawn on. When their lines break anew it goes to its new height in one movement. */
export class Bubbles {
  private highs = new Map<HTMLElement, number>();
  private runs: { of: HTMLElement; run: Animation }[] = [];

  sees(rows: Iterable<HTMLElement>) {
    const now = new Map<HTMLElement, number>();
    const onWay = this.onWay();
    for (const row of rows)
      for (const bubble of bubblesOf(row))
        now.set(bubble, (onWay.has(bubble) && this.highs.get(bubble)) || bubble.offsetHeight);
    this.highs = now;
  }

  /** From here on each has the height of its new lines. One that is still on its way starts from where it got to. */
  stops() {
    for (const of of this.onWay()) if (this.highs.has(of)) this.highs.set(of, of.offsetHeight);
    for (const { run } of this.runs) run.cancel();
    this.runs = [];
  }

  /** Whether they are what changed the height of a row. The row has the new one at once: what is missing of it on the way
   *  is room under its last part, so nothing that stands outside of it is laid out again. All of it is measured first: a
   *  page that is shorter for a moment scrolls. */
  grows(row: HTMLElement, timing: KeyframeAnimationOptions): boolean {
    const grown = bubblesOf(row).flatMap((of) => {
      const [was, high] = [this.highs.get(of), of.offsetHeight];
      return was === undefined || Math.abs(high - was) < 1 ? [] : [{ of, was, high }];
    });
    const less = grown.reduce((sum, { was, high }) => sum + high - was, 0);
    const last = Array.from(row.children).findLast((el) => el instanceof HTMLElement && el.offsetHeight);
    if (!less || !(last instanceof HTMLElement)) return false;
    for (const { of, was, high } of grown) {
      const cut = of.classList.contains("hangs")
        ? { clipPath: [HANGS, HANGS] }
        : { overflow: ["clip", "clip"] };
      this.goes(of, { height: [`${was}px`, `${high}px`], ...cut }, timing);
      this.highs.set(of, high);
    }
    this.goes(last, { marginBottom: [`${less}px`, "0px"] }, { ...timing, composite: "add" });
    return true;
  }

  private goes(of: HTMLElement, way: PropertyIndexedKeyframes, timing: KeyframeAnimationOptions) {
    this.runs.push({ of, run: of.animate(way, timing) });
  }

  private onWay() {
    return new Set(this.runs.flatMap(({ of, run }) => (run.playState === "running" ? [of] : [])));
  }
}

const bubblesOf = (row: HTMLElement) =>
  Array.from(row.querySelectorAll<HTMLElement>(DRAWN)).filter((el) => !el.parentElement?.closest(DRAWN));
