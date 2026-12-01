import { product } from "../product.ts";

/** The marquee of agent tools the product runs. */
export function Harnesses() {
  return (
    <section className="runs" aria-label={`Agent tools ${product} runs`}>
      <span className="eye">Runs the agents you already use</span>
      <div className="marq">
        <div aria-hidden="true">
          <span>Claude Code</span>
          <span>Codex</span>
          <span>OpenCode</span>
          <span>Gemini CLI</span>
          <span>Grok Build</span> <span>Claude Code</span>
          <span>Codex</span>
          <span>OpenCode</span>
          <span>Gemini CLI</span>
          <span>Grok Build</span> <span>Claude Code</span>
          <span>Codex</span>
          <span>OpenCode</span>
          <span>Gemini CLI</span>
          <span>Grok Build</span> <span>Claude Code</span>
          <span>Codex</span>
          <span>OpenCode</span>
          <span>Gemini CLI</span>
          <span>Grok Build</span>
        </div>
      </div>
      <p style={{ position: "absolute", left: "-9999px" }}>
        Claude Code, Codex, OpenCode, Gemini CLI and Grok Build.
      </p>
    </section>
  );
}
