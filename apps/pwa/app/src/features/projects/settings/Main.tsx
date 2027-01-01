import type { Project } from "@app/protocol";
import { Row, Rows, Toggle } from "@app/ui";
import { useState } from "react";
import { Popup } from "../../../components/form/Popup.tsx";
import { SavedTitle, SavedWords } from "../../../components/form/SavedField.tsx";
import { Face } from "../../../components/glass/index.ts";
import { flagProject } from "../../../components/menu/rows.ts";
import { RepositorySheet } from "../../../components/repository/RepositorySheet.tsx";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { navigate } from "../../../lib/router.ts";
import { Integration } from "./Integration.tsx";
import type { ProjectEdit } from "./useProjectEdit.ts";

export type Part = "look" | "machines" | "reads";

const seen = [
  { value: "project", label: "Every thread" },
  { value: "tree", label: "Only their own" },
];

export function Main({
  p,
  edit,
  onOpen,
  onClose,
}: {
  p: Project;
  edit: ProjectEdit;
  onOpen: (part: Part) => void;
  onClose: () => void;
}) {
  const c = useClient();
  const { reload } = useProjects();
  const [choosing, setChoosing] = useState(false);
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const host = machines.find((m) => m.id === p.coordinatorMachine)?.name || p.lostWith || "None";
  const code =
    p.repository ||
    (p.repos.length === 1 ? p.repos[0] : p.repos.length ? `${p.repos.length} repositories` : "None");
  const reads = p.readableRepositories;
  const asks = !p.repository && !p.lostWith;
  return (
    <>
      <div className="who">
        <button
          type="button"
          className="press"
          aria-label="Appearance"
          onClick={() => onOpen("look")}
          data-testid="project-look"
        >
          <Face look={edit.look} whole />
        </button>
        <SavedTitle
          label="Name"
          value={edit.name}
          onSave={(name) => edit.save({ name })}
          testId="project-name"
        />
      </div>
      <SavedWords
        label="How should I work here?"
        value={edit.instructions}
        onSave={(instructions) => edit.save({ instructions })}
        testId="project-instructions"
      />
      {p.repository ? (
        <>
          <Integration project={p.id} repository={p.repository} />
          <Rows>
            <Row
              label="Also reads"
              value={reads.length > 1 ? `${reads.length} repositories` : reads[0] || "None"}
              go
              onClick={() => onOpen("reads")}
              testId="project-reads"
            />
          </Rows>
        </>
      ) : (
        <Rows>
          <Row
            label="Code"
            value={code}
            go={asks}
            onClick={asks ? () => setChoosing(true) : undefined}
            testId="project-code"
          />
        </Rows>
      )}
      <Rows>
        <Row label="Machines" value={host} go onClick={() => onOpen("machines")} testId="project-machines" />
        <Row
          label="Threads can read"
          right={
            <Popup
              label="Threads can read"
              value={edit.visibility}
              options={seen}
              onChange={(sessionVisibility) => edit.save({ sessionVisibility })}
              testId="project-visibility"
            />
          }
        />
      </Rows>
      <Rows>
        <Row
          label="Mute"
          right={
            <Toggle
              on={p.muted}
              label="Mute"
              onChange={(muted) => void flagProject(c, p, { muted }, reload)}
              testId="project-mute"
            />
          }
        />
        <Row
          label="Archive"
          danger
          onClick={() => {
            onClose();
            navigate("/", true);
            void flagProject(c, p, { archived: true }, reload, "Archived");
          }}
          testId="project-archive"
        />
      </Rows>
      {choosing && <RepositorySheet project={p} onClose={() => setChoosing(false)} />}
    </>
  );
}
