import type { Settings } from "@app/protocol";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { navigate, pageUnderSettings } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Accounts } from "./Accounts.tsx";
import { Advanced } from "./Advanced.tsx";
import { Approvals } from "./Approvals.tsx";
import { Backup } from "./Backup.tsx";
import { General } from "./General.tsx";
import { NetworkPage } from "./network/NetworkPage.tsx";
import { SettingsList } from "./SettingsList.tsx";
import { SettingsTabs } from "./SettingsTabs.tsx";
import { Usage } from "./Usage.tsx";

const pages: Record<string, string> = {
  usage: "Usage",
  general: "General",
  accounts: "Accounts",
  approvals: "Agents Ask Before",
  network: "Network",
  backup: "Backup",
  advanced: "Advanced",
};

// Settings: on the desk a window with a tab for each group (`SettingsTabs`); on a phone the Account page, whose
// rows push their pages.
export function SettingsScreen({ tab, id }: { tab?: string; id?: string }) {
  const wide = useWideWindow();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const c = useClient();
  const save = async (patch: Partial<Settings>) => {
    if (!settings.data) return;
    try {
      await c.request("settingsSet", { ...settings.data, ...patch });
      settings.reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const cur = tab && tab in pages ? tab : undefined;
  const title = cur ? (pages[cur] ?? "") : "Settings";
  const body = !cur ? (
    <SettingsList />
  ) : (
    settings.data && (
      <div className="col vs setpage" data-testid={`settings-${cur}`}>
        {cur === "usage" && <Usage s={settings.data} save={save} />}
        {cur === "general" && <General s={settings.data} save={save} />}
        {cur === "accounts" && <Accounts />}
        {cur === "approvals" && <Approvals s={settings.data} save={save} />}
        {cur === "network" && <NetworkPage s={settings.data} reload={settings.reload} />}
        {cur === "backup" && <Backup />}
        {cur === "advanced" && <Advanced s={settings.data} save={save} />}
      </div>
    )
  );
  if (!wide)
    return (
      <>
        <Tbar
          title={title}
          left={
            cur ? (
              <Back to={id ? `/settings/${cur}` : "/settings"} label="Settings" />
            ) : (
              <Back to="/" label="Projects" />
            )
          }
        />
        {body}
      </>
    );
  return (
    <div className="setwin-wrap" onMouseDown={(e) => e.target === e.currentTarget && close()}>
      <SettingsTabs page={tab} s={settings.data} save={save} reload={settings.reload} onClose={close} />
    </div>
  );
}

/** Closes the Settings window: back to the page under it. */
function close() {
  const page = pageUnderSettings();
  const last = localStorage.getItem("lastProject");
  navigate(page || (last ? `/p/${last}` : "/"), true);
}
