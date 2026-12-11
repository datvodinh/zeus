import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Seg } from "../../components/chrome/Seg.tsx";
import { GitMark } from "../../components/git/index.ts";
import { counts, splitPath } from "../../lib/git.ts";
import { navigate } from "../../lib/router.ts";
import { CheckMark, checksWord } from "./Checks.tsx";
import { DiffLines } from "./DiffLines.tsx";
import { MergeButton } from "./MergeButton.tsx";
import { filePage, type Place, page } from "./places.ts";
import { useChange } from "./useChange.ts";

const views = ["Unified", "Split"] as const;

const checksLine = (word: string) =>
  word.replace(/^(\d+) /, (_, n: string) => `${n} ${n === "1" ? "check" : "checks"} `);

/** Every file of a change with a list of them, on a wide screen. */
export function DiffWindow({ place, path }: { place: Place; path?: string }) {
  const change = useChange(place.target, place.stream);
  const [view, setView] = useState<(typeof views)[number]>("Unified");
  const { pull, files } = change;
  const file = files.find((f) => f.path === path) ?? files[0];
  const word = pull ? checksWord(pull.checks, change.checks) : "";
  return (
    <div className="gwin" data-testid="diff-window">
      <aside className="gside">
        <div className="gsidetop">
          <Back to={() => navigate(page(place))} />
        </div>
        <div className="gsidelist">
          {files.map((f) => {
            const s = splitPath(f.path);
            return (
              <button
                type="button"
                key={f.path}
                className={f === file ? "on" : ""}
                aria-pressed={f === file}
                onClick={() => navigate(filePage(place, f.path), true)}
                data-testid="side-file"
              >
                <span className="fr">
                  <b>{s.name}</b>
                  <span className="mono">{counts(f)}</span>
                </span>
                <small className="mono">{s.dir}</small>
              </button>
            );
          })}
        </div>
        {pull && word && (
          <div className="gsidefoot" data-testid="side-checks">
            <CheckMark state={pull.checks} /> {checksLine(word)}
          </div>
        )}
      </aside>
      <div className="gwinmain">
        <div className="tbar gwinbar">
          <span className="tl">
            {pull && <GitMark state={pull.state} />}
            <b className="gwint" data-testid="title">
              {pull?.title ?? change.thread?.title}
            </b>
            {pull && <span className="mono l2 gwinno">#{pull.number}</span>}
          </span>
          <span className="gseg">
            <Seg options={views} value={view} onChange={setView} testIds={(v) => `view-${v.toLowerCase()}`} />
          </span>
          {pull && <MergeButton pull={pull} small onMerged={change.reload} />}
        </div>
        <div className="gwinbody">
          {file && (
            <DiffLines
              key={file.path}
              file={file}
              split={view === "Split"}
              thread={pull?.thread || (pull ? "" : change.thread?.id)}
            />
          )}
          {change.error && <p className="err">{change.error}</p>}
        </div>
      </div>
    </div>
  );
}
