import type { CoordinatorHost } from "@app/protocol";
import { IconButton, Row, Rows, Sheet } from "@app/ui";
import { useRef, useState } from "react";
import { AgentMark } from "../../components/agents/AgentMark.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { hostHarnesses } from "../../lib/names.ts";
import { agentName, hostOf, moved } from "./agents.ts";

export function HostsSheet({
  hosts,
  setHosts,
  onClose,
}: {
  hosts: CoordinatorHost[];
  setHosts: (hosts: CoordinatorHost[]) => void;
  onClose: () => void;
}) {
  const [drag, setDrag] = useState<number | null>(null);
  const add = useRef<HTMLDivElement>(null);
  const choose = () => {
    const from = add.current;
    if (!from || !toggles(from)) return;
    openMenu({
      from,
      label: "Add an agent",
      items: hostHarnesses.map((h) => ({
        label: agentName(h),
        onSelect: () => setHosts([...hosts, hostOf(h)]),
        testId: `add-${h}`,
      })),
    });
  };
  return (
    <Sheet title="Runs your projects" onClose={onClose} testId="hosts-sheet">
      <p className="t-sub t2 lead">The first one runs them. When it is busy, the next one steps in.</p>
      <Rows testId="hosts">
        {hosts.map((h, i) => (
          <div
            key={`${h.harness}:${h.model}:${i}`}
            className="k-host"
            data-held={drag === i || undefined}
            draggable
            onDragStart={() => setDrag(i)}
            onDragEnd={() => setDrag(null)}
            onDragOver={(e) => e.preventDefault()}
            onDrop={() => {
              if (drag !== null && drag !== i) setHosts(moved(hosts, drag, i));
              setDrag(null);
            }}
            data-testid="host"
          >
            <AgentMark harness={h.harness} />
            <span className="grow one">{agentName(h.harness)}</span>
            <ModelPopup
              harness={h.harness}
              value={h.model}
              onChange={(model) => setHosts(hosts.map((x, j) => (j === i ? hostOf(x.harness, model) : x)))}
            />
            {i > 0 && (
              <IconButton
                icon="chevU"
                label={`Move ${agentName(h.harness)} up`}
                size={13}
                onClick={() => setHosts(moved(hosts, i, i - 1))}
                testId="host-up"
              />
            )}
            {hosts.length > 1 && (
              <IconButton
                icon="x"
                label={`Remove ${agentName(h.harness)}`}
                size={13}
                onClick={() => setHosts(hosts.filter((_, j) => j !== i))}
                testId="host-remove"
              />
            )}
          </div>
        ))}
      </Rows>
      <div className="rows" ref={add}>
        <Row label="Add an Agent" onClick={choose} testId="add-host" />
      </div>
    </Sheet>
  );
}
