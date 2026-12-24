import { Row, Rows } from "@app/ui";
import { Popup } from "../../components/form/Popup.tsx";
import { useSettings } from "../../hooks/useSettings.ts";
import { quiet, quietLabel } from "./options.ts";

export function Notifications() {
  const { s, save } = useSettings();
  if (!s) return null;
  return (
    <Rows>
      <Row
        label="Quiet hours"
        right={
          <Popup
            label="Quiet hours"
            value={s.quietHours}
            onChange={(v) => save({ quietHours: v })}
            options={[...new Set([...quiet, s.quietHours])].map((q) => ({ value: q, label: quietLabel(q) }))}
            testId="quiet-hours"
          />
        }
      />
    </Rows>
  );
}
