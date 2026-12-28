import { Button, Row, Rows, Sheet, useDesk, useLeave } from "@app/ui";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { Page } from "../../components/chrome/Page.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { Face } from "../../components/glass/index.ts";
import { LookPicker, LookSheet } from "../../components/look/index.ts";
import { RepositoryPicker } from "../../components/repository/RepositoryPicker.tsx";
import { type Draft, useNewProject } from "./useNewProject.ts";

type Part = "code" | "look";

export function NewProject({
  onCreated,
  onClose,
  onAddMachine,
  later,
}: {
  onCreated: (id: string) => void;
  onClose: () => void;
  onAddMachine: () => void;
  later?: boolean;
}) {
  const draft = useNewProject(onCreated);
  const wide = useDesk();
  const [part, setPart] = useState<Part>();
  const back = () => setPart(undefined);
  const start = (
    <Button main wide disabled={!draft.ready} onClick={() => void draft.create()} testId="sheet-primary">
      {draft.busy ? "Starting" : "Start Project"}
    </Button>
  );
  const code = (
    <RepositoryPicker
      reach={draft.reach}
      repo={draft.picked.repo}
      onRepo={(repo) => {
        draft.picked.onRepo(repo);
        back();
      }}
      fresh={{
        ...draft.picked.fresh,
        onMake: (made) => {
          draft.picked.fresh.onMake(made);
          back();
        },
      }}
      computers={draft.computers}
      usedBy={draft.usedBy}
    />
  );
  const rows = <Choices draft={draft} onCode={() => setPart("code")} onAddMachine={onAddMachine} />;
  if (!wide)
    return (
      <Rising label="New Project" onClose={onClose} held={!!part}>
        <Page
          kind="free"
          close
          back={onClose}
          backLabel="Close"
          testId="new-project-sheet"
          foot={
            <>
              {rows}
              {start}
            </>
          }
        >
          <Born draft={draft} onLook={() => setPart("look")} size={132} />
        </Page>
        {part === "code" && (
          <Sheet title="Code" tall onClose={back} testId="code-sheet">
            {code}
          </Sheet>
        )}
        {part === "look" && <LookSheet look={draft.look} onLook={draft.setLook} onClose={back} />}
      </Rising>
    );
  return (
    <Sheet
      title={part === "code" ? "Code" : part === "look" ? "Appearance" : "New Project"}
      onClose={part ? back : onClose}
      onBack={part && back}
      done={later ? "Not Now" : undefined}
      foot={part ? undefined : start}
      testId="new-project-sheet"
    >
      <div key={part ?? "main"} className="stepin">
        {part === "code" ? (
          code
        ) : part === "look" ? (
          <LookPicker look={draft.look} onLook={draft.setLook} />
        ) : (
          <>
            <Born draft={draft} onLook={() => setPart("look")} size={88} />
            {rows}
          </>
        )}
      </div>
    </Sheet>
  );
}

function Born({ draft, onLook, size }: { draft: Draft; onLook: () => void; size: number }) {
  return (
    <div className="born">
      <button
        type="button"
        className="press"
        aria-label="Appearance"
        onClick={onLook}
        data-testid="project-look"
      >
        <Face look={draft.look} mood="hello" size={size} whole />
      </button>
      <input
        aria-label="Name"
        placeholder="Name"
        value={draft.picked.name}
        autoFocus
        autoComplete="off"
        spellCheck={false}
        enterKeyHint="done"
        onChange={(e) => draft.picked.setName(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.nativeEvent.isComposing) void draft.create();
        }}
        data-testid="project-name"
      />
    </div>
  );
}

function Choices({
  draft,
  onCode,
  onAddMachine,
}: {
  draft: Draft;
  onCode: () => void;
  onAddMachine: () => void;
}) {
  const { hosts, host } = draft;
  return (
    <>
      {draft.wrong && (
        <p className="note red" role="alert" data-testid="create-failed">
          {draft.wrong}
        </p>
      )}
      <Rows>
        <Row label="Code" value={draft.code} go onClick={onCode} testId="project-code" />
        {hosts.length === 0 ? (
          <Row
            label="Machine"
            sub={draft.joined > 0 ? "None of your machines can run a project" : undefined}
            value="Add a Machine"
            onClick={onAddMachine}
            testId="coordinator-missing"
          />
        ) : hosts.length === 1 ? (
          <Row label="Machine" value={hosts[0]?.name} testId="coordinator-row" />
        ) : (
          <Row
            label="Machine"
            right={
              <Popup
                label="Machine"
                value={host}
                onChange={draft.setHost}
                options={hosts.map((m) => ({
                  value: m.id,
                  label: m.online ? m.name : `${m.name}, offline`,
                  disabled: !m.online && m.id !== host,
                }))}
                testId="project-coordinator"
              />
            }
            testId="coordinator-row"
          />
        )}
      </Rows>
    </>
  );
}

function Rising({
  label,
  onClose,
  held,
  children,
}: {
  label: string;
  onClose: () => void;
  held: boolean;
  children: ReactNode;
}) {
  const box = useRef<HTMLDivElement>(null);
  useLeave(box, 420);
  useEffect(() => {
    if (held) return;
    const key = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      e.preventDefault();
      onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [held, onClose]);
  return (
    <div ref={box} className="rising" role="dialog" aria-modal="true" aria-label={label}>
      {children}
    </div>
  );
}
