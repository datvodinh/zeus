import type { MachineVm } from "@app/client";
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
  computers,
}: {
  hosts: MachineVm[];
  value: string;
  onChange: (id: string) => void;
  onAdd: () => void;
  /** How many computers are approved, to say why none can host. */
  computers: number;
}) {
  if (hosts.length === 0)
    return (
      <MCell
        testId="coordinator-missing"
        label={
          <span className="col" style={{ gap: 1 }}>
            <span>Coordinator</span>
            <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
              {computers === 0
                ? "No computer yet. A project’s coordinator runs on one of yours."
                : "None of your computers can run a coordinator."}
            </span>
          </span>
        }
        right={
          <button
            type="button"
            className="mbtn"
            style={{ marginLeft: "auto", flex: "none" }}
            onClick={onAdd}
            data-testid="coordinator-add"
          >
            Pair a Computer
          </button>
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
