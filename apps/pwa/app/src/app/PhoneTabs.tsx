import { Badge, cx, Icon, IconButton, type IconName } from "@app/ui";
import type { CSSProperties } from "react";
import { useInboxCount } from "../features/inbox/index.ts";
import { navigate, tabPaths } from "../lib/router.ts";

const tabs: [string, IconName, string][] = [
  ["/", "chats", "Projects"],
  ["/inbox", "inbox", "Inbox"],
  ["/schedules", "calendar", "Agenda"],
  ["/machines", "monitor", "Machines"],
];

export function PhoneTabs({ path }: { path: string }) {
  const count = useInboxCount();
  if (!tabPaths.has(path) || path === "/search") return null;
  const at = tabs.findIndex(([to]) => to === path || (to !== "/" && path.startsWith(`${to}/`)));
  return (
    <div className="bar" data-testid="tab-bar">
      <nav
        className="glass tabs"
        aria-label="Pages"
        style={{ "--n": tabs.length, "--at": Math.max(0, at) } as CSSProperties}
      >
        <span className="lens" />
        {tabs.map(([to, icon, label], i) => (
          <button
            key={to}
            type="button"
            className={cx("tab", i === at && "on")}
            aria-label={icon === "inbox" && count ? `${label}, ${count} waiting` : label}
            aria-current={i === at ? "page" : undefined}
            onClick={() => navigate(to)}
          >
            <Icon name={icon} size={25} />
            {icon === "inbox" && <Badge count={count} testId="inbox-badge" />}
          </button>
        ))}
      </nav>
      <IconButton
        icon="search"
        label="Search"
        size={24}
        weight={2.2}
        glass
        className="find"
        onClick={() => navigate("/search")}
        testId="open-search"
      />
    </div>
  );
}
