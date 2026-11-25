// Presentational components, one per design/components.json entry. They take plain props and callbacks and never
// talk to the broker. Classes come from native.css (the canvas boards' kit).
import { type CSSProperties, type KeyboardEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { type IconName, iconPaths } from "./icons.ts";

const cx = (...c: (string | false | null | undefined)[]) => c.filter(Boolean).join(" ");

export function Icon({
  name,
  size,
  className,
}: {
  name: IconName;
  size?: "xs" | "s" | "l";
  className?: string;
}) {
  return (
    <svg
      className={cx("i", size, className)}
      viewBox="0 0 16 16"
      aria-hidden="true"
      style={name === "more" ? { strokeWidth: 2.6 } : undefined}
    >
      <path d={iconPaths[name]} />
    </svg>
  );
}

// ---------- basics ----------

export function Button({
  label,
  variant = "secondary",
  size = "regular",
  onClick,
  disabled,
  type = "button",
  className,
  testId,
}: {
  label: ReactNode;
  variant?: "primary" | "secondary" | "destructive";
  size?: "regular" | "large";
  onClick?: () => void;
  disabled?: boolean;
  type?: "button" | "submit";
  className?: string;
  testId?: string;
}) {
  return (
    <button
      type={type}
      data-testid={testId}
      className={cx(
        "mbtn",
        variant === "primary" && "pri",
        variant === "destructive" && "dest",
        size === "large" && "lg",
        className,
      )}
      onClick={onClick}
      disabled={disabled}
      style={disabled ? { opacity: 0.4 } : undefined}
    >
      {label}
    </button>
  );
}

export function Pill({ label, inverted }: { label: ReactNode; inverted?: boolean }) {
  return <span className={cx("pillx", inverted && "inv")}>{label}</span>;
}

export function Toggle({
  on,
  onChange,
  label,
  disabled,
}: {
  on: boolean;
  onChange?: (on: boolean) => void;
  label: string;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      className={cx("tg", on && "on")}
      onClick={() => onChange?.(!on)}
    />
  );
}

export function Radio({ on }: { on: boolean }) {
  return on ? <Icon name="check" className="radio" /> : <span className="radio" />;
}

export function Segmented({
  options,
  selected,
  onSelect,
  label,
}: {
  options: string[];
  selected: number;
  onSelect: (i: number) => void;
  label?: string;
}) {
  return (
    <div className="seg" role="tablist" aria-label={label}>
      {options.map((o, i) => (
        <span
          key={o}
          role="tab"
          tabIndex={0}
          aria-selected={i === selected}
          className={cx(i === selected && "on")}
          onClick={() => onSelect(i)}
          onKeyDown={(e) => (e.key === "Enter" || e.key === " ") && onSelect(i)}
        >
          {o}
        </span>
      ))}
    </div>
  );
}

export function StatusMark({
  kind,
}: {
  kind: "spinner" | "live" | "dot" | "check" | "idle" | "off" | "err";
}) {
  switch (kind) {
    case "spinner":
      return <span className="spin" aria-label="Working" />;
    case "check":
      return <Icon name="check" size="s" />;
    case "live":
      return <span className="dot live" />;
    case "idle":
      return <span className="dot idle" />;
    case "off":
      return <span className="dot off" />;
    case "err":
      return <span className="dot err" />;
    default:
      return <span className="dot" />;
  }
}

export function StepDots({ count, current }: { count: number; current: number }) {
  return (
    <div className="mstep" aria-label={`Step ${current + 1} of ${count}`}>
      {Array.from({ length: count }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed positions
        <i key={i} className={cx(i <= current && "on")} />
      ))}
    </div>
  );
}

export function LargeTitle({ text }: { text: string }) {
  return <h1 className="t-lt lt">{text}</h1>;
}

export function GlassButton({
  icon,
  prominent,
  label,
  onClick,
}: {
  icon: IconName;
  prominent?: boolean;
  label: string;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("gbtn glass", prominent && "prom")}
      aria-label={label}
      onClick={onClick}
    >
      <Icon name={icon} />
    </button>
  );
}

