// Mac-board building blocks (tbar, glass groups, grouped cells, popups) shared by the screens.
import type { ThreadVm } from "@app/client";
import { Icon, type IconName, LiveScreen } from "@app/ui";
import type { ReactNode } from "react";
import { navigate, useScreen, useView, useWide } from "./lib.tsx";

/** The toolbar. On a phone: a nav row of round glass buttons with the title centered, or (large) the iOS large title below it. */
export function Tbar({
  title,
  left,
  right,
  sub,
  large,
}: {
  title: ReactNode;
  left?: ReactNode;
  right?: ReactNode;
  sub?: ReactNode;
  large?: boolean;
}) {
  const wide = useWide();
  if (!wide)
    return (
      <>
        <div className="nav pnav">
          {!large && (
            <div className="ttl">
              <span className="t-hl" data-testid="title">
                {title}
              </span>
              {sub && (
                <small className="l2" style={{ fontSize: 12, lineHeight: "15px" }}>
                  {sub}
                </small>
              )}
            </div>
          )}
          {left}
          <span className="sp" />
          {right}
        </div>
        {large && (
          <div className="lt">
            <div className="t-lt" data-testid="title">
              {title}
            </div>
          </div>
        )}
      </>
    );
  return (
    <div className="tbar">
      {left}
      <span className="tt">
        <b data-testid="title">{title}</b>
        {sub && <small>{sub}</small>}
      </span>
      <span className="sp" />
      {right}
    </div>
  );
}

export function Back({ to, label = "Back" }: { to: string | (() => void); label?: string }) {
  return (
    <button
      type="button"
      className="gbtn glass back"
      aria-label={label}
      onClick={() => (typeof to === "string" ? navigate(to) : to())}
    >
      <Icon name="chevL" size="s" />
    </button>
  );
}

/** A round glass icon button (phone nav). */
export function Gb({
  icon,
  label,
  onClick,
  testId,
}: {
  icon: IconName;
  label: string;
  onClick: () => void;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className="gbtn glass"
      aria-label={label}
      title={label}
      onClick={onClick}
      data-testid={testId}
    >
      <Icon name={icon} />
    </button>
  );
}

/** The iOS segmented control (phone filters). */
export function Seg<T extends string>({
  options,
  value,
  onChange,
  testIds,
}: {
  options: readonly T[];
  value: T;
  onChange: (v: T) => void;
  testIds?: (v: T) => string;
}) {
  return (
    <div className="seg" role="tablist">
      {options.map((o) => (
        <button
          type="button"
          role="tab"
          aria-selected={o === value}
          key={o}
          className={o === value ? "on" : ""}
          onClick={() => onChange(o)}
          data-testid={testIds?.(o)}
        >
          {o}
        </button>
      ))}
    </div>
  );
}

export type MgItem = {
  icon?: IconName;
  label: string;
  show?: boolean;
  on?: boolean;
  onClick?: () => void;
  testId?: string;
};

/** A glass toolbar group: icon buttons, or text buttons (show) such as filters. */
export function Mg({ items }: { items: MgItem[] }) {
  return (
    <span className="mg glass">
      {items.map((it) => (
        <button
          type="button"
          key={it.label}
          title={it.label}
          aria-label={it.label}
          aria-pressed={it.on}
          data-testid={it.testId}
          onClick={it.onClick}
          style={it.on === false ? { color: "var(--l2)" } : undefined}
        >
          {it.show || !it.icon ? it.label : <Icon name={it.icon} />}
        </button>
      ))}
    </span>
  );
}

export function SearchField({
  value,
  onChange,
  placeholder = "Search",
}: {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
}) {
  return (
    <label className="mfield glass wide-only">
      <Icon name="search" size="s" />
      <input
        aria-label={placeholder}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        style={{ flex: 1, minWidth: 0 }}
      />
    </label>
  );
}

export function Grp({ head, children, testId }: { head?: string; children: ReactNode; testId?: string }) {
  return (
    <div data-testid={testId}>
      {head && <div className="mh">{head}</div>}
      <div className="mgrp">{children}</div>
    </div>
  );
}

