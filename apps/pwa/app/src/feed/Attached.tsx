import type { ArtifactRefVm, FileRefVm, OutputVm, PullVm } from "@app/client";
import { cx } from "@app/ui";
import type { ReactNode } from "react";
import { artifactPath, kindIcon, kindWord } from "../components/artifacts/index.ts";
import { FileBox } from "../components/files/FileBox.tsx";
import { iconOf, wordOf } from "../components/files/kind.ts";
import { about, base, line } from "../components/files/words.ts";
import { useView } from "../hooks/useClient.ts";
import { openFile } from "../lib/fileOpen.ts";
import { count } from "../lib/format.ts";
import { counts, pullLine } from "../lib/git.ts";
import { navigate } from "../lib/router.ts";
import type { At } from "./at.ts";

const none: never[] = [];

const pathOf = (url: string) => url.replace(/^https?:\/\/[^/]+/, "").toLowerCase();
const hostOf = (url: string) => /^https?:\/\/([^/]+)/.exec(url)?.[1] ?? "";
const fileOf = (o: OutputVm) => /^project:(.+)$/.exec(o.url)?.[1];

const pullOf = (o: OutputVm, pulls: PullVm[]) =>
  o.kind === "pr"
    ? pulls.find((p) => p.url === o.url || `/${p.repo}/pull/${p.number}` === pathOf(o.url))
    : undefined;

interface AttachedProps {
  at: At;
  outputs?: OutputVm[];
  files?: FileRefVm[];
  artifacts?: ArtifactRefVm[];
}

/** What a message brings along: what was made, then what leads somewhere. */
export function Attached({ at, outputs = none, files = none, artifacts = none }: AttachedProps) {
  const { project } = at;
  const known = useView(artifacts.length ? [`chat:${project}`] : none, (c) =>
    artifacts.length ? c.core.artifacts(project) : none,
  );
  const shown = at.inThread ? outputs.filter((o) => !pullOf(o, at.pulls)?.thread) : outputs;
  const made = shown.filter(fileOf);
  const leads = shown.filter((o) => !fileOf(o));
  return (
    <>
      {artifacts.length + files.length + made.length > 0 && (
        <Boxes along testId="made">
          {artifacts.map((a) => (
            <FileBox
              key={a.name}
              icon={kindIcon(a.kind)}
              name={known.find((x) => x.name === a.name)?.title ?? a.title}
              line={kindWord(a.kind)}
              onClick={() => navigate(artifactPath(project, a.name))}
              testId="artifact-card"
            />
          ))}
          {files.map((f) => (
            <FileBox
              key={f.path}
              icon={iconOf(f.path, f.mime)}
              name={base(f.path)}
              file
              line={about(f)}
              onClick={() => openFile({ project, path: f.path })}
              testId="file-chip"
            />
          ))}
          {made.map((o) => (
            <OutputBox key={o.id || o.name} o={o} project={project} />
          ))}
        </Boxes>
      )}
      {leads.length > 0 && (
        <Boxes>
          {leads.map((o) => {
            const p = pullOf(o, at.pulls);
            return p ? (
              <PullBox key={o.id || o.name} p={p} base={at.base} />
            ) : (
              <OutputBox key={o.id || o.name} o={o} project={project} />
            );
          })}
        </Boxes>
      )}
    </>
  );
}

/** On a phone those that go `along` stand in one row that scrolls. The others go on in the next line everywhere. */
function Boxes({ along, testId, children }: { along?: boolean; testId?: string; children: ReactNode }) {
  return (
    <div className={cx("fboxes", along && "along")} data-testid={testId}>
      <div>{children}</div>
    </div>
  );
}

function OutputBox({ o, project }: { o: OutputVm; project: string }) {
  const file = fileOf(o);
  if (file)
    return (
      <FileBox
        icon={iconOf(file)}
        name={o.name}
        file
        line={wordOf(file)}
        onClick={() => openFile({ project, path: file })}
        testId="output-chip"
      />
    );
  const run = /^schedule:([^:]+):(.+)$/.exec(o.url);
  if (run)
    return (
      <FileBox
        icon="clock"
        name={o.name}
        line="Schedule"
        onClick={() => navigate(`/p/${project}/schedules/${run[1]}/runs/${run[2]}`)}
        testId="output-chip"
      />
    );
  return (
    <FileBox
      icon={o.kind === "pr" ? "pull" : o.url ? "link" : "file"}
      name={o.name}
      line={hostOf(o.url)}
      href={o.url}
      testId="output-chip"
    />
  );
}

function PullBox({ p, base }: { p: PullVm; base: string }) {
  return (
    <FileBox
      icon="pull"
      name={p.title || `Pull request #${p.number}`}
      line={pullLine(p)}
      onClick={() => navigate(`${base}/pr/${p.repo}/${p.number}`)}
      testId="pull-row"
      state={p.state}
    />
  );
}

/** At the end of a thread's page: its pull requests, or what it changed before there is one. */
export function Changes({ at }: { at: At }) {
  const t = at.thread;
  if (!t) return null;
  const opened = at.pulls.filter((p) => p.thread === t.id);
  if (!opened.length && !t.changes.files) return null;
  return (
    <Boxes testId="git-row">
      {opened.map((p) => (
        <PullBox key={`${p.repo}#${p.number}`} p={p} base={at.base} />
      ))}
      {!opened.length && (
        <FileBox
          icon="code"
          name="What changed"
          line={line([count(t.changes.files, "file"), counts(t.changes)])}
          onClick={() => navigate(`/t/${t.id}/changes`)}
          testId="changes-chip"
        />
      )}
    </Boxes>
  );
}
