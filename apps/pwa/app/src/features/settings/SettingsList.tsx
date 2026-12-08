import { signOut } from "@app/client";
import type { Settings } from "@app/protocol";
import { Icon, Toggle } from "@app/ui";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Appearance } from "./Appearance.tsx";
import { quiet, quietLabel } from "./options.ts";

const chev = <Icon name="chevR" size="s" />;

/**
 * Settings as one list (the iPhone's Account page and the Mac's Settings window, design system 8): you and Backup,
 * Appearance, Questions, Notifications, then General, Usage and Advanced, and Sign Out. On a phone the Machines,
 * Agents and Credentials rows are here too; on the Mac they are in the sidebar.
 */
export function SettingsList() {
  const c = useClient();
  const { auth } = useAuth();
  const wide = useWideWindow();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const backup = useLoad((c) => c.call("backupList", {}, "backups"), []);
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const s = settings.data;
  const save = async (patch: Partial<Settings>) => {
    if (!s) return;
    try {
      await c.request("settingsSet", { ...s, ...patch });
      settings.reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const name = auth.name || auth.email || "?";
  const unlock = wide ? "Touch ID for production" : "Face ID for production";
  return (
    <div className="col vs setlist" data-testid="settings-phone">
      <div className="mgrp">
        <button
          type="button"
          className="mcell profile"
          onClick={() => navigate("/settings/accounts")}
          data-testid="profile"
        >
          <span className="pinit">{name.trim().slice(0, 1).toUpperCase()}</span>
          <span className="col pname">
            <b>{name}</b>
            {auth.github && <small>GitHub {auth.github}</small>}
          </span>
          <span className="v">{chev}</span>
        </button>
        <MCell
          label="Backup"
          value={
            <>
              {backup.data?.publicKey ? "On" : "Off"} {chev}
            </>
          }
          onClick={() => navigate("/settings/backup")}
          testId="backup"
        />
      </div>
      <Appearance />
      {!wide && (
        <Grp>
          <MCell
            label="Machines"
            value={String(fleet.machines.filter((m) => m.status === "approved").length)}
            onClick={() => navigate("/machines")}
            testId="go-machines"
          />
          <MCell
            label="Agents"
            value={String(agents.data?.agents.length ?? 0)}
            onClick={() => navigate("/machines/agents")}
            testId="go-agents"
          />
          <MCell
            label="Credentials"
            value={String(creds.data?.credentials.length ?? 0)}
            onClick={() => navigate("/machines/credentials")}
            testId="go-credentials"
          />
        </Grp>
      )}
      {s && (
        <>
          <Grp head="Questions">
            <MCell
              label="Agents Ask Before"
              onClick={() => navigate("/settings/approvals")}
              value={chev}
              testId="ask-before"
            />
            <MCell
              label={unlock}
              right={
                <Toggle
                  on={s.approveProdWith !== "hold"}
                  label={unlock}
                  onChange={(v) => void save({ approveProdWith: v ? "hold_passkey" : "hold" })}
                />
              }
            />
          </Grp>
          <Grp head="Notifications">
            <MCell
              label="Quiet Hours"
              right={
                <Popup
                  label="Quiet hours"
                  value={s.quietHours}
                  onChange={(v) => void save({ quietHours: v })}
                  options={[...new Set([s.quietHours, ...quiet])].map((q) => ({
                    value: q,
                    label: quietLabel(q),
                  }))}
                />
              }
            />
          </Grp>
          <Grp>
            <MCell
              label="General"
              onClick={() => navigate("/settings/general")}
              value={chev}
              testId="go-general"
            />
            <MCell label="Usage" onClick={() => navigate("/settings/usage")} value={chev} testId="go-usage" />
            <MCell
              label="Advanced"
              onClick={() => navigate("/settings/advanced")}
              value={chev}
              testId="go-advanced"
            />
          </Grp>
        </>
      )}
      <div className="mgrp">
        <button
          type="button"
          className="mcell signout"
          onClick={() => void signOut().then(() => location.assign("/"))}
          data-testid="sign-out"
        >
          Sign Out
        </button>
      </div>
    </div>
  );
}
