import { Row, Rows } from "@app/ui";
import { Page } from "../../components/chrome/Page.tsx";
import { Face } from "../../components/glass/index.ts";
import { useAuth } from "../../hooks/useAuth.ts";
import { useBackups } from "../../hooks/useBackups.ts";
import { useSettings } from "../../hooks/useSettings.ts";
import { navigate } from "../../lib/router.ts";
import { backupTime } from "../../lib/settings/backup.ts";
import { LookCard } from "./LookCard.tsx";
import { Notifications } from "./Notifications.tsx";
import { modeLabel } from "./options.ts";
import { type Tab, titleOf } from "./pages.ts";
import { SignOut } from "./SignOut.tsx";

function useBackupWords(): string {
  const { on, loaded, backups } = useBackups();
  if (!loaded) return "";
  const last = Math.max(0, ...backups.map((b) => Number(b.atMs)));
  return on ? backupTime(last) || "On" : "Off";
}

export function AccountPage({ onClose }: { onClose: () => void }) {
  const { auth } = useAuth();
  const { s } = useSettings();
  const backup = useBackupWords();
  const pages: [Tab, string][] = [
    ["accounts", auth.email ?? ""],
    ["approvals", s ? modeLabel(s.agentMode) : ""],
    ["backup", backup],
  ];
  return (
    <Page back={onClose} backLabel="Close" close calm testId="settings-phone">
      <div className="who">
        <Face size={104} />
        <h1 className="t-title">{auth.name || auth.email}</h1>
      </div>
      <LookCard />
      <Notifications />
      <Rows>
        {pages.map(([tab, value]) => (
          <Row
            key={tab}
            label={titleOf(tab)}
            value={value}
            go
            onClick={() => navigate(`/settings/${tab}`)}
            testId={`go-${tab}`}
          />
        ))}
      </Rows>
      <SignOut />
    </Page>
  );
}
