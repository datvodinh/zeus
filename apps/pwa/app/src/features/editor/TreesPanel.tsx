import { Row, Rows } from "@app/ui";
import { groupTrees, type Tree } from "./trees.ts";

const turn = (t: Tree) => (t.active ? "working" : t.finished ? "finished" : "idle");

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
    <aside className="edit-side panel" data-testid="trees-panel">
      <div className="scroll stack">
        {g.here.length > 0 && (
          <Rows head={`Agents’ folders on ${machineName}`}>
            {g.here.map((t) => (
              <Row
                key={t.thread}
                label={t.title}
                sub={[t.branch, turn(t)].filter(Boolean).join(", ")}
                on={t.thread === focus}
                onClick={() => onFocus(t.thread)}
                testId="tree"
              />
            ))}
          </Rows>
        )}
        {g.elsewhere.length > 0 && (
          <Rows head="On other machines">
            {g.elsewhere.map((t) => (
              <Row
                key={t.thread}
                label={t.title}
                sub={t.machineName}
                onClick={() => onMachine(t.machine)}
                testId="tree-away"
              />
            ))}
          </Rows>
        )}
        {g.finished > 0 && (
          <Rows>
            <Row
              label={showFinished ? "Hide Finished" : "Show Finished"}
              value={showFinished ? undefined : g.finished}
              onClick={() => onShowFinished(!showFinished)}
              testId="show-finished"
            />
          </Rows>
        )}
      </div>
    </aside>
  );
}
