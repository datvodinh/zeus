import type { Settings } from "@app/protocol";
import { Icon } from "@app/ui";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Accounts } from "./Accounts.tsx";
import { Advanced } from "./Advanced.tsx";
import { Approvals } from "./Approvals.tsx";
import { Backup } from "./Backup.tsx";
import { General } from "./General.tsx";
import { SettingsList } from "./SettingsList.tsx";
import { Usage } from "./Usage.tsx";

const pages: Record<string, string> = {
  usage: "Usage",
  general: "General",
  accounts: "Accounts",
  approvals: "Agents Ask Before",
  backup: "Backup",
  advanced: "Advanced",
};

/**
 * Settings (the Mac's Settings window, 558 wide over the app; the iPhone's Account page): the list of SettingsList,
 * and each row's page pushed in its place with a back button. Usage (meters and limits), General, Accounts, Agents Ask
 * Before (how you approve, defaults by environment, standing rules), Backup and Advanced.
 */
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
        {cur === "backup" && <Backup />}
        {cur === "advanced" && <Advanced s={settings.data} save={save} />}
      </div>
    )
  );
  if (!wide)
    return (
      <>
        <Tbar
          large={!cur}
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
      <div className="setwin" data-testid="settings">
        <div className="sethead">
          {cur ? (
            <button
              type="button"
              className="gbtn glass"
              aria-label="Back"
              onClick={() => navigate("/settings", true)}
            >
              <Icon name="chevL" size="s" />
            </button>
          ) : (
            <button
              type="button"
              className="gbtn glass"
              aria-label="Close"
              onClick={close}
              data-testid="settings-close"
            >
              <Icon name="x" size="s" />
            </button>
          )}
          <b data-testid="title">{title}</b>
          <span className="sp36" />
        </div>
        <div className="setbody">{body}</div>
      </div>
    </div>
  );
}

/** Closes the Settings window: back to the page under it. */
function close() {
  const last = localStorage.getItem("lastProject");
  navigate(last ? `/p/${last}` : "/", true);
}
