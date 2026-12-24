import { type CSSProperties, useEffect, useRef } from "react";
import { Head, type HeadLook } from "./head.ts";
import type { Mood } from "./moods.ts";
import { seatIn } from "./seat.ts";

export interface GlassProps {
  mood?: Mood;
  item?: string;
  theme?: HeadLook["theme"];
  large?: boolean;
  follow?: boolean;
  label?: string;
  className?: string;
  style?: CSSProperties;
}

export function Glass({
  mood = "ready",
  item = "",
  theme = "dark",
  large = false,
  follow = false,
  label,
  className = "",
  style,
}: GlassProps) {
  const box = useRef<HTMLSpanElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const room = box.current;
    const paper = canvas.current;
    if (!room || !paper) return;
    const look = { hat: "classic", color: "clear", item, theme, mood, still: false, hand: false, follow };
    let head: Head | null = null;
    const fit = () => {
      if (room.offsetWidth === 0) return;
      const seat = seatIn(room.offsetWidth, 1, devicePixelRatio, large, false);
      Object.assign(paper.style, { width: seat.width, height: seat.width, left: seat.left, top: seat.top });
      if (!head) {
        paper.width = seat.pixels;
        paper.height = seat.pixels;
        head = new Head(paper, look, () => paper.classList.add("on"));
      }
      head.size(seat.pixels, seat.wide);
    };
    fit();
    const sized = new ResizeObserver(fit);
    sized.observe(room);
    return () => {
      sized.disconnect();
      head?.stop();
    };
  }, [mood, item, theme, large, follow]);

  return (
    <span
      ref={box}
      className={`glass ${className}`}
      style={style}
      {...(label ? { role: "img", "aria-label": label } : { "aria-hidden": true })}
    >
      <canvas ref={canvas} />
    </span>
  );
}
