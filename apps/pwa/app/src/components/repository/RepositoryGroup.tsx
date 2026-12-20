import { repoName } from "../../lib/repos.ts";
import { CommandBox, GITHUB_APP_COMMAND } from "../form/CommandBox.tsx";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";
import { Popup } from "../form/Popup.tsx";
import { GithubAppAction } from "./GithubAppAction.tsx";
import { RepoCell } from "./RepoCell.tsx";

/** What the broker's GitHub App reaches, as RepositoryList answers it. */
export type Reachable = {
  app: boolean;
  repositories: { name: string; private: boolean; takenBy: string }[];
  owners: string[];
};

/** The repository a new project keeps its work and state in: one it names, or one the App makes. */
export type Choice = { repo: string; make: boolean };

/** "billing-web" for "Billing web": the name a repository the App makes would have. */
export const slugOf = (name: string) =>
  name
    .toLowerCase()
    .replaceAll(/[^a-z0-9._-]+/g, "-")
    .replaceAll(/^-+|-+$/g, "");

/** New Project's Repository group: a project has one GitHub repository, any the App reaches that no other
 * project has, or a new private one the App makes in an organization it is on. */
export function RepositoryGroup({
  reach,
  loaded,
  choice,
  onChoose,
  owner,
  onOwner,
  newName,
  places,
}: {
  reach: Reachable | undefined;
  loaded: boolean;
  choice: Choice;
  onChoose: (c: Choice) => void;
  owner: string;
  onOwner: (o: string) => void;
  /** The name the new repository would have. */
  newName: string;
  /** The computers that have a repository checked out, for its second line. */
  places: (repo: string) => string;
}) {
  if (!loaded) return null;
  if (!reach?.app)
    return (
      <>
        <Grp head="Repository">
          <MCell
            testId="no-github-app"
            label={
              <span className="col" style={{ gap: 1 }}>
                <span className="err">This broker has no GitHub App.</span>
                <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
                  A project keeps its work and its state in a GitHub repository. Whoever runs the broker adds
                  the App on its server:
                </span>
              </span>
            }
          />
        </Grp>
        <GithubAppAction app={false} />
        <CommandBox command={GITHUB_APP_COMMAND} testId="github-app-command" />
      </>
    );
  const names = reach.repositories.map((r) => r.name);
  const made = owner && newName ? `${owner}/${newName}` : "";
  return (
    <>
      <Grp head="Repository">
        {reach.repositories.map((r) => (
          <RepoCell
            key={r.name}
            name={repoName(r.name, names)}
            places={
              r.takenBy
                ? "Used by another project"
                : [r.private ? "Private" : "Public", places(r.name)].filter(Boolean).join(" · ")
            }
            on={!choice.make && choice.repo === r.name}
            disabled={!!r.takenBy}
            onClick={() => onChoose({ repo: r.name, make: false })}
          />
        ))}
        {reach.owners.length > 0 && (
          <RepoCell
            name="Make a new private repository"
            places={made ? `${made}, made by the GitHub App` : "Name the project first"}
            on={choice.make}
            onClick={() => onChoose({ repo: "", make: true })}
            testId="make-repository"
          />
        )}
        {choice.make && reach.owners.length > 1 && (
          <MCell
            label="Owner"
            right={
              <Popup
                label="Owner"
                value={owner}
                onChange={onOwner}
                options={reach.owners.map((o) => ({ value: o, label: o }))}
              />
            }
          />
        )}
      </Grp>
      <p className="t-fn l2" style={{ margin: "0 4px" }}>
        The list is every repository the GitHub App can reach. To add one, give the App access to it on
        GitHub.
      </p>
      {reach.repositories.length === 0 && <GithubAppAction app />}
    </>
  );
}
