import type { ReactNode } from "react";
import { Page } from "../../components/chrome/Page.tsx";
import { backTo } from "../../lib/router.ts";
import { Accounts } from "./Accounts.tsx";
import { Approvals } from "./Approvals.tsx";
import { Backup } from "./Backup.tsx";
import { LookCard } from "./LookCard.tsx";
import { Notifications } from "./Notifications.tsx";
import { type Tab, titleOf } from "./pages.ts";

const bodies: Record<Tab, () => ReactNode> = {
  accounts: Accounts,
  appearance: General,
  approvals: Approvals,
  backup: Backup,
};

function General() {
  return (
    <>
      <LookCard />
      <Notifications />
    </>
  );
}

export function SettingsBody({ tab }: { tab: Tab }) {
  const Body = bodies[tab];
  return <Body />;
}

export function SettingsPage({ tab }: { tab: Tab }) {
  return (
    <Page title={titleOf(tab)} back={backTo("/settings")} backLabel="Settings" testId={`settings-${tab}`}>
      <SettingsBody tab={tab} />
    </Page>
  );
}
