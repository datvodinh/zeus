import type { CSSProperties } from "react";

/** The network graph: a few machines on one broker growing into many brokers (src/network). */
export function Fleet() {
  return (
    <section className="fleet" id="fleet">
      <div className="band">
        <div className="in">
          <div className="fhead">
            <div className="sec-h">
              <span className="eye rv">Scale</span>
              <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
                Start with one machine. Grow a network.
              </h2>
            </div>
            <div className="meter rv" style={{ "--i": "2" } as CSSProperties} aria-hidden="true">
              <div>
                <b id="mM">0</b>
                computers
              </div>
              <div>
                <b id="mB">0</b>
                brokers
              </div>
            </div>
          </div>
        </div>
      </div>
      <div
        className="net"
        id="net"
        role="img"
        aria-label="An animated network. It starts as a phone, a MacBook and a server joined through one broker, shown as Mochi the cat. More computers join, then more brokers, each with its own cluster, until dotted links span the whole width and messages travel between machines through the brokers."
      >
        <canvas id="netc" />
      </div>
    </section>
  );
}
