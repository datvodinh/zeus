import type { Settings } from "@app/protocol";
import { Icon, type IconName } from "@app/ui";
import { type ReactNode, useEffect } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { navigate } from "../../lib/router.ts";
import { Accounts } from "./Accounts.tsx";
import { Appearance } from "./Appearance.tsx";
import { Approvals } from "./Approvals.tsx";
import { Backup } from "./Backup.tsx";
import { General, type Save } from "./General.tsx";
import { NetworkPage } from "./network/NetworkPage.tsx";
import { quiet, quietLabel } from "./options.ts";
import { TextSize } from "./TextSize.tsx";
import { Usage } from "./Usage.tsx";

const tabs: { key: string; label: string; icon: IconName }[] = [
  { key: "general", label: "General", icon: "gear" },
  { key: "appearance", label: "Appearance", icon: "eye" },
  { key: "approvals", label: "Approvals", icon: "shield" },
  { key: "notifications", label: "Notifications", icon: "bell" },
  { key: "network", label: "Network", icon: "globe" },
  { key: "accounts", label: "Account", icon: "person" },
  { key: "usage", label: "Usage", icon: "bars" },
];

// A phone's page that is part of a tab here: Usage holds Advanced's limits, Account holds Backup.
const within: Record<string, string> = { advanced: "usage", backup: "accounts" };
const last = "settingsTab";

const part = (id: string, body: ReactNode) => (
  <div className="col vs setpage" data-testid={`settings-${id}`}>
    {body}
  </div>
);

/** The tab an address opens on the desk; with none, the one you had open last (design system 03, Settings). */
export function deskTab(page?: string): string {
  const key = within[page ?? ""] ?? page ?? localStorage.getItem(last) ?? "";
  return tabs.some((t) => t.key === key) ? key : "general";
}

/** Settings on the desk (design system 03, Settings): one window with a tab for each group, as a Mac's Settings
 * window has. Every control is in its tab; nothing opens a second page. */
export function SettingsTabs({
  page,
  s,
  save,
  reload,
  onClose,
}: {
  page?: string;
  s?: Settings;
  save: Save;
  reload: () => void;
  onClose: () => void;
}) {
  const tab = deskTab(page);
  useEffect(() => localStorage.setItem(last, tab), [tab]);
  useEffect(() => {
    // A sheet or a menu over the window takes Escape itself; the recovery phrase's sheet has no way out but its button.
    const over = () => document.querySelector(".msheet, .cmenu") !== null;
    const key = (e: KeyboardEvent) => e.key === "Escape" && !e.defaultPrevented && !over() && onClose();
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  return (
    <div className="setwin tabbed" role="dialog" aria-label="Settings" data-testid="settings">
      <div className="settabs" role="tablist" aria-label="Settings">
        {tabs.map((t) => (
          <button
            key={t.key}
            type="button"
            role="tab"
            aria-selected={t.key === tab}
            className={t.key === tab ? "settab on" : "settab"}
            onClick={() => navigate(`/settings/${t.key}`, true)}
            data-testid={`go-${t.key}`}
          >
            <Icon name={t.icon} />
            <span>{t.label}</span>
          </button>
        ))}
        <button
          type="button"
          className="gbtn plain setclose"
          aria-label="Close"
          title="Close (Esc)"
          onClick={onClose}
          data-testid="settings-close"
        >
          <Icon name="x" size="s" />
        </button>
      </div>
      <div className="setbody" role="tabpanel" aria-label={tabs.find((t) => t.key === tab)?.label}>
        {tab === "appearance" &&
          part(
            "appearance",
            <>
              <div>
                <div className="mh">Text size</div>
                <TextSize />
              </div>
              <Appearance />
            </>,
          )}
        {tab === "accounts" && (
          <>
            {part("accounts", <Accounts />)}
            {part("backup", <Backup />)}
          </>
        )}
        {s && tab === "general" && part("general", <General s={s} save={save} />)}
        {s && tab === "usage" && part("usage", <Usage s={s} save={save} />)}
        {s && tab === "approvals" && part("approvals", <Approvals s={s} save={save} />)}
        {s && tab === "network" && part("network", <NetworkPage s={s} reload={reload} />)}
        {s &&
          tab === "notifications" &&
          part(
            "notifications",
            <Grp>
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
            </Grp>,
          )}
      </div>
    </div>
  );
}