export function GlassCapsule({
  items,
}: {
  items: { icon: IconName; label: string; onClick?: () => void }[];
}) {
  return (
    <div className="mg glass">
      {items.map((it) => (
        <button type="button" key={it.label} aria-label={it.label} onClick={it.onClick}>
          <Icon name={it.icon} />
        </button>
      ))}
    </div>
  );
}

// ---------- lists ----------

export function Section({
  header,
  children,
  footer,
}: {
  header?: string;
  children: ReactNode;
  footer?: string;
}) {
  return (
    <section className="sec">
      {header && <h2 className="sh">{header}</h2>}
      <div className="grp">{children}</div>
      {footer && <p className="sf">{footer}</p>}
    </section>
  );
}

export function Cell({
  title,
  subtitle,
  value,
  accessory = "none",
  mono,
  destructive,
  onClick,
  on,
  onToggle,
  children,
  testId,
}: {
  title: ReactNode;
  subtitle?: ReactNode;
  value?: ReactNode;
  accessory?: "chevron" | "toggle" | "radio" | "none";
  mono?: boolean;
  destructive?: boolean;
  onClick?: () => void;
  on?: boolean;
  onToggle?: (on: boolean) => void;
  children?: ReactNode;
  testId?: string;
}) {
  const body = (
    <>
      <span className="tx">
        <b className={cx(mono && "mono", destructive && "red")}>{title}</b>
        {subtitle && <small>{subtitle}</small>}
      </span>
      {value !== undefined && <span className="val">{value}</span>}
      {children}
      {accessory === "chevron" && <Icon name="chevR" className="chev" />}
      {accessory === "toggle" && (
        <Toggle on={!!on} onChange={onToggle} label={typeof title === "string" ? title : "Toggle"} />
      )}
      {accessory === "radio" && <Radio on={!!on} />}
    </>
  );
  return onClick ? (
    <button
      type="button"
      className="cell ni"
      onClick={onClick}
      data-testid={testId}
      style={{ width: "100%", textAlign: "left" }}
    >
      {body}
    </button>
  ) : (
    <div className="cell ni" data-testid={testId}>
      {body}
    </div>
  );
}

// ---------- live screen ----------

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
  }) => void;
  className?: string;
  style?: CSSProperties;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const vid = useRef<HTMLVideoElement>(null);
  const held = useRef<string | null | undefined>(src);
  if (!frozen || !held.current) held.current = src;
  const shown = frozen ? held.current : src;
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
    // biome-ignore lint/a11y/noStaticElementInteractions: the live screen takes pointer and key input while you drive
    <div
      ref={ref}
      className={cx("scr", driving && "drive", className)}
      style={style}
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

// ---------- cards ----------

export const stateWords: Record<string, string> = {
  working: "Working",
  needs_you: "Needs you",
  review_ready: "Review ready",
  done: "Done",
  failed: "Failed",
  paused: "Paused",
};

export function ThreadCard({
  title,
  state,
  latest,
  screen,
  onClick,
  selected,
}: {
  title: string;
  state: string;
  latest: string;
  screen?: ReactNode;
  onClick?: () => void;
  selected?: boolean;
}) {
  return (
    <button
      type="button"
      className={cx("mcard", selected && "sel")}
      onClick={onClick}
      data-testid="thread-card"
      style={{ textAlign: "left" }}
    >
      <div className={cx("face", state === "done" && "off")}>{screen ?? <FaceFor state={state} />}</div>
      <div className="t">
        <b>{title}</b>
      </div>
      <small>{latest || stateWords[state] || state}</small>
    </button>
  );
}

function FaceFor({ state }: { state: string }) {
  if (state === "working") return <span className="spin" />;
  if (state === "paused") return <Icon name="pause" size="l" />;
  if (state === "failed") return <Icon name="warn" size="l" />;
  if (state === "done" || state === "review_ready") return <Icon name="check" size="l" />;
  return <Icon name="doc" size="l" />;
}

