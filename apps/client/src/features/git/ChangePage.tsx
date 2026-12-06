import { useRef } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { counts } from "../../lib/git.ts";
import { navigate } from "../../lib/router.ts";
import { ChangeHead } from "./ChangeHead.tsx";
import { ChangeMenu } from "./ChangeMenu.tsx";
import { Checks } from "./Checks.tsx";
import { DiffLines } from "./DiffLines.tsx";
import { FileRows } from "./FileRows.tsx";
import { MergeButton } from "./MergeButton.tsx";
import { filePage, type Place, page } from "./places.ts";
import { type Change, useChange } from "./useChange.ts";

const askOf = (c: Change) => c.pull?.thread || (c.pull ? "" : (c.thread?.id ?? ""));

/** A pull request, or a thread's work before it is one: a page on a phone, a pane beside the chat on a wide screen. */
export function ChangePage({ place, pane }: { place: Place; pane?: boolean }) {
  const change = useChange(place.target, place.stream);
  const { pull, files } = change;
  const scroller = useRef<HTMLDivElement>(null);
  const title = place.target.kind === "pull" ? "Pull Request" : "Changes";
  const close = () => navigate(place.base);
  const open = (path: string) => {
    if (!pane) return navigate(filePage(place, path));
    scroller.current
      ?.querySelector(`[data-path="${CSS.escape(path)}"]`)
      ?.scrollIntoView({ block: "start", behavior: "smooth" });
  };
  const body = (
    <div className={pane ? "gpage pane" : "gpage"} ref={scroller} data-testid="change">
      {change.error && !change.loaded ? <p className="err">{change.error}</p> : null}
      <ChangeHead change={change} />
      {pull && <Checks state={pull.checks} checks={change.checks} denied={change.denied} />}
      {change.loaded && files.length > 0 && (
        <>
          <div className="gcount" data-testid="change-counts">
            Changes <span className="sp" />
            <span className="mono">{counts(change)}</span>
          </div>
          <FileRows
            files={files}
            onOpen={(f) => open(f.path)}
            onExpand={pane ? (f) => navigate(filePage(place, f.path)) : undefined}
          />
        </>
      )}
      {change.loaded && files.length === 0 && change.work?.source === "none" && (
        <p className="l2 gnone">Nothing was saved</p>
      )}
      {pane &&
        files.map((f) => (
          <section key={f.path} data-path={f.path} className="gsec">
            <div className="gpath mono">
              <span>{f.path}</span>
              <span className="sp" />
              {counts(f)}
            </div>
            <DiffLines file={f} thread={askOf(change)} />
          </section>
        ))}
    </div>
  );
  if (pane)
    return (
      <aside className="insp gpane" data-testid="change-pane">
        <div className="gbar">
          <Back to={close} />
          <b data-testid="pane-title">{title}</b>
          <Gb icon="expand" label="Expand" onClick={() => navigate(`${page(place)}/files`)} testId="expand" />
        </div>
        {body}
        {pull && <MergeButton pull={pull} onMerged={change.reload} />}
      </aside>
    );
  return (
    <>
      <Tbar title={title} left={<Back to={close} />} right={<ChangeMenu change={change} />} />
      {body}
      {pull && <MergeButton pull={pull} onMerged={change.reload} />}
    </>
  );
}
