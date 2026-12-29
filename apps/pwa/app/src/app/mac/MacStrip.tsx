import { Badge, cx, Icon, type IconName } from "@app/ui";
import type { CSSProperties, MouseEvent } from "react";
import { Face } from "../../components/glass/index.ts";
import { useInboxCount } from "../../features/inbox/index.ts";
import { useAuth } from "../../hooks/useAuth.ts";
import { navigate } from "../../lib/router.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { addressOf } from "./pane.ts";
import { type Spot as Place, placeOf, sideTip } from "./side.ts";

/** Its name beside the strip, while no list stands there. */
const TabName = ({ name }: { name: string }) => (
  <span className="tab-name" aria-hidden="true">
    {name}
  </span>
);

function Spot({
  icon,
  name,
  on,
  to,
  count = 0,
  alone,
  testId,
}: {
  icon: IconName;
  name: string;
  on: boolean;
  to: string;
  count?: number;
  alone: boolean;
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
      title={alone ? undefined : name}
      aria-label={count > 0 ? `${name}, ${count} waiting` : name}
      aria-current={on ? "page" : undefined}
      onClick={go}
      data-testid={testId}
    >
      <span className="tip">
        <Icon name={icon} size={20} />
        <Badge count={count} testId="inbox-badge" />
      </span>
      {alone && <TabName name={name} />}
    </a>
  );
}

/** From the top, as the icons stand. */
const order: Place[] = [
  "/",
  "/inbox",
  "/schedules",
  "/machines",
  "/machines/agents",
  "/machines/connections",
];

/** The places of the app, and you at the foot. They stand at the edge of the window in every state, on a strip as wide as
 *  they are. While the projects are hidden all of it that has no icon brings them back. */
export function MacStrip({
  path,
  project,
  alone,
  onShow,
}: {
  path: string;
  project?: string;
  alone: boolean;
  onShow?: () => void;
}) {
  const { auth } = useAuth();
  const count = useInboxCount();
  const at = placeOf(path);
  const you = auth.name || auth.email || "You";
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its icons
    <nav className="rail" aria-label="Places" onKeyDown={arrowKeys} data-testid="places">
      <span className="lit" style={{ "--n": order.indexOf(at) } as CSSProperties} aria-hidden="true" />
      <Spot
        icon="chats"
        name="Projects"
        on={at === "/"}
        to={project ? addressOf(`/p/${project}`) : "/"}
        alone={alone}
        testId="side-chats"
      />
      <Spot
        icon="inbox"
        name="Inbox"
        on={at === "/inbox"}
        to="/inbox"
        count={count}
        alone={alone}
        testId="side-inbox"
      />
      <Spot
        icon="calendar"
        name="Agenda"
        on={at === "/schedules"}
        to={addressOf("/schedules")}
        alone={alone}
        testId="side-schedules"
      />
      <Spot
        icon="monitor"
        name="Machines"
        on={at === "/machines"}
        to={addressOf("/machines")}
        alone={alone}
        testId="side-machines"
      />
      <Spot
        icon="agent"
        name="Agents"
        on={at === "/machines/agents"}
        to="/machines/agents"
        alone={alone}
        testId="side-agents"
      />
      <Spot
        icon="key"
        name="Keys"
        on={at === "/machines/connections"}
        to="/machines/connections"
        alone={alone}
        testId="side-keys"
      />
      {onShow && (
        <button
          type="button"
          className="opens"
          aria-label="Show Sidebar"
          onClick={onShow}
          data-testid="show-sidebar"
        >
          <TabName name={sideTip("Show")} />
        </button>
      )}
      <button
        type="button"
        className="spot you"
        title={alone ? undefined : `${you}, Settings`}
        aria-label={`${you}, settings`}
        onClick={() => navigate("/settings")}
        data-testid="side-account"
      >
        <Face size={28} className="seat" />
        {alone && <TabName name="Settings" />}
      </button>
    </nav>
  );
}
