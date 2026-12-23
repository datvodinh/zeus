import { cx } from "@app/ui";
import type { CSSProperties } from "react";
import {
  type Accent,
  accents,
  type Mode,
  modes,
  setAppearance,
  useAppearance,
} from "../../lib/window/appearance.ts";
import { setTextSize, textSizes, useTextSize } from "../../lib/window/textSize.ts";

const modeNames: Record<Mode, string> = { system: "System", light: "Light", dark: "Dark" };
const accentNames: Record<Accent, string> = {
  default: "Default",
  mint: "Mint",
  sage: "Sage",
  rose: "Rose",
  sand: "Sand",
};

const themesOf = (mode: Mode) => (mode === "system" ? ["light", "dark"] : [mode]);

function Mini({ mode }: { mode: Mode }) {
  return (
    <span className="mini" aria-hidden="true">
      {themesOf(mode).map((theme) => (
        <span key={theme} data-theme={theme}>
          <i />
          <i />
          <i />
        </span>
      ))}
    </span>
  );
}

export function LookCard() {
  const look = useAppearance();
  const step = useTextSize();
  const last = textSizes.length - 1;
  return (
    <div className="card look-card" data-testid="appearance">
      <div
        className="looks"
        role="radiogroup"
        aria-label="Appearance"
        data-testid="appearance-mode"
        data-mode={look.mode}
      >
        {modes.map((m) => (
          <button
            key={m}
            type="button"
            role="radio"
            aria-checked={look.mode === m}
            className={cx(look.mode === m && "on")}
            onClick={(e) => {
              const box = e.currentTarget.getBoundingClientRect();
              setAppearance({ mode: m }, { x: box.left + box.width / 2, y: box.top + 52 });
            }}
            data-testid={`mode-${m}`}
          >
            <Mini mode={m} />
            <span className="t-sub">{modeNames[m]}</span>
          </button>
        ))}
      </div>
      <div className="swatches" role="radiogroup" aria-label="Your color">
        {accents.map((a) => (
          <button
            key={a}
            type="button"
            role="radio"
            aria-checked={look.accent === a}
            aria-label={accentNames[a]}
            title={accentNames[a]}
            className={cx("press", look.accent === a && "on")}
            style={
              {
                "--c-dark": `var(--native-accent-${a}-dark)`,
                "--c-light": `var(--native-accent-${a}-light)`,
              } as CSSProperties
            }
            onClick={() => setAppearance({ accent: a })}
            data-accent-swatch={a}
            data-testid={`accent-${a}`}
          />
        ))}
      </div>
      <div className="slider" data-testid="text-size-row">
        <span aria-hidden="true">A</span>
        <input
          type="range"
          min={0}
          max={last}
          step={1}
          value={step}
          onChange={(e) => setTextSize(Number(e.target.value))}
          aria-label="Text size"
          aria-valuetext={`${step + 1} of ${textSizes.length}`}
          style={{ "--p": step / last } as CSSProperties}
          data-testid="text-size"
        />
        <span className="big" aria-hidden="true">
          A
        </span>
      </div>
    </div>
  );
}