/** StatusGlyph (activity spec §2): 12 px thread status before a title in lists, cards and chips. */
export function StatusGlyph({ state, active }: { state: string; active?: boolean }) {
  const label =
    {
      working: "Working",
      needs_you: "Needs you",
      review_ready: "Review ready",
      done: "Done",
      failed: "Failed",
      paused: "Paused",
    }[state] ?? "Queued";
  const kind =
    state === "working"
      ? active === false
        ? "q"
        : "spin"
      : ({ needs_you: "ny", review_ready: "rev", done: "done", failed: "err", paused: "pause" }[state] ??
        "q");
  return (
    <span className="sglyph-w" role="img" aria-label={label} data-testid="status-glyph" data-state={state}>
      {kind === "spin" ? (
        <span className="arc sm" />
      ) : kind === "done" ? (
        <span className="sglyph">
          <Icon name="check" />
        </span>
      ) : kind === "pause" ? (
        <span className="sglyph">
          <Icon name="pause" />
        </span>
      ) : (
        <span className={cx("sglyph", kind)} />
      )}
    </span>
  );
}

export function ThreadChip({
  title,
  state,
  active,
  status,
  screen,
  inverted,
  onClick,
}: {
  title: string;
  state?: string;
  active?: boolean;
  status: string;
  screen?: ReactNode;
  inverted?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("tc", inverted && "inv")}
      onClick={onClick}
      data-testid="thread-chip"
      style={{ textAlign: "left", width: "100%" }}
    >
      {!inverted && <span className="th">{screen}</span>}
      <span className="tx">
        <span className="ttl">
          {state && !inverted && <StatusGlyph state={state} active={active} />}
          <b>{title}</b>
        </span>
        <small>{status}</small>
      </span>
      <Icon name="chevR" size="s" />
    </button>
  );
}

export function MachineCard({
  name,
  state,
  subtitle,
  screen,
  selected,
  onClick,
}: {
  name: string;
  state: "work" | "idle" | "off";
  subtitle: string;
  screen?: ReactNode;
  selected?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("mcard", selected && "sel")}
      onClick={onClick}
      data-testid="machine-card"
      style={{ textAlign: "left" }}
    >
      <div className={cx("face", state === "off" && "off")}>
        {screen ?? <span className="t-fn l3">{state === "off" ? "Asleep" : "Idle"}</span>}
      </div>
      <div className="t">
        <StatusMark kind={state === "work" ? "dot" : state === "idle" ? "idle" : "off"} />
        <b>{name}</b>
      </div>
      <small>{subtitle}</small>
    </button>
  );
}

export function ProjectCard({
  name,
  status,
  needsYou,
  strip,
  onClick,
}: {
  name: string;
  status: string;
  needsYou: number;
  strip: ReactNode[];
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className="pcard"
      onClick={onClick}
      style={{ textAlign: "left", width: "100%" }}
      data-testid="project-card"
    >
      <span className="row">
        <b className="t-t3">{name}</b>
        <span className="sp" />
        {needsYou > 0 && <span className="badge">{needsYou}</span>}
      </span>
      <span className="strip">
        {[0, 1, 2].map((i) => (
          <span key={i} className="scr" style={{ background: "var(--bg3)" }}>
            {strip[i]}
          </span>
        ))}
      </span>
      <small className="t-sub l2">{status}</small>
    </button>
  );
}

export function LibraryTile({
  name,
  kind,
  thread,
  preview,
  onClick,
}: {
  name: string;
  kind: string;
  thread: string;
  preview?: string;
  onClick?: () => void;
}) {
  const label = kind === "pr" ? "PR" : (name.split(".").pop() ?? kind).toUpperCase().slice(0, 4);
  return (
    <button
      type="button"
      className="mcard"
      onClick={onClick}
      style={{ textAlign: "left" }}
      data-testid="library-tile"
    >
      <div className="face">
        {preview ? (
          <img src={preview} alt="" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
        ) : (
          <span className="t-t3 l3 mono">{label}</span>
        )}
      </div>
      <div className="t">
        <b>{name}</b>
      </div>
      <small>{thread}</small>
    </button>
  );
}

// ---------- chat ----------

export function CoordinatorMessage({
  time,
  text,
  children,
  who = "Coordinator",
}: {
  time: string;
  text: ReactNode;
  children?: ReactNode;
  who?: string;
}) {
  return (
    <div className="col" style={{ gap: 8 }} data-testid="coordinator-message">
      <div className="who">
        <b>{who}</b> {time}
      </div>
      {text && <div className="ctext">{text}</div>}
      {children}
    </div>
  );
}

