import { MARKS } from "../../network/logos.ts";

/** The name of a mark `Marks` defines: an agent tool or a system. */
export type MarkName = keyof typeof MARKS;

const AGENTS: MarkName[] = ["claude", "codex", "gemini", "opencode", "grok"];
const SYSTEMS: MarkName[] = ["apple", "linux", "windows"];

/** Defines every mark once, out of sight. A section draws one with `Mark`. */
export function Marks() {
  return (
    <svg width="0" height="0" style={{ position: "absolute" }} aria-hidden="true">
      <defs>
        {AGENTS.map((name) => (
          <symbol key={name} id={`lg-${name}`} viewBox="0 0 24 24">
            <path fillRule="evenodd" d={MARKS[name]} />
          </symbol>
        ))}
        {SYSTEMS.map((name) => (
          <symbol key={name} id={`lg-${name}`} viewBox="0 0 24 24">
            <path d={MARKS[name]} />
          </symbol>
        ))}
      </defs>
    </svg>
  );
}

/** One of the marks `Marks` defines, sized by the stylesheet of the section that draws it. */
export function Mark({ name }: { name: MarkName }) {
  return (
    <svg aria-hidden="true">
      <use href={`#lg-${name}`} />
    </svg>
  );
}
