// Library: every result threads reported, filtered All / PRs / Links; files from before results became pull
// requests list as links. With a project it is the project's Outputs tab. A pull request several threads recorded is one tile, merged by its link.
import { LibraryTile } from "@app/ui";
import { useState } from "react";
import { ArtifactTabs } from "../../components/chrome/ArtifactTabs.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Seg } from "../../components/chrome/Seg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { outputHref } from "../../feed/Feed.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { usePlace } from "../../hooks/usePlace.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { PullTile } from "./PullTile.tsx";
import { tilesOf } from "./pulls.ts";

const filters = ["All", "PRs", "Links"] as const;

export function LibraryScreen({ project }: { project?: string }) {
  const { projects } = useProjects();
  const ids = project ? [project] : projects.map((p) => p.id);
  const out = useLoad(
    async (c) =>
      (
        await Promise.all(
          ids.map((id) =>
            c
              .call("outputList", { project: id }, "outputs")
              .then((o) => o.outputs.map((x) => ({ ...x, project: id }))),
          ),
        )
      ).flat(),
    [ids.join(",")],
  );
  const [f, setF] = useState<(typeof filters)[number]>("All");
  const [q, setQ] = useState("");
  const wide = useWide();
  // In the Overview's Files tab the files and what threads made share one page: no tabs between them.
  const embedded = usePlace() === "embedded";
  const list = tilesOf(
    (out.data ?? [])
      .filter(
        (o) => o.output && (f === "All" || (f === "PRs" ? o.output.kind === "pr" : o.output.kind !== "pr")),
      )
      .filter((o) => (o.output?.name ?? "").toLowerCase().includes(q.toLowerCase()))
      .flatMap((o) => (o.output ? [{ ...o, output: o.output, createdMs: Number(o.createdMs) }] : [])),
  );
  return (
    <>
      <Tbar
        title={project ? "Artifacts" : "Library"}
        right={
          wide && (
            <>
              {project && <ArtifactTabs project={project} on="Assets" />}
              <Mg
                items={filters.map((x) => ({
                  label: x,
                  show: true,
                  on: f === x,
                  onClick: () => setF(x),
                  testId: `filter-${x.toLowerCase()}`,
                }))}
              />
              <SearchField value={q} onChange={setQ} />
            </>
          )
        }
      />
      {!wide && project && !embedded && (
        <div className="pseg">
          <ArtifactTabs project={project} on="Assets" />
        </div>
      )}
      {!wide && (
        <div className="pseg">
          <Seg options={filters} value={f} onChange={setF} testIds={(x) => `filter-${x.toLowerCase()}`} />
          {embedded && <SearchField value={q} onChange={setQ} always />}
        </div>
      )}
      <div className="mgridc" data-testid="library-grid">
        {list.map((tile) => {
          const o = tile.first;
          const op = o.output;
          const href = outputHref(
            { id: op.id, kind: op.kind, name: op.name, url: op.url, blob: op.blob },
            o.project,
          );
          const open = () => {
            if (href.startsWith("/")) navigate(href);
            else if (href) window.open(href, "_blank", "noopener");
            else navigate(`/t/${o.thread}`);
          };
          if (op.kind === "pr") return <PullTile key={tile.key} tile={tile} onClick={open} />;
          const img =
            /\.(png|jpe?g|webp|gif)$/i.test(op.name) && /^https?:|^data:/.test(op.url) ? op.url : undefined;
          return (
            <LibraryTile
              key={tile.key}
              name={op.name}
              kind={op.kind}
              thread={o.threadTitle}
              preview={img}
              onClick={open}
            />
          );
        })}
      </div>
    </>
  );
}
