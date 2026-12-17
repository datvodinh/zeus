/** The coordinator's brief at a thread's start (design system 67): briefs run long, so one taller than six lines is
 * shown to that height with Show more. The numbers are `BriefFold`'s in the Apple apps' rules. */
export const briefLines = 6;

/** How far past the folded height a brief must run before it folds: Show more never opens a line or two. */
const slack = 1 / 3;

export function briefFolds(whole: number, cap: number): boolean {
  return cap > 0 && whole > cap * (1 + slack);
}
