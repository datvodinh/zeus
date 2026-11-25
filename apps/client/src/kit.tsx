// Mac-board building blocks (tbar, glass groups, grouped cells, popups) shared by the screens.
import type { ThreadView, ThreadVm } from "@app/client";
import { Icon, type IconName, LiveScreen } from "@app/ui";
import { type ReactNode, useEffect, useState } from "react";
import { navigate, useScreen, useView, useWide } from "./lib.tsx";

export function lastTerminal(tv: ThreadView): { caption: string; lines: string[] } {
  for (let i = tv.items.length - 1; i >= 0; i--) {
    const it = tv.items[i];
    if (it?.type !== "tool" || it.native.startsWith("mcp__")) continue;
    let cmd = it.title;
    try {
      cmd = (JSON.parse(it.input || "{}") as { command?: string }).command ?? it.title;
    } catch {}
    const out = (it.output || it.content.map((c) => c.text).join("\n")).trimEnd().split("\n").slice(-7);
    return {
      caption: `${it.status === "in_progress" || it.status === "pending" ? "Running" : "Ran"} ${cmd}`.slice(
        0,
        60,
      ),
      lines: out,
    };
  }
  return { caption: "", lines: [] };
}

export function TerminalFace({
  term,
  busy,
  small,
}: {
  term: { caption: string; lines: string[] };
  busy?: boolean;
  small?: boolean;
}) {
  return (
    <div className="scr" style={{ borderRadius: small ? 10 : 12 }} data-testid="terminal-face">
      <div className="term" style={{ gap: 2, padding: "4%", overflow: "hidden" }}>
        {term.lines.map((l, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: lines are positional
          <span
            key={i}
            className="mono"
            style={{
              fontSize: small ? 8 : 10,
              lineHeight: small ? "11px" : "14px",
              color: "var(--l2)",
              whiteSpace: "pre",
              overflow: "hidden",
            }}
          >
            {l}
          </span>
        ))}
      </div>
      {!small && <span className="cap">{term.caption}</span>}
      {busy && (
        <span className="spin" style={{ position: "absolute", right: 8, top: 8 }} data-testid="face-spin" />
      )}
    </div>
  );
}

/** The toolbar. On a phone: a nav row of round glass buttons with the title centered, or (large) the iOS large title below it. */
export function Tbar({
  title,
  left,
  right,
  sub,
  large,
  center,
}: {
  title: ReactNode;
  left?: ReactNode;
  right?: ReactNode;
  sub?: ReactNode;
  large?: boolean;
  /** Mac width only: a control centered in the toolbar (the project tabs). */
  center?: ReactNode;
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
      {center}
      {right}
    </div>
  );
}

export const projectPages = ["Chat", "Threads", "Schedules", "Library"] as const;
export type ProjectPage = (typeof projectPages)[number];

/** A project's own pages, a segmented control centered in the toolbar (sidebar spec v2.1). Mac width only. */
export function ProjectTabs({ project, on }: { project: string; on: ProjectPage }) {
  return (
    <span className="ptabs glass" role="tablist" aria-label="Project" data-testid="project-tabs">
      {projectPages.map((x) => (
        <a
          key={x}
          href={projectPath(project, x)}
          role="tab"
          aria-selected={x === on}
          className={x === on ? "on" : ""}
          onClick={(e) => {
            e.preventDefault();
            navigate(projectPath(project, x));
          }}
          data-testid={`ptab-${x.toLowerCase()}`}
        >
          {x}
        </a>
      ))}
    </span>
  );
}

export function projectPath(project: string, page: ProjectPage): string {
  return page === "Chat" ? `/p/${project}` : `/p/${project}/${page.toLowerCase()}`;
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

/** The "…" menu: a glass button that opens a short list of actions under it. */
export function MoreMenu({
  items,
  testId,
  icon = "more",
  label = "More",
  minWidth,
}: {
  items: { label: string; onClick: () => void; testId?: string; checked?: boolean }[];
  testId?: string;
  icon?: IconName;
  label?: string;
  minWidth?: number;
}) {
  const [open, setOpen] = useState(false);
  const [hover, setHover] = useState(-1);
  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    const t = setTimeout(() => window.addEventListener("click", close), 0);
    return () => {
      clearTimeout(t);
      window.removeEventListener("click", close);
    };
  }, [open]);
  return (
    <span style={{ position: "relative" }}>
      <Mg items={[{ icon, label, on: open, onClick: () => setOpen(!open), testId }]} />
      {open && (
        <div
          className="mmenu"
          role="menu"
          style={{ right: 0, top: "calc(100% + 6px)", minWidth }}
          data-testid="more-menu"
        >
          {items.map((it, i) => (
            <div
              key={it.label}
              role="menuitem"
              tabIndex={-1}
              className={hover === i ? "on" : undefined}
              onMouseEnter={() => setHover(i)}
              onMouseLeave={() => setHover(-1)}
              onClick={() => {
                setOpen(false);
                it.onClick();
              }}
              data-testid={it.testId}
              aria-checked={it.checked}
            >
              {it.checked !== undefined && (
                <span style={{ width: 14, display: "inline-flex" }}>
                  {it.checked && <Icon name="check" size="xs" />}
                </span>
              )}
              {it.label}
            </div>
          ))}
        </div>
      )}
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

/** A thread's face: its screen (live while a turn runs, its last frame held between turns), a code thread's last
 * terminal output, otherwise a state mark. The spinner and LIVE show only while a turn runs. Keeps the thread stream
 * while shown. */
export function ThreadFace({ thread, live = true }: { thread: ThreadVm; live?: boolean }) {
  const tv = useView([`thread:${thread.id}`], (c) => c.core.thread(thread.id));
  const v = tv.screen;
  const turn = thread.active && thread.state === "working";
  const frame = useScreen(v?.run, live && !!v?.live);
  if (thread.state === "paused") return <Icon name="pause" size="l" />;
  if (v && (frame || !v.live))
    return (
      <LiveScreen
        src={frame?.url}
        video={frame?.video}
        live={turn && !!v.live && !!frame}
        frozen={!thread.active}
      />
    );
  const term = lastTerminal(tv);
  if (term.caption && thread.state !== "done") return <TerminalFace term={term} busy={turn} small />;
  if (thread.state === "working") return turn ? <span className="spin" /> : null;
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

// OpenSignIn jumps to the Inbox Sign In item a thread waits on.
export function OpenSignIn({ t }: { t: ThreadVm }) {
  if (t.state !== "needs_you" || !t.signIn) return null;
  return (
    <button
      type="button"
      className="chip pri"
      onClick={(e) => {
        e.stopPropagation();
        navigate(`/inbox/${encodeURIComponent(t.signIn)}`);
      }}
      data-testid="open-sign-in"
    >
      Open Sign In
    </button>
  );
}

/** The toolbar filter button (line.3.horizontal.decrease): a menu of the options with a check on the current one. */
export function FilterMenu<T extends string>({
  options,
  value,
  onChange,
}: {
  options: readonly T[];
  value: T;
  onChange: (v: T) => void;
}) {
  return (
    <MoreMenu
      icon="filter"
      label="Filter"
      testId="filter"
      minWidth={160}
      items={options.map((o) => ({
        label: o,
        checked: o === value,
        onClick: () => onChange(o),
        testId: `filter-${o.toLowerCase()}`,
      }))}
    />
  );
}
