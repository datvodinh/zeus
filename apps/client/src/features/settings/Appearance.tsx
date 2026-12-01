import { Segmented } from "@app/ui";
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
 * Settings > Appearance (design system 57): System, Dark or Light in the kit's segmented control, then five accent
 * swatches. A choice applies at
 * once and is kept on this device only. No names on screen: each swatch has an aria-label and a title.
 */
export function Appearance() {
  const look = useAppearance();
  return (
    <div data-testid="appearance">
      <div className="mh">Appearance</div>
      <div className="mgrp">
        <div className="apmode formseg" data-testid="appearance-mode" data-mode={look.mode}>
          <Segmented
            options={modes.map((m) => modeNames[m])}
            selected={modes.indexOf(look.mode)}
            onSelect={(i) => setAppearance({ mode: modes[i] ?? "system" })}
            label="Mode"
          />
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
