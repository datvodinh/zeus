import { type KeyboardEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { cx } from "../../lib/cx.ts";

export interface ScreenInput {
  action: "click" | "key" | "type" | "scroll";
  x?: number;
  y?: number;
  text?: string;
  dy?: number;
  button?: "right";
}

export function LiveScreen({
  src,
  video,
  frozen,
  driving,
  placeholder,
  onClick,
  onInput,
  className,
}: {
  src?: string | null;
  video?: MediaStream | null;
  frozen?: boolean;
  driving?: boolean;
  placeholder?: ReactNode;
  onClick?: () => void;
  onInput?: (e: ScreenInput) => void;
  className?: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const vid = useRef<HTMLVideoElement>(null);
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
  const seen = video ? (
    <video ref={vid} autoPlay muted playsInline data-testid="live-video" />
  ) : shown ? (
    <img src={shown} alt="" draggable={false} />
  ) : (
    placeholder && <div className="over">{placeholder}</div>
  );
  return (
    <div
      ref={ref}
      className={cx("screen", driving && "drive", className)}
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
      {seen}
    </div>
  );
}
