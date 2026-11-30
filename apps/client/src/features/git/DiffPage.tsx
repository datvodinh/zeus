import { Icon } from "@app/ui";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { counts, splitPath } from "../../lib/git.ts";
import { navigate } from "../../lib/router.ts";
import { ChangeMenu } from "./ChangeMenu.tsx";
import { DiffLines } from "./DiffLines.tsx";
import { filePage, type Place, page } from "./places.ts";
import { useChange } from "./useChange.ts";

/** One file's changed lines, a page each on a phone. */
export function DiffPage({ place, path }: { place: Place; path: string }) {
  const change = useChange(place.target, place.stream);
  const i = change.files.findIndex((f) => f.path === path);
  const file = change.files[i];
  const { name, dir } = splitPath(path);
  const step = (to: number) => {
    const f = change.files[to];
    if (f) navigate(filePage(place, f.path), true);
  };
  return (
    <>
      <Tbar
        title={name}
        left={<Back to={() => navigate(page(place), true)} />}
        right={<ChangeMenu change={change} />}
      />
      <div className="gpage diff">
        <div className="gpath mono">
          <span>{dir}</span>
          <span className="sp" />
          {file && counts(file)}
        </div>
        {file && (
          <DiffLines
            key={path}
            file={file}
            thread={change.pull?.thread || (change.pull ? "" : change.thread?.id)}
          />
        )}
        {change.error && <p className="err">{change.error}</p>}
      </div>
      {file && (
        <div className="gstep glass" data-testid="file-step">
          <button type="button" aria-label="Previous file" disabled={i <= 0} onClick={() => step(i - 1)}>
            <Icon name="chevL" size="s" />
          </button>
          <span className="mono">
            {i + 1}/{change.files.length}
          </span>
          <button
            type="button"
            aria-label="Next file"
            disabled={i >= change.files.length - 1}
            onClick={() => step(i + 1)}
          >
            <Icon name="chevR" size="s" />
          </button>
        </div>
      )}
    </>
  );
}
