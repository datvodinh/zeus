import type { MachineVm } from "@app/client";
import { Icon } from "@app/ui";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";

/** The computers that can run a coordinator, and the one a new project takes unless you choose another. */
export function hostsOf(machines: MachineVm[]): { hosts: MachineVm[]; first: string } {
  const hosts = machines.filter((m) => m.status === "approved" && m.canHost);
  return { hosts, first: (hosts.find((m) => m.online) ?? hosts[0])?.id ?? "" };
}

/** New Project's Coordinator row: the computer the project's coordinator runs on. */
export function CoordinatorRow({
  hosts,
  value,
  onChange,
  onAdd,
}: {
  hosts: MachineVm[];
  value: string;
  onChange: (id: string) => void;
  onAdd: () => void;
}) {
  if (hosts.length === 0)
    return (
      <MCell
        label="Add a Machine"
        onClick={onAdd}
        testId="coordinator-add"
        right={
          <span className="v">
            <Icon name="chevR" size="s" />
          </span>
        }
      />
    );
  const name = hosts.find((m) => m.id === value)?.name ?? "";
  if (hosts.length === 1) return <MCell label="Coordinator" value={name} testId="coordinator-row" />;
  return (
    <MCell
      label="Coordinator"
      testId="coordinator-row"
      right={
        <Popup
          label="Coordinator"
          value={value}
          onChange={onChange}
          options={hosts.map((m) => ({
            value: m.id,
            label: m.online ? m.name : `${m.name} · Offline`,
            disabled: !m.online && m.id !== value,
          }))}
          testId="project-coordinator"
        />
      }
    />
  );
}
