import { Icon, type IconName } from "@app/ui";
import { useInboxCount } from "../features/inbox/index.ts";
import { navigate, tabPaths } from "../lib/router.ts";

/** The phone's floating glass tab bar, the iPhone's four tabs (`App/Root.swift`, `PhoneRoot`), on the top-level
 * pages only. Search is the Projects page's field and the Library is the Overview's Files tab. */
export function PhoneTabs({ path }: { path: string }) {
  const badge = useInboxCount();
  if (!tabPaths.has(path)) return null;
  const on = path === "/search" ? "/" : path;
  return (
    <div className="tabsbar" data-testid="tab-bar">
      <div className="tabs glass">
        <Tab to="/" icon="chats" label="Projects" on={on === "/"} />
        <Tab to="/inbox" icon="inbox" label="Inbox" on={on === "/inbox"} badge={badge} />
        <Tab to="/schedules" icon="calendar" label="Schedules" on={on === "/schedules"} />
        <Tab to="/machines" icon="monitor" label="Machines" on={on === "/machines"} />
      </div>
    </div>
  );
}

function Tab({
  to,
  icon,
  label,
  on,
  badge,
}: {
  to: string;
  icon: IconName;
  label: string;
  on: boolean;
  badge?: number;
}) {
  return (
    <button type="button" className={`tab ${on ? "on" : ""}`} onClick={() => navigate(to)} aria-label={label}>
      <Icon name={icon} />
      {label}
      {badge ? (
        <span className="badge" data-testid={`${icon}-badge`}>
          {badge}
        </span>
      ) : null}
    </button>
  );
}
