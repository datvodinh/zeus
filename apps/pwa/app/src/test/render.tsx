// Renders a screen as the shell would: inside the client, the project list and its place in the window.
import { type Project, ProjectSchema } from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { render } from "@testing-library/react";
import type { ReactElement, ReactNode } from "react";
import { ContextMenuHost } from "../components/menu/ContextMenu.tsx";
import { type Place, PlaceContext } from "../hooks/page/usePlace.ts";
import { ClientContext } from "../hooks/useClient.ts";
import { ProjectsContext, type ProjectsCtx } from "../hooks/useProjects.ts";
import { FakeClient } from "./fakeClient.ts";
import { setWindowWidth } from "./window.ts";

export function project(over: MessageInitShape<typeof ProjectSchema> = {}): Project {
  return create(ProjectSchema, { id: "p1", name: "Site", ...over });
}

export interface Shell {
  client?: FakeClient;
  projects?: Project[];
  archived?: Project[];
  reloadProjects?: () => void;
  place?: Place;
  /** Lay out for the wide window (1200) instead of the phone (390). */
  wide?: boolean;
}

function projectsOf(shell: Shell): ProjectsCtx {
  return {
    projects: shell.projects ?? [project()],
    archived: shell.archived ?? [],
    reload: shell.reloadProjects ?? (() => {}),
  };
}

export function wrapper(shell: Shell = {}): {
  client: FakeClient;
  Wrap: (p: { children: ReactNode }) => ReactNode;
} {
  const fake = shell.client ?? new FakeClient();
  const client = fake.asClient();
  const projects = projectsOf(shell);
  const place = shell.place ?? "main";
  setWindowWidth(shell.wide ? 1200 : 390);
  const Wrap = ({ children }: { children: ReactNode }) => (
    <ClientContext.Provider value={client}>
      <ProjectsContext.Provider value={projects}>
        <PlaceContext.Provider value={place}>
          {children}
          <ContextMenuHost />
        </PlaceContext.Provider>
      </ProjectsContext.Provider>
    </ClientContext.Provider>
  );
  return { client: fake, Wrap };
}

/** Renders the screen and returns the faked client it talks to; query with `screen`. */
export function renderScreen(ui: ReactElement, shell: Shell = {}): FakeClient {
  const { client, Wrap } = wrapper(shell);
  render(ui, { wrapper: Wrap });
  return client;
}
