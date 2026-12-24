import { type ReactNode, useState } from "react";
import { CopyIcon } from "../../components/form/CopyButton.tsx";
import { Lines } from "../../components/git/Lines.tsx";
import { type Line, patchLines } from "../../lib/git.ts";
import type { Tool } from "./group.ts";
import { StepPicture } from "./StepPicture.tsx";
import type { StepProps } from "./StepRow.tsx";
import { commandOf, isRunning, kindOf, objectOf, outputOf, pathOf } from "./words.ts";

const TAIL = 14;

const linesOf = (text: string) => (text.trim() ? text.replace(/\n+$/, "").split("\n") : []);

export function StepBody({ entry, step, live, thread }: StepProps) {
  if (entry.kind === "thought")
    return (
      <div className="step-body thought" data-testid="call-page">
        <p>{entry.text}</p>
      </div>
    );
  const runs = live.inTurn && isRunning(entry.tool);
  return (
    <div className="step-body" data-testid="call-page">
      {step?.hasPicture && <StepPicture thread={thread} step={step} />}
      <Body tool={entry.tool} runs={runs} />
      {step?.why && <p className="step-note">{step.why}</p>}
      {entry.hosts.map((h) => (
        <p key={h} className="step-note" data-testid="call-host">
          Reached {h}
        </p>
      ))}
    </div>
  );
}

function Body({ tool, runs }: { tool: Tool; runs: boolean }) {
  const diffs = tool.content.filter((c) => c.type === "diff");
  if (diffs.length)
    return diffs.map((d) => (
      <div key={d.path} className="step-file" data-testid="call-diff">
        {diffs.length > 1 && <b className="t-small one">{d.path}</b>}
        <Changed diff={d.diff} />
      </div>
    ));
  const out = outputOf(tool);
  switch (kindOf(tool)) {
    case "read":
      return <FileText path={pathOf(tool)} text={out} />;
    case "execute":
      return <Printed head={commandOf(tool)} sign="$" text={out} runs={runs} />;
    case "search":
    case "fetch":
      return <Printed head={objectOf(tool)} text={out} runs={runs} />;
    case "computer":
      return out.trim() ? <Printed text={out} runs={runs} /> : null;
    default:
      return <Printed head={pretty(tool.input)} text={out} runs={runs} />;
  }
}

function Printed({
  head = "",
  sign,
  text,
  runs,
}: {
  head?: string;
  sign?: string;
  text: string;
  runs: boolean;
}) {
  const [all, setAll] = useState(false);
  const lines = linesOf(text);
  const cut = !all && lines.length > TAIL + 2;
  const seen = cut ? lines.slice(-TAIL) : lines;
  if (!head && !lines.length) return null;
  return (
    <div className="cmd">
      {head && (
        <div className="head" data-testid="call-command">
          {sign && <i>{sign} </i>}
          {head}
          <CopyIcon text={head} />
        </div>
      )}
      {(lines.length > 0 || runs) && (
        <div className="out" data-testid="call-output">
          {cut && <ShowAll n={lines.length} onClick={() => setAll(true)} />}
          {seen.map((l, i) => (
            <div key={i} className="ol">
              {l || " "}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

const numbered = /^\s*(\d+)[→\t](.*)$/;

function FileText({ path, text }: { path: string; text: string }) {
  const [all, setAll] = useState(false);
  const read = linesOf(text);
  const parts = read.map((l) => numbered.exec(l));
  const counted = parts.length > 0 && parts.every(Boolean);
  const lines: Line[] = read.map((l, i) => {
    const n = counted ? Number(parts[i]?.[1]) : 0;
    return { kind: "same", old: n, new: n, text: counted ? (parts[i]?.[2] ?? "") : l };
  });
  const cut = !all && lines.length > TAIL + 2;
  return (
    <div className="step-file" data-testid="call-file">
      <b className="t-small one">{path}</b>
      <Lines lines={cut ? lines.slice(0, TAIL) : lines} plain={!counted} />
      {cut && <ShowAll n={lines.length} onClick={() => setAll(true)} />}
    </div>
  );
}

function Changed({ diff }: { diff: string }): ReactNode {
  const [all, setAll] = useState(false);
  const lines = patchLines(
    diff
      .split("\n")
      .filter((l) => !l.startsWith("+++") && !l.startsWith("---"))
      .join("\n"),
  );
  const cut = !all && lines.length > 2 * TAIL + 2;
  return (
    <>
      <Lines lines={cut ? lines.slice(0, 2 * TAIL) : lines} plain={!diff.includes("@@")} />
      {cut && <ShowAll n={lines.length} onClick={() => setAll(true)} />}
    </>
  );
}

function ShowAll({ n, onClick }: { n: number; onClick: () => void }) {
  return (
    <button type="button" className="show-all" onClick={onClick} data-testid="call-all">
      Show All {n} Lines
    </button>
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
