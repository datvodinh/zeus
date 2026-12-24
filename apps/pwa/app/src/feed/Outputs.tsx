import type { OutputVm, PullVm } from "@app/client";
import { cx } from "@app/ui";
import { trail } from "../components/files/words.ts";
import { filePath } from "../lib/fileOpen.ts";
import { count } from "../lib/format.ts";
import { counts, pullWords } from "../lib/git.ts";
import { navigate } from "../lib/router.ts";
import type { At } from "./at.ts";

export function outputPlace(o: OutputVm, project: string): { href: string; from: string } {
  const run = /^schedule:([^:]+):(.+)$/.exec(o.url);
  if (run) return { href: `/p/${project}/schedules/${run[1]}/runs/${run[2]}`, from: "Schedule" };
  const file = /^project:(.+)$/.exec(o.url)?.[1];
  if (file) return { href: filePath(project, file), from: trail(file) };
  return { href: o.url, from: hostOf(o.url) };
}

const pathOf = (url: string) => url.replace(/^https?:\/\/[^/]+/, "").toLowerCase();

const pullOf = (o: OutputVm, pulls: PullVm[]) =>
  o.kind === "pr"
    ? pulls.find((p) => p.url === o.url || `/${p.repo}/pull/${p.number}` === pathOf(o.url))
    : undefined;

const hostOf = (url: string) => /^https?:\/\/([^/]+)/.exec(url)?.[1] ?? "";

export function Outputs({ outputs, at }: { outputs: OutputVm[]; at: At }) {
  const shown = at.inThread ? outputs.filter((o) => !pullOf(o, at.pulls)?.thread) : outputs;
  if (!shown.length) return null;
  return (
    <div className="card group">
      {shown.map((o) => {
        const p = pullOf(o, at.pulls);
        return p ? (
          <PullRow key={o.id || o.name} p={p} base={at.base} />
        ) : (
          <OutputRow key={o.id || o.name} o={o} project={at.project} />
        );
      })}
    </div>
  );
}

function OutputRow({ o, project }: { o: OutputVm; project: string }) {
  const { href, from } = outputPlace(o, project);
  const inside = href.startsWith("/p/");
  const words = (
    <>
      <span className="w t-strong one">{o.name}</span>
      {from && <span className="w t-sub t2 one">{from}</span>}
    </>
  );
  if (!href)
    return (
      <div className="thread" data-testid="output-chip">
        {words}
      </div>
    );
  return (
    <a
      className="thread rowpress"
      href={href}
      target={inside ? undefined : "_blank"}
      rel="noreferrer"
      onClick={(e) => {
        if (!inside) return;
        e.preventDefault();
        navigate(href);
      }}
      data-testid="output-chip"
    >
      {words}
    </a>
  );
}

export function PullRow({ p, base }: { p: PullVm; base: string }) {
  const change = counts(p);
  return (
    <button
      type="button"
      className="thread rowpress"
      onClick={() => navigate(`${base}/pr/${p.repo}/${p.number}`)}
      data-testid="pull-row"
      data-state={p.state}
    >
      <span className="w t-strong one">{p.title || `Pull request #${p.number}`}</span>
      <span className={cx("r t-sub num", !!change && "mid")}>{change}</span>
      <span className="w t-sub t2 one">{pullWords(p)}</span>
    </button>
  );
}

export function ChangeRows({ at }: { at: At }) {
  const t = at.thread;
  if (!t) return null;
  const opened = at.pulls.filter((p) => p.thread === t.id);
  if (!opened.length && !t.changes.files) return null;
  return (
    <div className="card group" data-testid="git-row">
      {opened.map((p) => (
        <PullRow key={`${p.repo}#${p.number}`} p={p} base={at.base} />
      ))}
      {!opened.length && (
        <button
          type="button"
          className="thread rowpress"
          onClick={() => navigate(`/t/${t.id}/changes`)}
          data-testid="changes-chip"
        >
          <span className="w t-strong one">What changed</span>
          <span className="r mid t-sub num">{counts(t.changes)}</span>
          <span className="w t-sub t2 one">{count(t.changes.files, "file")}</span>
        </button>
      )}
    </div>
  );
}
