import { groupTrees, type Tree } from "./trees.ts";

const turn = (t: Tree) => (t.active ? "agent working" : t.finished ? "finished" : "idle");

/** The agents' trees: this computer's first, then other computers' greyed out with their names; finished threads
 * behind Show Finished. Choosing one here focuses it; choosing one elsewhere opens the editor on its computer. */
export function TreesPanel({
  trees,
  machine,
  machineName,
  focus,
  showFinished,
  onFocus,
  onMachine,
  onShowFinished,
}: {
  trees: Tree[];
  machine: string;
  machineName: string;
  focus: string;
  showFinished: boolean;
  onFocus: (thread: string) => void;
  onMachine: (machine: string) => void;
  onShowFinished: (on: boolean) => void;
}) {
  const g = groupTrees(trees, machine, showFinished);
  return (
    <aside className="edpanel" data-testid="trees-panel">
      <div className="edpanel-head">
        <b>Agent Trees</b>
        <span className="l2">Pick one to focus it; the rest stay in the editor</span>
      </div>
      <div className="edtrees">
        <div className="edgroup">On {machineName}</div>
        {g.here.map((t) => (
          <button
            type="button"
            key={t.thread}
            className={t.thread === focus ? "edtree on" : "edtree"}
            onClick={() => onFocus(t.thread)}
            data-testid="tree"
          >
            <b>{t.title}</b>
            <span className="l2">{[t.branch, turn(t)].filter(Boolean).join(" · ")}</span>
          </button>
        ))}
        {g.elsewhere.length > 0 && <div className="edgroup">On Other Computers</div>}
        {g.elsewhere.map((t) => (
          <button
            type="button"
            key={t.thread}
            className="edtree away"
            onClick={() => onMachine(t.machine)}
            data-testid="tree-away"
          >
            <span>{t.title}</span>
            <span className="l2">On {t.machineName}</span>
          </button>
        ))}
        {g.finished > 0 && (
          <button
            type="button"
            className="edfinished"
            onClick={() => onShowFinished(!showFinished)}
            data-testid="show-finished"
          >
            {showFinished ? "Hide Finished" : `Show Finished (${g.finished})`}
          </button>
        )}
      </div>
    </aside>
  );
}
