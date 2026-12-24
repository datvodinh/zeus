import { Row } from "@app/ui";
import type { ReactNode } from "react";
import type { Standing } from "./settingRow.ts";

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
      return <Row label={label} value={value} testId={testId} />;
    case "local":
      return <Row label={label} sub="Set on the machine itself" value={value} testId={testId} />;
    case "applying":
      return <Row label={label} right={control} className="going" testId={testId} />;
    case "offline":
      return <Row label={label} sub="When it is back online" right={control} testId={testId} />;
    case "failed":
      return (
        <Row
          label={label}
          sub={<span className="red in-full">{error}</span>}
          right={control}
          testId={testId}
        />
      );
    case "open":
      return <Row label={label} right={control} testId={testId} />;
  }
}
