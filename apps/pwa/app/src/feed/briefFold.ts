/** The coordinator's brief at a thread's start, and a note it sends the thread later (design system 67): they run
 * long, so one taller than six lines is shown to that height with Show more. The numbers are `BriefFold`'s in the
 * Apple apps' rules. */
export const briefLines = 6;

/** A message sent on to a thread, in the chat (design system 68): two lines of it, then Show more. */
export const relayLines = 2;

/** How far past the folded height words must run before they fold: Show more never opens a line or two. */
const slack = 1 / 3;

export function folds(whole: number, cap: number): boolean {
  return cap > 0 && whole > cap * (1 + slack);
}
