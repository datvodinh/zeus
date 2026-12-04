import type { ReactNode } from "react";
import { product } from "../product.ts";

const TOOLS = ["Claude Code", "Codex", "OpenCode", "Gemini CLI", "Grok Build"];
const REPEATS = [0, 1, 2, 3];

export interface HarnessesProps {
  eyebrow: string;
  /** What the section is, before the product's name, for a screen reader. */
  label: string;
  /** Draws the mark of an agent tool before its name. Without it the marquee is names only. */
  mark?: (tool: string) => ReactNode;
}

/** The marquee of agent tools the product runs. */
export function Harnesses({ eyebrow, label, mark }: HarnessesProps) {
  return (
    <section className="runs" aria-label={`${label} ${product} runs`}>
      <span className="eye">{eyebrow}</span>
      <div className="marq">
        <div aria-hidden="true">
          {REPEATS.flatMap((repeat) =>
            TOOLS.map((tool) => (
              <span key={`${repeat} ${tool}`}>
                {mark?.(tool)}
                {tool}
              </span>
            )),
          )}
        </div>
      </div>
      <p style={{ position: "absolute", left: "-9999px" }}>
        Claude Code, Codex, OpenCode, Gemini CLI and Grok Build.
      </p>
    </section>
  );
}
