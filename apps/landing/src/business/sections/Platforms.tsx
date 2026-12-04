import type { CSSProperties } from "react";
import { Mark, type MarkName } from "./Marks.tsx";

const SYSTEMS: [MarkName, string][] = [
  ["apple", "Mac"],
  ["windows", "Windows"],
  ["linux", "Linux"],
];

/** The systems it runs on: one tile each, under the map of the business. */
export function Platforms() {
  return (
    <div className="band">
      <div className="in">
        <div className="os">
          {SYSTEMS.map(([mark, name], i) => (
            <div
              key={name}
              className="rv"
              style={i > 0 ? ({ "--i": String(i) } as CSSProperties) : undefined}
            >
              <Mark name={mark} />
              <b>{name}</b>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
