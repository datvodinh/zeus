import { CommandBox, GITHUB_APP_COMMAND } from "../form/CommandBox.tsx";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";
import { GithubAppAction } from "./GithubAppAction.tsx";

/** With no GitHub App no project can be made: the owner makes one here, or runs the command on the server. */
export function NoGithubApp() {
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
}

/** An App that reaches nothing and may make nothing. */
export function NoRepositories() {
  return (
    <>
      <Grp head="Repository">
        <MCell
          testId="no-repositories"
          label={
            <span className="col" style={{ gap: 1 }}>
              <span>No repositories yet</span>
              <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
                The list is every repository the GitHub App can reach. To add one, give the App access to it
                on GitHub.
              </span>
            </span>
          }
        />
      </Grp>
      <GithubAppAction app />
    </>
  );
}

export function ReposFailed({ onRetry }: { onRetry: () => void }) {
  return (
    <Grp head="Repository">
      <MCell
        testId="repos-failed"
        label={<span className="err">Couldn’t load the repositories</span>}
        right={
          <button
            type="button"
            className="mbtn"
            style={{ marginLeft: "auto", flex: "none" }}
            onClick={onRetry}
          >
            Try Again
          </button>
        }
      />
    </Grp>
  );
}
