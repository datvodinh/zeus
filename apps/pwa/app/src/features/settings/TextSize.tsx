import { setTextSize, textSizes, useTextSize } from "../../lib/textSize.ts";

/** Settings > Text size (SettingsScreens.swift, TextSizeRow): a small A, five steps, a large A; the whole app
 * follows each step live. */
export function TextSize() {
  const step = useTextSize();
  return (
    <div className="mgrp" data-testid="text-size-row">
      <div className="mcell textsize">
        <span className="l2" style={{ fontSize: 15 }} aria-hidden>
          A
        </span>
        <input
          type="range"
          min={0}
          max={textSizes.length - 1}
          step={1}
          value={step}
          onChange={(e) => setTextSize(Number(e.target.value))}
          aria-label="Text size"
          aria-valuetext={`${step + 1} of ${textSizes.length}`}
          data-testid="text-size"
        />
        <span className="l2" style={{ fontSize: 25 }} aria-hidden>
          A
        </span>
      </div>
    </div>
  );
}
