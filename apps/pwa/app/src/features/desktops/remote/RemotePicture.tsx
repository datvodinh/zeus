import type { RemoteButton, RemoteControls } from "@app/client";
import { type ReactNode, type RefObject, useEffect, useRef } from "react";

/** The mouse's buttons in the order of the bits of PointerEvent.buttons. */
const buttons: RemoteButton[] = ["left", "right", "middle", "back", "forward"];

export interface Size {
  width: number;
  height: number;
}

/** Where a pointer is over the video's picture, as fractions; the video is centered with bars around it. */
export function over(video: HTMLVideoElement, clientX: number, clientY: number) {
  const r = video.getBoundingClientRect();
  const w = video.videoWidth || r.width;
  const h = video.videoHeight || r.height;
  const scale = Math.min(r.width / w, r.height / h) || 1;
  const x = (clientX - r.left - (r.width - w * scale) / 2) / (w * scale);
  const y = (clientY - r.top - (r.height - h * scale) / 2) / (h * scale);
  return { x, y, inside: x >= 0 && x <= 1 && y >= 0 && y <= 1 };
}

/** Sends the mouse and keyboard over `box` to the computer, keys and buttons down and up as they are; what is held
 * is let go when the picture loses the keyboard. */
function drive(box: HTMLElement, video: HTMLVideoElement, controls: RemoteControls): () => void {
  const stop = new AbortController();
  const on = <K extends keyof HTMLElementEventMap>(k: K, f: (e: HTMLElementEventMap[K]) => void) =>
    box.addEventListener(k, f, { signal: stop.signal, passive: false });
  const move = (e: MouseEvent) => {
    const p = over(video, e.clientX, e.clientY);
    controls.move(p.x, p.y);
    return p.inside;
  };
  // A second button pressed or let go while one is down comes as a move, so what is held is read from `buttons`.
  let down = 0;
  const hold = (now: number) => {
    buttons.forEach((button, i) => {
      const bit = 1 << i;
      if (now & ~down & bit) controls.press(button);
      if (down & ~now & bit) controls.lift(button);
    });
    down = now;
  };
  const release = () => {
    down = 0;
    controls.release();
  };
  on("pointermove", (e) => {
    move(e);
    if (down) hold(e.buttons);
  });
  on("pointerdown", (e) => {
    e.preventDefault();
    box.focus();
    if (!move(e)) return;
    box.setPointerCapture(e.pointerId);
    hold(e.buttons);
  });
  on("pointerup", (e) => {
    move(e);
    hold(0);
  });
  on("pointercancel", release);
  on("contextmenu", (e) => e.preventDefault());
  on("wheel", (e) => {
    e.preventDefault();
    const unit = e.deltaMode === 1 ? 40 : e.deltaMode === 2 ? 800 : 1;
    controls.wheel(e.deltaX * unit, e.deltaY * unit);
  });
  on("keydown", (e) => {
    if (controls.keyDown(e.code)) e.preventDefault();
  });
  on("keyup", (e) => {
    controls.keyUp(e.code);
    e.preventDefault();
  });
  on("blur", release);
  box.focus();
  return () => {
    stop.abort();
    controls.release();
  };
}

/** The remote desktop's video. With `controls` the mouse and keyboard go to the computer; with `onTap` a touch says
 * where it was. */
export function RemotePicture({
  boxRef,
  stream,
  muted,
  controls,
  onTap,
  onSize,
  onMuted,
  children,
}: {
  boxRef?: RefObject<HTMLDivElement | null>;
  stream: MediaStream | null;
  muted: boolean;
  controls?: RemoteControls | undefined;
  onTap?: ((p: { x: number; y: number }) => void) | undefined;
  onSize?: (s: Size) => void;
  /** The browser plays sound only after a click on the page: it starts silent instead. */
  onMuted: () => void;
  /** Drawn over the picture: what is waited for, or why there is none. */
  children?: ReactNode;
}) {
  const own = useRef<HTMLDivElement>(null);
  const box = boxRef ?? own;
  const video = useRef<HTMLVideoElement>(null);
  const silent = useRef(onMuted);
  const tapped = useRef(onTap);
  useEffect(() => {
    silent.current = onMuted;
    tapped.current = onTap;
  });
  useEffect(() => {
    const el = box.current;
    const tap = (e: MouseEvent) => {
      const p = video.current && over(video.current, e.clientX, e.clientY);
      if (p?.inside) tapped.current?.(p);
    };
    el?.addEventListener("click", tap);
    return () => el?.removeEventListener("click", tap);
  }, [box]);
  useEffect(() => {
    const v = video.current;
    if (!v) return;
    v.srcObject = stream;
    if (!stream) return;
    v.play().catch((e: unknown) => {
      if (!(e instanceof DOMException) || e.name !== "NotAllowedError") return;
      v.muted = true;
      silent.current();
      void v.play().catch(() => {});
    });
  }, [stream]);
  useEffect(() => {
    if (video.current) video.current.muted = muted;
  }, [muted]);
  useEffect(() => {
    if (controls && box.current && video.current) return drive(box.current, video.current, controls);
  }, [controls, box]);
  return (
    <div
      ref={box}
      className={controls ? "scr rmt drive" : "scr rmt"}
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- takes the keys while you drive
      tabIndex={controls ? 0 : undefined}
      role="application"
      aria-label="Remote desktop"
      data-testid="remote-picture"
    >
      <video
        ref={video}
        playsInline
        data-testid="remote-video"
        onResize={(e) => onSize?.({ width: e.currentTarget.videoWidth, height: e.currentTarget.videoHeight })}
      >
        <track kind="captions" />
      </video>
      {children}
    </div>
  );
}
