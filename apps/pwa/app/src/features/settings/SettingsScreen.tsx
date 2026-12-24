import { useDesk } from "@app/ui";
import { backTo, pageUnderSettings } from "../../lib/router.ts";
import { AccountPage } from "./AccountPage.tsx";
import { deskTab, pageOf } from "./pages.ts";
import { SettingsPage } from "./SettingsPage.tsx";
import { Window } from "./Window.tsx";

function close() {
  const last = localStorage.getItem("lastProject");
  backTo(pageUnderSettings() || (last ? `/p/${last}` : "/"))();
}

export function SettingsScreen({ tab }: { tab?: string }) {
  if (useDesk()) return <Window tab={deskTab(tab)} onClose={close} />;
  const page = pageOf(tab);
  return page && page !== "appearance" ? <SettingsPage tab={page} /> : <AccountPage onClose={close} />;
}
