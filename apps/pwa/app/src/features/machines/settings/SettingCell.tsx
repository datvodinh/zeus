import { Dots } from "@app/ui";
import type { ReactNode } from "react";
import { MCell } from "../../../components/form/MCell.tsx";
import type { Standing } from "./settingRow.ts";

/** One setting: its control while it is yours to change, else what holds and why it cannot change here. */
export function SettingCell({
  label,
  standing,
  error,
  value,
  control,
  testId,
}: {
  label: string;
  standing: Standing;
  error?: string | undefined;
  value: string;
  control: ReactNode;
  testId: string;
}) {
  switch (standing) {
    case "locked":
      return <MCell label={label} value={value} testId={testId} />;
    case "local":
      return <MCell label={label} sub="Set on this computer" value={value} testId={testId} />;
    case "applying":
      return <MCell label={label} value={<Dots small />} testId={testId} />;
    case "offline":
      return <MCell label={label} sub="When it is back online" right={control} testId={testId} />;
    case "failed":
      return (
        <MCell
          label={label}
          sub={
            <span className="err" style={{ whiteSpace: "normal" }}>
              {error}
            </span>
          }
          right={control}
          testId={testId}
        />
      );
    case "open":
      return <MCell label={label} right={control} testId={testId} />;
  }
}
