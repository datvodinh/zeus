// Joins class names, skipping the empty ones.
export const cx = (...c: (string | false | null | undefined)[]) => c.filter(Boolean).join(" ");
