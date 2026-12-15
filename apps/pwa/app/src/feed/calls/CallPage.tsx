import type { StepRowVm } from "@app/client";
import type { ReactNode } from "react";
import { CopyButton } from "../CopyButton.tsx";
import type { Entry, Tool } from "./group.ts";
import { commandOf, diffStat, isRunning, kindOf, objectOf, outputOf, pathOf } from "./words.ts";

function Section({ title, extra, children }: { title: ReactNode; extra?: ReactNode; children: ReactNode }) {
  return (
    <section className="csec">
      <div className="h">
        {title}
        {extra}
      </div>
      {children}
    </section>
  );
}

const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

const linesOf = (text: string) => text.replace(/\n+$/, "").split("\n");

/** What a call printed, a line at a time; a cursor waits under it while the call runs. */
function Output({ title, text, running }: { title: string; text: string; running: boolean }) {
  const lines = text.trim() ? linesOf(text) : [];
  if (!lines.length && !running) return null;
  return (
    <Section title={<span>{title}</span>} extra={<span className="n">{plural(lines.length, "line")}</span>}>
      <div className="cblk out" data-testid="call-output">
        {lines.map((l, i) => (
          <div key={i} className="ol">
            {l || " "}
          </div>
        ))}
        {running && (
          <div className="ol">
            <span className="ccur" />
          </div>
        )}
      </div>
    </Section>
  );
}

function Diff({ path, diff }: { path: string; diff: string }) {
  const rows = linesOf(diff).filter((l) => !l.startsWith("+++") && !l.startsWith("---"));
  return (
    <Section
      title={<span className="pth">{path}</span>}
      extra={<span className="n mono">{diffStat(diff)}</span>}
    >
      <div className="cdif" data-testid="call-diff">
        {rows.map((l, i) =>
          l.startsWith("@@") ? (
            <div key={i} className="dh">
              {l}
            </div>
          ) : (
            <div key={i} className={l.startsWith("+") ? "dr add" : l.startsWith("-") ? "dr del" : "dr"}>
              <span className="sg">{l.startsWith("+") ? "+" : l.startsWith("-") ? "−" : ""}</span>
              {l.slice(1) || " "}
            </div>
          ),
        )}
      </div>
    </Section>
  );
}

const numbered = /^\s*(\d+)[→\t](.*)$/;

/** A file as it was read: the tool's own line numbers move to the gutter when every line has one. */
function FileText({ path, text }: { path: string; text: string }) {
  const lines = text.trim() ? linesOf(text) : [];
  const parts = lines.map((l) => numbered.exec(l));
  const gutter = lines.length > 0 && parts.every(Boolean);
  const first = parts[0]?.[1];
  const last = parts.at(-1)?.[1];
  return (
    <Section
      title={<span className="pth">{path}</span>}
      extra={<span className="n">{plural(lines.length, "line")}</span>}
    >
      <div className="cdif" data-testid="call-file">
        {lines.map((l, i) => (
          <div key={i} className="dr">
            {gutter && <span className="ln">{parts[i]?.[1]}</span>}
            {(gutter ? parts[i]?.[2] : l) || " "}
          </div>
        ))}
      </div>
      {gutter && first && last && (
        <p className="cmore">
          Lines {first}–{last}
        </p>
      )}
    </Section>
  );
}

function pretty(input: string): string {
  try {
    const v: unknown = JSON.parse(input);
    return v && typeof v === "object" && Object.keys(v).length ? JSON.stringify(v, null, 2) : "";
  } catch {
    return input;
  }
}

function CallBody({ tool, hosts, running }: { tool: Tool; hosts: string[]; running: boolean }) {
  const kind = kindOf(tool);
  const diffs = tool.content.filter((c) => c.type === "diff");
  const out = outputOf(tool);
  const what = kind === "execute" ? commandOf(tool) : objectOf(tool);
  const label: Record<string, string> = { execute: "Command", search: "Search", fetch: "Address" };
  const notes = hosts.map((h) => (
    <p key={h} className="cnote" data-testid="call-host">
      Reached {h}
    </p>
  ));
  if (diffs.length)
    return (
      <>
        {diffs.map((d) => (
          <Diff key={d.path} path={d.path} diff={d.diff} />
        ))}
        {notes}
      </>
    );
  if (kind === "read")
    return (
      <>
        <FileText path={pathOf(tool) || tool.title} text={out} />
        {notes}
      </>
    );
  const input = label[kind] ? "" : pretty(tool.input);
  return (
    <>
      {what && (
        <Section title={<span>{label[kind]}</span>} extra={<CopyButton text={what} />}>
          <div className="cblk" data-testid="call-command">
            {what}
          </div>
        </Section>
      )}
      {input && (
        <Section title={<span>Input</span>}>
          <div className="cblk">{input}</div>
        </Section>
      )}
      <Output title={kind === "search" ? "Results" : "Output"} text={out} running={running} />
      {notes}
    </>
  );
}

/** One call's page: what it ran and printed, the lines it changed or read, or a thought's words. */
export function CallPage({ entry, step, inTurn }: { entry: Entry; step?: StepRowVm; inTurn: boolean }) {
  return (
    <div className="cpage" data-testid="call-page">
      {entry.kind === "thought" ? (
        <p className="ctht">{entry.text}</p>
      ) : (
        <>
          <CallBody tool={entry.tool} hosts={entry.hosts} running={inTurn && isRunning(entry.tool)} />
          {step?.why && <p className="cnote">{step.why}</p>}
        </>
      )}
    </div>
  );
}
