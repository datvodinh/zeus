import {
  type Accent,
  accents,
  type Mode,
  modes,
  setAppearance,
  useAppearance,
} from "../../lib/appearance.ts";

const modeNames: Record<Mode, string> = { system: "System", dark: "Dark", light: "Light" };
const accentNames: Record<Accent, string> = {
  default: "Default",
  mint: "Mint",
  sage: "Sage",
  rose: "Rose",
  sand: "Sand",
};

/**
 * Settings > Appearance (design system 57): System, Dark or Light, then five accent swatches. A choice applies at
 * once and is kept on this device only. No names on screen: each swatch has an aria-label and a title.
 */
export function Appearance() {
  const look = useAppearance();
  return (
    <div data-testid="appearance">
      <div className="mh">Appearance</div>
      <div className="mgrp">
        <div className="apmode" role="radiogroup" aria-label="Mode">
          {modes.map((m) => (
            // biome-ignore lint/a11y/useSemanticElements: one segmented control, drawn like the other form segments
            <button
              type="button"
              role="radio"
              aria-checked={look.mode === m}
              key={m}
              className={look.mode === m ? "on" : undefined}
              onClick={() => setAppearance({ mode: m })}
              data-testid={`mode-${m}`}
            >
              {modeNames[m]}
            </button>
          ))}
        </div>
        <div className="apacc" role="radiogroup" aria-label="Accent color">
          {accents.map((a) => (
            // biome-ignore lint/a11y/useSemanticElements: a swatch is a button that shows its color
            <button
              type="button"
              role="radio"
              aria-checked={look.accent === a}
              aria-label={`${accentNames[a]}, accent color`}
              title={accentNames[a]}
              key={a}
              data-accent-swatch={a}
              onClick={() => setAppearance({ accent: a })}
              data-testid={`accent-${a}`}
            >
              <i />
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
