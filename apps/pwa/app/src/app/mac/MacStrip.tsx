import { Badge, cx, Icon, type IconName } from "@app/ui";
import type { MouseEvent } from "react";
import { Face } from "../../components/glass/index.ts";
import { useInboxCount } from "../../features/inbox/index.ts";
import { useAuth } from "../../hooks/useAuth.ts";
import { navigate } from "../../lib/router.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { addressOf } from "./pane.ts";
import { placeOf, sideTip } from "./side.ts";

function Spot({
  icon,
  name,
  on,
  to,
  count = 0,
  testId,
}: {
  icon: IconName;
  name: string;
  on: boolean;
  to: string;
  count?: number;
  testId: string;
}) {
  const go = (e: MouseEvent) => {
    e.preventDefault();
    navigate(to);
  };
  return (
    <a
      href={to}
      className={cx("spot", on && "on")}
      title={name}
      aria-label={count > 0 ? `${name}, ${count} waiting` : name}
      aria-current={on ? "page" : undefined}
      onClick={go}
      data-testid={testId}
    >
      <span className="tip">
        <Icon name={icon} size={20} />
        <Badge count={count} testId="inbox-badge" />
      </span>
    </a>
  );
}

/** The places of the app, and you at the foot. They stand at the edge of the window in every state, on a strip as wide as
 *  they are. The button that brings hidden projects back comes over you, so no place moves for it. */
export function MacStrip({ path, project, onShow }: { path: string; project?: string; onShow?: () => void }) {
  const { auth } = useAuth();
  const count = useInboxCount();
  const at = placeOf(path);
  const you = auth.name || auth.email || "You";
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its icons
    <nav className="rail" aria-label="Places" onKeyDown={arrowKeys} data-testid="places">
      <Spot
        icon="chats"
        name="Projects"
        on={at === "/"}
        to={project ? addressOf(`/p/${project}`) : "/"}
        testId="side-chats"
      />
      <Spot icon="inbox" name="Inbox" on={at === "/inbox"} to="/inbox" count={count} testId="side-inbox" />
      <Spot
        icon="calendar"
        name="Agenda"
        on={at === "/schedules"}
        to={addressOf("/schedules")}
        testId="side-schedules"
      />
      <Spot
        icon="monitor"
        name="Machines"
        on={at === "/machines"}
        to={addressOf("/machines")}
        testId="side-machines"
      />
      <Spot
        icon="agent"
        name="Agents"
        on={at === "/machines/agents"}
        to="/machines/agents"
        testId="side-agents"
      />
      <Spot
        icon="key"
        name="Keys"
        on={at === "/machines/connections"}
        to="/machines/connections"
        testId="side-keys"
      />
      {onShow && (
        <button
          type="button"
          className="spot shows"
          aria-label="Show Sidebar"
          title={sideTip("Show")}
          onClick={onShow}
          data-testid="show-sidebar"
        >
          <Icon name="sidebar" size={20} />
        </button>
      )}
      <button
        type="button"
        className="spot you"
        title={`${you}, Settings`}
        aria-label={`${you}, settings`}
        onClick={() => navigate("/settings")}
        data-testid="side-account"
      >
        <Face size={28} />
      </button>
    </nav>
  );
}
