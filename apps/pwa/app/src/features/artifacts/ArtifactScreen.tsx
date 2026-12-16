import type { ArtifactVm } from "@app/client";
import { Icon } from "@app/ui";
import { useEffect, useState } from "react";
import { kindIcon, markSeen } from "../../components/artifacts/index.ts";
import { Back } from "../../components/chrome/Back.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { mark } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { AboutSheet } from "./About.tsx";
import { DocView, PageView } from "./Body.tsx";

// It holds the version it opened on, so a newer one waits behind "Updated to vN · Show" instead of replacing what
// is being read.
export function ArtifactScreen({ project, name }: { project: string; name: string }) {
  const { live, loaded, threads } = useView([`chat:${project}`], (c) => {
    const l = c.core.artifact(project, name) ?? undefined;
    return { live: l, loaded: !!l || c.core.chat(project).loaded, threads: c.core.threads(project) };
  });
  const [held, setHeld] = useState<ArtifactVm | undefined>();
  const [full, setFull] = useState(false);
  const [about, setAbout] = useState(false);
  const wide = useWideWindow();
  const a = held ?? live;
  useEffect(() => {
    if (live && !held) setHeld(live);
  }, [live, held]);
  const version = a?.version ?? 0;
  useEffect(() => {
    if (version) markSeen(project, name, version);
  }, [project, name, version]);
  useEffect(() => {
    if (!full) return;
    const k = (e: KeyboardEvent) => e.key === "Escape" && setFull(false);
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [full]);
  const base = `/p/${encodeURIComponent(project)}`;
  const overview = `${base}/threads`;
  if (!a)
    return (
      <div className="aview" data-testid="artifact-viewer">
        <div className="thbar">
          <Back to={overview} />
        </div>
        {loaded && (
          <div className="fempty" data-testid="artifact-gone">
            <b>It’s no longer here</b>
            <button type="button" className="mbtn" onClick={() => navigate(`${base}/artifacts`)}>
              See all artifacts
            </button>
          </div>
        )}
      </div>
    );
  const newer = live && live.version > a.version ? live : undefined;
  const thread = threads.find((t) => t.id === a.thread)?.title || a.threadTitle || "Thread";
  return (
    <div className={full ? "aview full" : "aview"} data-testid="artifact-viewer">
      <div className="thbar">
        {!full && <Back to={overview} />}
        <span className="tcap glass acap">
          <span className="atile2">
            <Icon name={kindIcon(a.kind)} size="xs" />
          </span>
          <b data-testid="title">{a.title}</b>
          <small data-testid="artifact-version">v{a.version}</small>
        </span>
        {wide && (
          <button
            type="button"
            className="gbtn glass"
            aria-label={full ? "Back to the pane" : "Fill the window"}
            onClick={() => setFull(!full)}
            data-testid="artifact-fill"
          >
            <Icon name={full ? "shrink" : "expand"} size="s" />
          </button>
        )}
      </div>
      <div className="astatus">
        <button
          type="button"
          className="athread"
          onClick={() => navigate(`/t/${encodeURIComponent(a.thread)}`)}
          data-testid="artifact-thread"
        >
          {thread} · <span className="mono">{mark(a.updatedMs)}</span>
        </button>
        {a.kind === "html" && (
          <button
            type="button"
            className="asafe"
            onClick={() => setAbout(true)}
            data-testid="artifact-sandbox"
          >
            <Icon name="shield" size="xs" />
            Made by an agent · runs offline
          </button>
        )}
      </div>
      {newer && (
        <button
          type="button"
          className="aupd glass"
          onClick={() => setHeld(newer)}
          data-testid="artifact-updated"
        >
          Updated to v{newer.version}
          <b>Show</b>
        </button>
      )}
      <div className={a.kind === "html" ? "abody apage" : "abody"}>
        {a.kind === "html" ? <PageView key={a.version} a={a} /> : <DocView key={a.version} a={a} />}
      </div>
      {about && <AboutSheet onClose={() => setAbout(false)} />}
    </div>
  );
}
