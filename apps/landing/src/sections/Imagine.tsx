import type { CSSProperties } from "react";

/** Three things to imagine doing, under the closing line. */
export function Imagine() {
  return (
    <div className="imagine">
      <div className="rv">
        <span className="eye">Tonight</span>
        <h3>Ship one feature across three repositories.</h3>
      </div>
      <div className="rv" style={{ "--i": "1" } as CSSProperties}>
        <span className="eye">Every week</span>
        <h3>Keep forty client sites healthy.</h3>
      </div>
      <div className="rv" style={{ "--i": "2" } as CSSProperties}>
        <span className="eye">While you travel</span>
        <h3>Train, evaluate and write it up.</h3>
      </div>
    </div>
  );
}