export function MCell({
  label,
  value,
  right,
  onClick,
  testId,
  mono,
}: {
  label: ReactNode;
  value?: ReactNode;
  right?: ReactNode;
  onClick?: () => void;
  testId?: string;
  mono?: boolean;
}) {
  const body = (
    <>
      <span
        className={mono ? "mono" : undefined}
        style={{ minWidth: 0, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}
      >
        {label}
      </span>
      {right ?? (value !== undefined && <span className="v">{value}</span>)}
    </>
  );
  if (onClick)
    return (
      <button
        type="button"
        className="mcell"
        onClick={onClick}
        data-testid={testId}
        style={{ width: "100%", textAlign: "left" }}
      >
        {body}
      </button>
    );
  return (
    <div className="mcell" data-testid={testId}>
      {body}
    </div>
  );
}

export function Check({ on }: { on: boolean }) {
  return (
    <span className="v" style={{ color: "#fff", minWidth: 15 }}>
      {on && <Icon name="check" size="s" />}
    </span>
  );
}

/** A cell that picks one option (check mark on the right). */
export function PickCell({
  label,
  on,
  onPick,
  testId,
}: {
  label: ReactNode;
  on: boolean;
  onPick: () => void;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className="mcell"
      role="radio"
      aria-checked={on}
      onClick={onPick}
      data-testid={testId}
      style={{ width: "100%", textAlign: "left" }}
    >
      <span>{label}</span>
      <Check on={on} />
    </button>
  );
}

export function Popup<T extends string>({
  value,
  options,
  onChange,
  label,
  testId,
}: {
  value: T;
  options: { value: T; label: string }[];
  onChange: (v: T) => void;
  label: string;
  testId?: string;
}) {
  return (
    <span className="popup" style={{ marginLeft: "auto", position: "relative" }}>
      <span style={{ whiteSpace: "nowrap" }}>{options.find((o) => o.value === value)?.label ?? value}</span>
      <select
        aria-label={label}
        value={value}
        onChange={(e) => onChange(e.target.value as T)}
        data-testid={testId}
        style={{ position: "absolute", inset: 0, opacity: 0, width: "100%" }}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      <Icon name="chevD" size="xs" />
    </span>
  );
}

export function Meter({ label, value, pct }: { label: string; value: string; pct: number }) {
  return (
    <div
      className="mcell"
      style={{ flexDirection: "column", alignItems: "stretch", gap: 6, padding: "10px 12px" }}
      data-testid="meter"
    >
      <div className="row">
        <span>{label}</span>
        <span className="sp" />
        <span className="l2">{value}</span>
      </div>
      <div className="pbar">
        <i style={{ width: `${Math.max(0, Math.min(100, pct))}%` }} />
      </div>
    </div>
  );
}

/** Footer row of a sheet: optional left extra, then Back/Cancel and the primary button. */
export function SheetFoot({
  left,
  back,
  onBack,
  primary,
  onPrimary,
  disabled,
  busy,
}: {
  left?: ReactNode;
  back?: string;
  onBack: () => void;
  primary: string;
  onPrimary: () => void;
  disabled?: boolean;
  busy?: boolean;
}) {
  return (
    <div className="row" style={{ gap: 8 }}>
      {left}
      <span className="sp" />
      <button type="button" className="mbtn lg" onClick={onBack}>
        {back ?? "Cancel"}
      </button>
      <button
        type="button"
        className="mbtn pri lg"
        onClick={onPrimary}
        disabled={disabled || busy}
        style={disabled || busy ? { opacity: 0.4 } : undefined}
        data-testid="sheet-primary"
      >
        {primary}
      </button>
    </div>
  );
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="row" style={{ gap: 12, fontSize: 13 }}>
      <span className="l2" style={{ width: 90, textAlign: "right", flex: "none" }}>
        {label}:
      </span>
      {children}
    </label>
  );
}

/** A thread's face: its live screen when it has one, otherwise a state mark. Keeps the thread stream while shown. */
export function ThreadFace({ thread, live = true }: { thread: ThreadVm; live?: boolean }) {
  const v = useView([`thread:${thread.id}`], (c) => c.core.thread(thread.id).screen);
  const frame = useScreen(v?.run, live && !!v?.live);
  if (thread.state === "paused") return <Icon name="pause" size="l" />;
  if (v && (frame || !v.live))
    return <LiveScreen src={frame?.url} video={frame?.video} live={!!v.live && !!frame} />;
  if (thread.state === "working") return <span className="spin" />;
  if (thread.state === "needs_you" || thread.state === "failed") return <Icon name="warn" size="l" />;
  return <Icon name="check" size="l" />;
}

export function stateLine(t: ThreadVm): string {
  if (t.scheduleLabel && (t.state === "done" || t.state === "review_ready"))
    return `Scheduled · ${t.scheduleLabel}`;
  if (t.state === "paused" && t.reason) return `Paused · ${t.reason}`;
  if (t.state === "needs_you") return t.reason || "Needs you";
  if (t.state === "failed") return t.reason || "Failed";
  return (
    t.latest ||
    { working: "Working", review_ready: "Review ready", done: "Done", paused: "Paused" }[t.state as string] ||
    ""
  );
}

export function Empty({ title }: { title: string }) {
  return (
    <div
      className="col"
      style={{
        alignItems: "center",
        justifyContent: "center",
        flex: 1,
        padding: 40,
        color: "var(--l3)",
        fontSize: 15,
      }}
      data-testid="empty"
    >
      {title}
    </div>
  );
}
