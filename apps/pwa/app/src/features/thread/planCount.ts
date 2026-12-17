const inHand = new Set(["now", "doing", "in_progress", "failed"]);

/** "2/5" in a thread's capsule (design system 69): the step in hand and how many there are. At rest it is the steps
 * that were ticked off. Before the plan's steps have loaded it is the thread's own count; with no plan, nothing. */
export function planCount(steps: string[], rested: boolean, now: number, total: number): string {
  if (!steps.length) return total > 0 ? `${now}/${total}` : "";
  const done = steps.filter((s) => s === "done").length;
  if (rested) return `${done}/${steps.length}`;
  const at = steps.findIndex((s) => inHand.has(s));
  return `${at >= 0 ? at + 1 : done}/${steps.length}`;
}
