import { Button } from "@app/ui";
import type { ReactNode } from "react";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";

export function FirstRun({ onNewProject, start }: { onNewProject: () => void; start?: ReactNode }) {
  return (
    <Page testId="first-run" className="firstrun">
      <Nothing words="Start your first project" item="bulb" mood="hello">
        <Button main onClick={onNewProject} testId="first-new-project">
          New Project
        </Button>
      </Nothing>
      {start}
    </Page>
  );
}