export function YouMessage({ text }: { text: string }) {
  return (
    <div className="me" data-testid="you-message">
      {text}
    </div>
  );
}

export function QuietLine({ text }: { text: string }) {
  return (
    <p className="t-fn l2" style={{ textAlign: "center", padding: "4px 0" }} data-testid="quiet-line">
      {text}
    </p>
  );
}

export function ApprovalPointer({
  action,
  thread,
  status,
  onClick,
}: {
  action: string;
  thread: string;
  status?: string;
  onClick?: () => void;
}) {
  const done = status && status !== "pending";
  return (
    <button
      type="button"
      className="tool"
      onClick={onClick}
      data-testid="approval-pointer"
      style={{ width: "100%", textAlign: "left" }}
    >
      <span className="sp">
        {done
          ? status === "allowed"
            ? "Approved"
            : status === "denied"
              ? "Denied"
              : "Expired"
          : "Waiting for approval"}{" "}
        · {action}
        {thread && <span className="l2"> · {thread}</span>}
      </span>
      <Icon name="chevR" size="s" />
    </button>
  );
}

export function BriefPin({
  title = "Morning brief",
  items,
}: {
  title?: string;
  items: { label: string; state: string }[];
}) {
  return (
    <div className="pin" data-testid="brief">
      <b className="t-hl" style={{ fontSize: 14 }}>
        {title}
      </b>
      {items.map((it) => (
        <div key={it.label} className={cx("ck", it.state === "done" && "d", it.state === "now" && "n")}>
          <i>{it.state === "done" && <Icon name="check" size="xs" className="" />}</i>
          {it.label}
        </div>
      ))}
    </div>
  );
}

export function ChecklistPin({ steps }: { steps: { text: string; state: string }[] }) {
  return (
    <div className="pin" data-testid="checklist">
      {steps.map((s, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: steps are positional
        <div key={i} className={cx("ck", s.state === "done" && "d", s.state === "now" && "n")}>
          <i>{s.state === "done" && <Icon name="check" size="xs" />}</i>
          {s.text}
        </div>
      ))}
    </div>
  );
}

export function Composer({
  placeholder = "Message",
  onSend,
  disabled,
}: {
  placeholder?: string;
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
}) {
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const send = async () => {
    const t = draft.trim();
    if (!t || busy) return;
    setBusy(true);
    try {
      await onSend(t);
      setDraft("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      className="composer glass"
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
      <span className="cplus" aria-hidden="true">
        <Icon name="plus" size="s" />
      </span>
      <textarea
        aria-label={placeholder}
        placeholder={placeholder}
        value={draft}
        rows={1}
        disabled={disabled}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey) {
            e.preventDefault();
            void send();
          }
        }}
      />
      {draft.trim() && (
        <button type="submit" className="csend" aria-label="Send" disabled={busy}>
          <Icon name="up" size="s" />
        </button>
      )}
    </form>
  );
}

// ---------- tools and code ----------

export function CodeBlock({
  lines,
  header,
  emphasis,
}: {
  lines: { text: string; kind?: "add" | "del" | "plain" }[];
  header?: ReactNode;
  emphasis?: string;
}) {
  return (
    <div className="code" data-testid="code-block">
      {header && <div className="hd">{header}</div>}
      <div style={{ padding: "8px 0", overflowX: "auto" }}>
        {lines.map((l, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: lines are positional
          <div
            key={i}
            className={cx("ln", l.kind === "add" && "add", l.kind === "del" && "del")}
            style={emphasis && l.text.includes(emphasis) ? { color: "#fff" } : undefined}
          >
            {l.text || " "}
          </div>
        ))}
      </div>
    </div>
  );
}

