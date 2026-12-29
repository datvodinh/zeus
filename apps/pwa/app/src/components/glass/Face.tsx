import { cx, type Look } from "@app/ui";
import { type CSSProperties, useEffect, useLayoutEffect, useRef } from "react";
import { stood } from "../../hooks/page/useHere.ts";
import { rootZoom } from "../../lib/window/textSize.ts";
import { Head, type HeadLook } from "./head.ts";
import type { Mood } from "./moods.ts";
import { seatIn } from "./seat.ts";
import { onTheme, themeAt } from "./theme.ts";

const RESTS_AFTER = 1650;
const draws = typeof CanvasRenderingContext2D !== "undefined";
const clear: Look = { hat: "classic", color: "clear", item: "" };
const zoomOf = (el: { currentCSSZoom?: number }) => el.currentCSSZoom ?? rootZoom();
const inView = (el: HTMLElement) => {
  const at = el.getBoundingClientRect();
  return at.bottom > 0 && at.top < innerHeight;
};

interface FaceProps {
  look?: Look;
  mood?: Mood;
  size?: number;
  large?: boolean;
  whole?: boolean;
  hand?: boolean;
  follow?: boolean;
  label?: string;
  className?: string;
}

export function Face({
  look = clear,
  mood,
  size,
  large = false,
  whole = false,
  hand = false,
  follow = false,
  label,
  className,
}: FaceProps) {
  const box = useRef<HTMLSpanElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const head = useRef<Head | null>(null);
  const { hat, color } = look;
  const item = large || whole || hand ? look.item : "";

  useLayoutEffect(() => {
    const room = box.current;
    const paper = canvas.current;
    if (!draws || !room || !paper) return;
    const fit = () => {
      const seat = seatIn(room.offsetWidth || size || 34, zoomOf(room), devicePixelRatio, large, hand);
      Object.assign(paper.style, { width: seat.width, height: seat.width, left: seat.left, top: seat.top });
      head.current?.size(seat.pixels, seat.wide);
      return seat;
    };
    const seat = fit();
    paper.width = seat.pixels;
    paper.height = seat.pixels;
    const one = new Head(paper, wanted(), () => paper.classList.add("on"));
    one.size(seat.pixels, seat.wide);
    if (!stood(room) && inView(room) && one.atOnce()) paper.classList.add("now");
    head.current = one;
    const sized = typeof ResizeObserver === "function" ? new ResizeObserver(fit) : null;
    sized?.observe(room);
    let sharp = devicePixelRatio;
    const moved = () => {
      if (sharp === devicePixelRatio) return;
      sharp = devicePixelRatio;
      fit();
    };
    addEventListener("resize", moved);
    const themed = onTheme(() => one.change({ ...one.look, theme: themeAt(room) }));
    return () => {
      one.stop();
      head.current = null;
      sized?.disconnect();
      removeEventListener("resize", moved);
      themed();
    };
    function wanted(): HeadLook {
      const theme = themeAt(paper as HTMLCanvasElement);
      return { hat, color, item, theme, mood: mood ?? "ready", still: !mood, hand, follow };
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- the effect below hands the head what changed
  }, [large, hand, size]);

  useEffect(() => {
    const one = head.current;
    if (!one) return;
    const next = { hat, color, item, theme: one.look.theme, mood: mood ?? "ready", hand, follow };
    const rests = !mood && !one.look.still;
    one.change({ ...next, still: !mood && !rests });
    if (!rests) return;
    const late = setTimeout(() => one.change({ ...one.look, still: true }), RESTS_AFTER);
    return () => clearTimeout(late);
  }, [hat, color, item, mood, hand, follow]);

  return (
    <span
      ref={box}
      className={cx("face", className)}
      style={size ? ({ "--s": `${size}px` } as CSSProperties) : undefined}
      data-testid="glass"
      data-hat={hat}
      data-color={color}
      data-item={item || undefined}
      data-mood={mood}
      {...(label ? { role: "img", "aria-label": label } : { "aria-hidden": true })}
    >
      <canvas ref={canvas} />
    </span>
  );
}
