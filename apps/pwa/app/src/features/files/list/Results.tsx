import { FileRow } from "../../../components/files/FileRow.tsx";
import { line } from "../../../components/files/words.ts";
import { useLoad } from "../../../hooks/useClient.ts";
import { when } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { pullOf, type Tile, tilesOf } from "./pulls.ts";

const stateWord: Record<string, string> = {
  open: "Open",
  draft: "Draft",
  merged: "Merged",
  closed: "Closed",
};

const runLog = /^schedule:([^:]+):(.+)$/;

export function Results({ project }: { project: string }) {
  const { data } = useLoad(
    (c) => c.call("outputList", { project }, "outputs"),
    [project],
    `outputs:${project}`,
  );
  const tiles = tilesOf(data?.outputs ?? []);
  const pulls = tiles.filter((t) => t.output.kind === "pr");
  const links = tiles.filter((t) => t.output.kind !== "pr");
  return (
    <>
      {pulls.length > 0 && <h2 className="sec">Pull Requests</h2>}
      {pulls.map((t) => (
        <Pull key={t.key} project={project} t={t} />
      ))}
      {links.length > 0 && <h2 className="sec">Links</h2>}
      {links.map((t) => (
        <FileRow
          key={t.key}
          icon="link"
          name={t.output.name}
          line={t.threads[0]?.title}
          at={when(t.createdMs)}
          onClick={() => open(project, t)}
          testId="library-tile"
        />
      ))}
    </>
  );
}

function open(project: string, t: Tile) {
  const run = runLog.exec(t.output.url);
  if (run) navigate(`/p/${project}/schedules/${run[1]}/runs/${run[2]}`);
  else if (t.output.url.startsWith("/")) navigate(t.output.url);
  else if (t.output.url) window.open(t.output.url, "_blank", "noopener");
  else navigate(`/t/${t.threads[0]?.id ?? ""}`);
}

function Pull({ project, t }: { project: string; t: Tile }) {
  const ref = pullOf(t.output.url);
  const pr = useLoad(
    (c) =>
      ref
        ? c.call("prGet", { project, repo: ref.repo, number: ref.number }, "pullRequest")
        : Promise.resolve(undefined),
    [t.output.url, project],
    `pull:${t.output.url}`,
  ).data;
  const from = t.threads.length > 1 ? `${t.threads.length} threads` : (t.threads[0]?.title ?? "");
  return (
    <FileRow
      icon="pull"
      name={pr?.title || t.output.name}
      line={line([pr ? `#${pr.number}` : "", (pr && stateWord[pr.state]) ?? "", from])}
      at={when(t.createdMs)}
      onClick={() => (ref ? navigate(`/p/${project}/pr/${ref.repo}/${ref.number}`) : open(project, t))}
      testId="library-tile"
    />
  );
}
