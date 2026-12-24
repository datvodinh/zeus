import type { ArtifactVm } from "@app/client";
import { useEffect, useState } from "react";
import { markSeen } from "../../components/artifacts/index.ts";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useView } from "../../hooks/useClient.ts";
import { Viewer } from "./Viewer.tsx";

export function ArtifactScreen({ project, name }: { project: string; name: string }) {
  const { live, loaded, threads } = useView([`chat:${project}`], (c) => {
    const now = c.core.artifact(project, name) ?? undefined;
    return { live: now, loaded: !!now || c.core.chat(project).loaded, threads: c.core.threads(project) };
  });
  const [held, setHeld] = useState<ArtifactVm>();
  const [picked, setPicked] = useState(false);
  if (live && !held) setHeld(live);
  const a = held ?? live;
  const version = a?.version ?? 0;
  useEffect(() => {
    if (version) markSeen(project, name, version);
  }, [project, name, version]);
  const home = `/p/${encodeURIComponent(project)}/files`;
  if (a && live)
    return (
      <Viewer
        a={a}
        live={live}
        picked={picked}
        threads={threads}
        home={home}
        onShow={(v) => {
          setHeld(v);
          setPicked(v.version < live.version);
        }}
      />
    );
  if (loaded) return <Gone what="File" home={home} />;
  return (
    <Page back={home} testId="artifact-viewer">
      {null}
    </Page>
  );
}
