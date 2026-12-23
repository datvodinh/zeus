import type { ArtifactVm } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { Button } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { ArtifactMade } from "../../components/artifacts/index.ts";
import { Empty } from "../../components/chrome/Empty.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { isDir, readOnly } from "../../components/files/words.ts";
import { useHostOff } from "../../hooks/machines/useOff.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { navigate } from "../../lib/router.ts";
import { Entry } from "./list/Entry.tsx";
import { listFiles, useLiveFiles } from "./useFiles.ts";

const ASKED = 60;
const SHOWN = 24;

type Made = { at: number; key: string } & (
  | { a: ArtifactVm; e?: undefined }
  | { e: FileEntry; a?: undefined }
);

export function newest(artifacts: ArtifactVm[], files: FileEntry[]): Made[] {
  return [
    ...artifacts.map((a): Made => ({ key: `a:${a.name}`, at: a.updatedMs, a })),
    ...files
      .filter((e) => !isDir(e) && !readOnly(e))
      .map((e): Made => ({ key: `f:${e.path}`, at: Number(e.modifiedMs), e })),
  ]
    .toSorted((x, y) => y.at - x.at)
    .slice(0, SHOWN);
}

function useFresh(files: FileEntry[] | undefined): ReadonlySet<string> {
  const seen = useRef<Set<string> | null>(null);
  const [fresh, setFresh] = useState<ReadonlySet<string>>(new Set());
  useEffect(() => {
    if (!files) return;
    const before = seen.current;
    seen.current = new Set(files.map((e) => `${e.path}@${e.version}`));
    if (!before) return;
    const lit = files.filter((e) => !before.has(`${e.path}@${e.version}`)).map((e) => e.path);
    if (!lit.length) return;
    setFresh(new Set(lit));
    const t = setTimeout(() => setFresh(new Set()), 2000);
    return () => clearTimeout(t);
  }, [files]);
  return fresh;
}

export function FilesScreen({ project }: { project: string }) {
  const wide = useWideWindow();
  const look = useLook(project);
  const off = useHostOff(project);
  const artifacts = useView([`chat:${project}`], (c) => c.core.artifacts(project));
  const files = useLiveFiles(
    project,
    (c) => listFiles(c, project, { recursive: true, order: "modified_desc", limit: ASKED }),
    [],
  );
  const fresh = useFresh(files.data);
  const made = newest(artifacts, files.data ?? []);
  const as = wide ? "line" : "card";
  const all = (
    <div className="allbtn">
      <Button wide={!wide} onClick={() => navigate(`/p/${project}/files/all`)} testId="all-files">
        All Files
      </Button>
    </div>
  );
  if (!made.length && files.error && !off)
    return (
      <Nothing look={look} mood="error" words="Couldn’t load Files" testId="files-failed">
        <p className="t-sub t2">{files.error}</p>
      </Nothing>
    );
  if (!made.length)
    return (
      (files.data ?? off) && (
        <Empty project={project} item="books" words="No files yet" testId="files-empty">
          {!!files.data?.length && all}
        </Empty>
      )
    );
  return (
    <div data-testid="files-list">
      <div className={wide ? "flines" : "files"}>
        {made.map((m) =>
          m.a ? (
            <ArtifactMade key={m.key} a={m.a} as={as} />
          ) : (
            <Entry key={m.key} project={project} e={m.e} as={as} fresh={fresh.has(m.e.path)} />
          ),
        )}
      </div>
      {files.data && all}
    </div>
  );
}
