const link = /\[([^\]\n]*)\]\([^)\s]*\)/g;
const marks = /(\*\*|__|`+|^#+\s*|^>\s*|^[-*+]\s+)/g;

/** A message as one plain line, as the broker's project rows (`project/projects/rows.go`, preview): links become
 * their titles, Markdown marks go, at most 140 characters. */
export function preview(text: string): string {
  const t = text
    .replaceAll(link, "$1")
    .split("\n")
    .map((l) => l.trim().replaceAll(marks, ""))
    .join(" ")
    .replaceAll(/\s+/g, " ")
    .trim();
  const r = Array.from(t);
  return r.length > 140 ? `${r.slice(0, 139).join("").trim()}…` : t;
}
