import type { ThreadView } from "@app/client";

// Mac-board building blocks (tbar, glass groups, grouped cells, popups) shared by the screens.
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
