import { type CSSProperties, type KeyboardEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { cx } from "../../lib/cx.ts";

export function LiveScreen({
  src,
  video,
  live,
  caption,
  driving,
  placeholder,
  frozen,
  onClick,
  onInput,
  className,
  style,
}: {
  src?: string | null;
  /** Between turns: the last frame held still (video paused, image kept). */
  frozen?: boolean;
  /** The screen as WebRTC video; shown instead of src. */
  video?: MediaStream | null;
  live: boolean;
  caption?: string;
  driving?: boolean;
  placeholder?: ReactNode;
  onClick?: () => void;
  /** While you drive: clicks and keys in the screen's own pixels. */
  onInput?: (e: {
    action: "click" | "key" | "type" | "scroll";
    x?: number;
    y?: number;
    text?: string;
    dy?: number;
    button?: "right";
  }) => void;
  className?: string;
  style?: CSSProperties;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const vid = useRef<HTMLVideoElement>(null);
  // The last picture before the screen froze; kept in state so a frozen screen never reads a ref while rendering.
  const [held, setHeld] = useState(src);
  if ((!frozen || !held) && held !== src) setHeld(src);
  const shown = frozen ? held || src : src;
  useEffect(() => {
    if (vid.current && vid.current.srcObject !== (video ?? null)) vid.current.srcObject = video ?? null;
  }, [video]);
  useEffect(() => {
    if (!vid.current) return;
    if (frozen) vid.current.pause();
    else void vid.current.play().catch(() => {});
  }, [frozen]);
  const toScreen = (clientX: number, clientY: number) => {
    const el = ref.current?.querySelector("img, video");
    if (!el) return { x: 0, y: 0 };
    const [w, h] =
      el instanceof HTMLVideoElement
        ? [el.videoWidth, el.videoHeight]
        : [(el as HTMLImageElement).naturalWidth, (el as HTMLImageElement).naturalHeight];
    const r = el.getBoundingClientRect();
    const scale = Math.min(r.width / w, r.height / h) || 1;
    const left = r.left + (r.width - w * scale) / 2;
    const top = r.top + (r.height - h * scale) / 2;
    return {
      x: Math.round((clientX - left) / scale),
      y: Math.round((clientY - top) / scale),
    };
  };
  const key = (e: KeyboardEvent) => {
    if (!onInput) return;
    e.preventDefault();
    if (e.key.length === 1 && !e.metaKey && !e.ctrlKey) onInput({ action: "type", text: e.key });
    else onInput({ action: "key", text: e.key });
  };
  return (
    <div
      ref={ref}
      className={cx("scr", driving && "drive", className)}
      style={style}
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- takes key input while you drive
      tabIndex={onInput ? 0 : undefined}
      data-testid="live-screen"
      data-frozen={frozen ? "" : undefined}
      onClick={(e) => {
        if (onInput) onInput({ action: "click", ...toScreen(e.clientX, e.clientY) });
        else onClick?.();
      }}
      onWheel={
        onInput
          ? (e) =>
              onInput({ action: "scroll", ...toScreen(e.clientX, e.clientY), dy: Math.sign(e.deltaY) * 3 })
          : undefined
      }
      onContextMenu={
        onInput
          ? (e) => {
              e.preventDefault();
              onInput({ action: "click", button: "right", ...toScreen(e.clientX, e.clientY) });
            }
          : undefined
      }
      onKeyDown={key}
    >
      {video ? (
        <video
          ref={vid}
          autoPlay
          muted
          playsInline
          data-testid="live-video"
          style={{ position: "absolute", inset: 0, width: "100%", height: "100%", objectFit: "contain" }}
        />
      ) : shown ? (
        <img
          src={shown}
          alt=""
          style={{ position: "absolute", inset: 0, width: "100%", height: "100%", objectFit: "contain" }}
          draggable={false}
        />
      ) : (
        <div className="over" style={{ background: "transparent", color: "var(--l3)" }}>
          {placeholder}
        </div>
      )}
      {live && (
        <span className="live">
          <span className="dot" style={{ width: 6, height: 6 }} /> LIVE
        </span>
      )}
      {caption && <span className="cap">{caption}</span>}
    </div>
  );
}
