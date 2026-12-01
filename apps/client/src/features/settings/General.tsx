import type { Settings } from "@app/protocol";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { Appearance } from "./Appearance.tsx";

export type Save = (p: Partial<Settings>) => Promise<void>;

export function General({ s, save }: { s: Settings; save: Save }) {
  const zones = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.(
    "timeZone",
  ) ?? [s.timeZone];
  return (
    <>
      <Appearance />
      <Grp>
        <MCell
          label="Time zone"
          right={
            <Popup
              label="Time zone"
              value={s.timeZone}
              onChange={(v) => void save({ timeZone: v })}
              options={[...new Set([s.timeZone, ...zones])].map((z) => ({ value: z, label: z }))}
            />
          }
        />
        <MCell
          label="Model for new threads"
          right={
            <ModelPopup
              harness="claude-code"
              label="Model for new threads"
              value={s.defaultWorkerModel}
              onChange={(v) => void save({ defaultWorkerModel: v })}
            />
          }
        />
      </Grp>
    </>
  );
}