export function RunLog({
  title,
  status,
  lines,
  onRunAgain,
}: {
  title: string;
  status: string;
  lines: string[];
  onRunAgain?: () => void;
}) {
  return (
    <div className="col" style={{ gap: 12 }} data-testid="run-log">
      <div className="row">
        <div className="col">
          <b className="t-t3">{title}</b>
          <small className="t-fn l2">{status}</small>
        </div>
        <span className="sp" />
        {onRunAgain && <Button label="Run Again" variant="primary" size="large" onClick={onRunAgain} />}
      </div>
      <pre
        className="code mono"
        style={{ margin: 0, padding: 14, whiteSpace: "pre-wrap", color: "var(--l2)" }}
      >
        {lines.join("\n")}
      </pre>
    </div>
  );
}

export function RunRow({ time, result, onClick }: { time: string; result: string; onClick?: () => void }) {
  return (
    <button
      type="button"
      className="mcell"
      onClick={onClick}
      style={{ width: "100%", textAlign: "left" }}
      data-testid="run-row"
    >
      {time}
      <span className="v">{result}</span>
    </button>
  );
}

// ---------- Inbox ----------

export function InboxRow({
  project,
  thread,
  action,
  actionMono,
  consequence,
  age,
  selected,
  open,
  onClick,
}: {
  project: string;
  thread: string;
  action: string;
  actionMono?: boolean;
  consequence: string;
  age: string;
  selected?: boolean;
  open?: { label: string; onClick: () => void };
  onClick?: () => void;
}) {
  return (
    // biome-ignore lint/a11y/useSemanticElements: a row holds a nested Open button
    <div
      role="button"
      tabIndex={0}
      className={cx("irow", selected && "on")}
      onClick={onClick}
      onKeyDown={(e) => e.key === "Enter" && onClick?.()}
      data-testid="inbox-row"
    >
      <div className="m">
        <span>{[project, thread].filter(Boolean).join(" · ")}</span>
        {!open && <span>{age}</span>}
      </div>
      <div className={cx("a", actionMono && "mono")}>{action}</div>
      <div className={cx("c", actionMono === false && "", consequence.match(/^[A-Z0-9-]{4,}$/) && "mono")}>
        {consequence}
      </div>
      {open && (
        <button
          type="button"
          className="mbtn open"
          onClick={(e) => {
            e.stopPropagation();
            open.onClick();
          }}
        >
          {open.label}
        </button>
      )}
    </div>
  );
}

export function InboxGroup({
  title,
  onApproveAll,
  children,
}: {
  title: string;
  onApproveAll?: () => void;
  children: ReactNode;
}) {
  return (
    <div data-testid={`inbox-group-${title.toLowerCase().replace(/\s/g, "-")}`}>
      <div className="ihd">
        {title}
        {onApproveAll && (
          <button type="button" className="ihd-a" onClick={onApproveAll}>
            Approve All
          </button>
        )}
      </div>
      <div className="igrp">{children}</div>
    </div>
  );
}

/** Shortens text in the middle ("git push … main"), keeping both ends readable. */
export function middle(text: string, max: number): string {
  if (text.length <= max) return text;
  const head = Math.ceil((max - 1) * 0.6);
  return `${text.slice(0, head)}…${text.slice(text.length - (max - 1 - head))}`;
}

export function ActionHero({
  label,
  amount,
  command,
  what,
  meta,
}: {
  label: string;
  amount?: string;
  command?: string;
  what: string;
  meta: string;
}) {
  return (
    <div className="ihero" data-testid="action-hero">
      <span className="lab">{label}</span>
      {amount && <span className="amt">{amount}</span>}
      {command && (
        <span className="cmd mono" title={command}>
          {middle(command, 64)}
        </span>
      )}
      {what && <span className="what">{what}</span>}
      <span className="meta">{meta}</span>
    </div>
  );
}

