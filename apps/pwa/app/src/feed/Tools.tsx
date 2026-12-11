import type { ContentVm, Item } from "@app/client";
import { CodeBlock, Icon } from "@app/ui";
import { useState } from "react";

type Tool = Extract<Item, { type: "tool" }>;

const isCmd = (t: Tool) => t.category === "execute" || t.native === "Bash" || t.native === "shell";

function toolTitle(t: Tool): string {
  if (isCmd(t)) {
    try {
      const inp = JSON.parse(t.input || "{}") as { command?: string };
      if (inp.command) return inp.command;
    } catch {}
  }
  return t.title || t.native;
}

function diffStat(c: ContentVm): string {
  let a = 0;
  let d = 0;
  for (const l of c.diff.split("\n")) {
    if (l.startsWith("+") && !l.startsWith("+++")) a++;
    else if (l.startsWith("-") && !l.startsWith("---")) d++;
  }
  return `+${a} −${d}`;
}

function toolResult(t: Tool): string {
  if (t.status === "pending" || t.status === "in_progress") return "Running";
  const diff = t.content.find((c) => c.type === "diff");
  if (diff) return diffStat(diff);
  if (isCmd(t)) {
    const out = t.output || t.content.map((c) => c.text).join("\n");
    const m = /(\d+) (failed|passed)/.exec(out);
    if (m) return `${m[1]} ${m[2]}`;
    return t.exitCode ? `exit ${t.exitCode}` : t.status === "failed" ? "failed" : "";
  }
  return t.status === "failed" ? "failed" : "";
}

/** Consecutive tool calls in a thread, folded into one row that opens to their output. */
export function ToolGroup({ tools }: { tools: Tool[] }) {
  const [open, setOpen] = useState(false);
  const cmds = tools.filter(isCmd).length;
  const first = tools[0];
  if (!first) return null;
  const label =
    tools.length === 1 ? (
      isCmd(first) ? (
        <span className="mono">{toolTitle(first)}</span>
      ) : (
        toolTitle(first)
      )
    ) : cmds === tools.length ? (
      `Ran ${tools.length} commands`
    ) : (
      `Used ${tools.length} tools`
    );
  const last = tools.at(-1) ?? first;
  const res = toolResult(last);
  return (
    <>
      <button
        type="button"
        className="tool"
        onClick={() => setOpen(!open)}
        style={{ width: "100%", textAlign: "left", fontSize: 13 }}
        aria-expanded={open}
        data-calls={tools.map((t) => t.id).join(" ")}
        data-testid="tool"
      >
        <span
          style={{
            flex: 1,
            minWidth: 0,
            overflow: "hidden",
            textOverflow: "ellipsis",
            whiteSpace: "nowrap",
          }}
        >
          {label}
        </span>
        {tools.length > 1 && <span className="mono t-c1 l2">{toolTitle(last).slice(0, 40)}</span>}
        {res && <span className={`t-c1 ${/failed|exit/.test(res) ? "red" : "l2"}`}>{res}</span>}
        <Icon name={open ? "chevD" : "chevR"} size="xs" />
      </button>
      {open && tools.map((t) => <ToolBody key={t.id} t={t} several={tools.length > 1} />)}
    </>
  );
}

function ToolBody({ t, several }: { t: Tool; several: boolean }) {
  const diffs = t.content.filter((c) => c.type === "diff");
  const text = diffs.length
    ? ""
    : t.output ||
      t.content
        .filter((c) => c.type !== "diff")
        .map((c) => c.text)
        .join("\n");
  return (
    <div className="col" style={{ gap: 8 }} data-testid="tool-body">
      {several && (
        <div className="tool" style={{ fontSize: 13 }}>
          <span className={isCmd(t) ? "mono" : ""} style={{ flex: 1 }}>
            {toolTitle(t)}
          </span>
          <span className="t-c1 l2">{toolResult(t)}</span>
        </div>
      )}
      {diffs.map((d) => (
        <CodeBlock
          key={d.path}
          header={
            <>
              {d.path}
              <span className="sp" />
              {diffStat(d)}
            </>
          }
          lines={d.diff
            .split("\n")
            .filter((l) => !l.startsWith("+++") && !l.startsWith("---") && !l.startsWith("@@"))
            .map((l) => ({
              text: l.slice(1) ? ` ${l.slice(1)}` : "",
              kind: l.startsWith("+") ? "add" : l.startsWith("-") ? "del" : "plain",
            }))}
        />
      ))}
      {text.trim() && (
        <CodeBlock
          lines={text
            .trimEnd()
            .split("\n")
            .slice(-200)
            .map((l) => ({ text: l }))}
        />
      )}
    </div>
  );
}
