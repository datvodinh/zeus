import type { CSSProperties, ReactNode } from "react";

export interface FleetProps {
  eyebrow: string;
  title: string;
  /** What the two counters above the graph count. */
  counters: [string, string];
  /** The graph, described for a screen reader. */
  label: string;
  /** What follows the graph, inside the section. */
  children?: ReactNode;
}

/** The network graph with its heading and counters (src/network). */
export function Fleet({ eyebrow, title, counters, label, children }: FleetProps) {
  return (
    <section className="fleet" id="fleet">
      <div className="band">
        <div className="in">
          <div className="fhead">
            <div className="sec-h">
              <span className="eye rv">{eyebrow}</span>
              <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
                {title}
              </h2>
            </div>
            <div className="meter rv" style={{ "--i": "2" } as CSSProperties} aria-hidden="true">
              <div>
                <b id="mM">0</b>
                {counters[0]}
              </div>
              <div>
                <b id="mB">0</b>
                {counters[1]}
              </div>
            </div>
          </div>
        </div>
      </div>
      <div className="net" id="net" role="img" aria-label={label}>
        <canvas id="netc" />
      </div>
      {children}
    </section>
  );
}