/** Press and hold to approve; progress fills over `ms`, then onConfirm runs (the passkey prompt follows). */
export function HoldButton({
  label = "Hold to Approve",
  ms = 900,
  onConfirm,
  disabled,
}: {
  label?: string;
  ms?: number;
  onConfirm: () => void;
  disabled?: boolean;
}) {
  const [p, setP] = useState(0);
  const timer = useRef<number | null>(null);
  const start = useRef(0);
  const stop = () => {
    if (timer.current) cancelAnimationFrame(timer.current);
    timer.current = null;
    setP((x) => (x >= 1 ? x : 0));
  };
  const tick = () => {
    const v = Math.min(1, (performance.now() - start.current) / ms);
    setP(v);
    if (v >= 1) {
      timer.current = null;
      onConfirm();
      return;
    }
    timer.current = requestAnimationFrame(tick);
  };
  useEffect(() => () => stop(), []);
  useEffect(() => {
    if (p >= 1) {
      const t = setTimeout(() => setP(0), 1200);
      return () => clearTimeout(t);
    }
  }, [p]);
  return (
    <button
      type="button"
      className="mbtn pri lg hold"
      disabled={disabled}
      data-testid="hold-to-approve"
      onPointerDown={() => {
        if (disabled) return;
        start.current = performance.now();
        timer.current = requestAnimationFrame(tick);
      }}
      onPointerUp={stop}
      onPointerLeave={stop}
      onKeyDown={(e) => {
        if ((e.key === "Enter" || e.key === " ") && !timer.current) {
          start.current = performance.now();
          timer.current = requestAnimationFrame(tick);
        }
      }}
      onKeyUp={stop}
    >
      <span className="f" style={{ width: `${p * 100}%` }} />
      <span style={{ position: "relative" }}>{p > 0 && p < 1 ? "Keep Holding" : label}</span>
    </button>
  );
}

// ---------- settings bits ----------

export function LeaseBar({ remaining, label }: { remaining: number; label: string }) {
  return (
    <div className="col" style={{ gap: 6 }}>
      <span className="t-fn l2">{label}</span>
      <div className="pbar">
        <i style={{ width: `${Math.max(0, Math.min(1, remaining)) * 100}%` }} />
      </div>
    </div>
  );
}

export function ScheduleRow({
  name,
  nextRun,
  lastResult,
  on,
  selected,
  onToggle,
  onClick,
}: {
  name: string;
  nextRun: string;
  lastResult: string;
  on: boolean;
  selected?: boolean;
  onToggle: (on: boolean) => void;
  onClick: () => void;
}) {
  return (
    // biome-ignore lint/a11y/useSemanticElements: a row holds a nested toggle
    <div
      role="button"
      tabIndex={0}
      className={cx("mrow", selected && "on")}
      onClick={onClick}
      onKeyDown={(e) => e.key === "Enter" && onClick()}
      data-testid="schedule-row"
    >
      <div className="col sp" style={{ minWidth: 0 }}>
        <b>{name}</b>
        <small>{[nextRun, lastResult].filter(Boolean).join(" · ")}</small>
      </div>
      {/* biome-ignore lint/a11y/noStaticElementInteractions: stops the row click */}
      <span onClick={(e) => e.stopPropagation()} onKeyDown={(e) => e.stopPropagation()}>
        <Toggle on={on} onChange={onToggle} label={`${name} on`} />
      </span>
    </div>
  );
}

export function ScheduleDetail({ children }: { children: ReactNode }) {
  return (
    <div className="col" style={{ gap: 18 }}>
      {children}
    </div>
  );
}

export function Sheet({
  title,
  children,
  onClose,
  steps,
  detent = "large",
}: {
  title: string;
  children: ReactNode;
  onClose: () => void;
  steps?: { count: number; current: number };
  detent?: "partial" | "large";
}) {
  useEffect(() => {
    const k = (e: globalThis.KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  return (
    <>
      {/* biome-ignore lint/a11y/noStaticElementInteractions: backdrop closes the sheet */}
      <div className="mdim" onClick={onClose} onKeyDown={() => {}} />
      <div
        className={cx("msheet", detent === "partial" && "part")}
        role="dialog"
        aria-label={title}
        aria-modal="true"
      >
        <div className="row">
          <b className="t-hl" style={{ fontSize: 15 }}>
            {title}
          </b>
          <span className="sp" />
          {steps && <StepDots count={steps.count} current={steps.current} />}
        </div>
        {children}
      </div>
    </>
  );
}

export function Toast({ text, action, onAction }: { text: string; action?: string; onAction?: () => void }) {
  return (
    <div className="hud glass toast" role="status" data-testid="toast">
      {text}
      {action && (
        <button type="button" className="mbtn" onClick={onAction}>
          {action}
        </button>
      )}
    </div>
  );
}

export { cx };
