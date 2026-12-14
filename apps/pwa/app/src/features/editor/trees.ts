import type { EditorTree } from "@app/protocol";

/** One agent's tree as the page shows it: the broker's record, with the thread's live state over it. */
export interface Tree {
  thread: string;
  title: string;
  machine: string;
  machineName: string;
  branch: string;
  active: boolean;
  finished: boolean;
  harness: string;
}

/** What the project's chat says of a thread now. */
export interface LiveThread {
  id: string;
  title: string;
  state: string;
  active: boolean;
  harness: string;
}

/** The trees with each thread's live title, state and turn; a thread that never ran has no tree. */
export function liveTrees(trees: EditorTree[], threads: LiveThread[]): Tree[] {
  return trees
    .filter((t) => t.machine !== "")
    .map((t) => {
      const th = threads.find((x) => x.id === t.thread);
      const state = th?.state ?? t.state;
      return {
        thread: t.thread,
        title: th?.title || t.title,
        machine: t.machine,
        machineName: t.machineName,
        branch: t.branch,
        active: th ? th.active : t.active,
        finished: state === "done" || state === "failed",
        harness: th?.harness ?? "",
      };
    });
}

/** The computer the editor opens on: the one asked for when it can; for a thread, the one holding its tree; else
 * the one holding most of the project's unfinished trees. "" when no computer that offers an editor holds one. */
export function pickMachine(trees: Tree[], editors: string[], thread?: string, asked?: string): string {
  if (asked && editors.includes(asked)) return asked;
  if (thread) {
    const m = trees.find((t) => t.thread === thread)?.machine ?? "";
    return editors.includes(m) ? m : "";
  }
  const count = (m: string, all: boolean) =>
    trees.filter((t) => t.machine === m && (all || !t.finished)).length;
  const best = editors.toSorted(
    (a, b) => count(b, false) - count(a, false) || count(b, true) - count(a, true),
  )[0];
  return best && count(best, true) > 0 ? best : "";
}

/** The trees the editor opens: the thread's alone, or every tree on the computer, the finished ones when shown. */
export function openTrees(trees: Tree[], machine: string, thread?: string, showFinished = false): string[] {
  if (thread) return [thread];
  return trees.filter((t) => t.machine === machine && (showFinished || !t.finished)).map((t) => t.thread);
}

/** The Trees panel's groups: this computer's, then each other computer's (greyed out), finished ones apart. */
export function groupTrees(trees: Tree[], machine: string, showFinished: boolean) {
  const shown = trees.filter((t) => showFinished || !t.finished);
  return {
    here: shown.filter((t) => t.machine === machine),
    elsewhere: shown.filter((t) => t.machine !== machine),
    finished: trees.filter((t) => t.finished).length,
  };
}

/** The computer the editor opens on when the project's computer cannot list the trees: for a thread, the one its
 * latest run was on; else the one asked for, or the first that offers an editor. */
export function oldDaemonMachine(
  editors: string[],
  thread: string | undefined,
  run: string,
  asked: string,
): string {
  if (thread) return editors.includes(run) ? run : "";
  if (asked && editors.includes(asked)) return asked;
  return editors[0] ?? "";
}
