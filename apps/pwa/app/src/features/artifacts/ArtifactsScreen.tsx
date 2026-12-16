import { ArtifactPreview, useUnseen } from "../../components/artifacts/index.ts";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useView } from "../../hooks/useClient.ts";

/** See all: every artifact of the project as a grid of live previews, newest first. */
export function ArtifactsScreen({ project }: { project: string }) {
  const { list, loaded } = useView([`chat:${project}`], (c) => {
    const l = c.core.artifacts(project);
    return { list: l, loaded: l.length > 0 || c.core.chat(project).loaded };
  });
  const unseen = useUnseen();
  return (
    <div className="aall" data-testid="artifacts-screen">
      <Tbar title="Artifacts" left={<Back to={`/p/${encodeURIComponent(project)}/threads`} />} />
      {loaded && list.length === 0 ? (
        <div className="fempty" data-testid="artifacts-empty">
          <b>No artifacts yet</b>
          <span>Docs and pages a thread publishes show here.</span>
        </div>
      ) : (
        <div className="agrid" data-testid="artifacts-grid">
          {list.map((a) => (
            <ArtifactPreview key={a.name} a={a} unseen={unseen(a)} />
          ))}
        </div>
      )}
    </div>
  );
}
