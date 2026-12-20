import { Icon } from "@app/ui";
import { CommandBox, GITHUB_APP_COMMAND } from "../../components/form/CommandBox.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { GithubAppAction } from "../../components/repository/GithubAppAction.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { Onb } from "./Onb.tsx";

/** Where agents sign in: on your workers, never here. This step only says what to do after a worker is added, and
 * whether the broker has its GitHub App; it stores nothing. */
export function ConnectScreen({ onContinue }: { onContinue: () => void }) {
  const reach = useLoad((c) => c.call("repositoryList", {}, "repositories"), []);
  return (
    <Onb
      testId="connect"
      title="Agents sign in on your workers"
      foot={
        <>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={onContinue} data-testid="continue">
            Continue
          </button>
        </>
      }
    >
      <div
        className="col"
        style={{ gap: 12, color: "var(--l2)", lineHeight: "22px" }}
        data-testid="connect-how"
      >
        <p>
          After you add a worker, sign each agent in on that computer: run its own sign-in there, for example{" "}
          <span className="mono">claude</span> or <span className="mono">codex login</span>. You can also set
          the agent’s key in the environment the worker’s daemon runs in.
        </p>
        <p>The worker’s page then shows the agent under Signed in. A sign-in stays on its worker.</p>
      </div>
      {reach.data && <GitHubApp app={reach.data.app} repositories={reach.data.repositories.length} />}
    </Onb>
  );
}

/** The broker's GitHub App: the owner makes it and installs it from here, and nothing is connected or stored. */
function GitHubApp({ app, repositories: n }: { app: boolean; repositories: number }) {
  if (app && n > 0)
    return (
      <Grp>
        <MCell
          label="GitHub App"
          right={
            <span className="v row" style={{ gap: 6 }} data-testid="connected">
              Connected · {n} {n === 1 ? "repository" : "repositories"} <Icon name="check" size="s" />
            </span>
          }
          testId="github-row"
        />
      </Grp>
    );
  if (app)
    return (
      <>
        <Grp>
          <MCell
            testId="github-row"
            label={
              <span className="col" style={{ gap: 1 }}>
                <span className="err">The GitHub App reaches no repository.</span>
                <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
                  Install it on the repositories projects may use.
                </span>
              </span>
            }
          />
        </Grp>
        <GithubAppAction app />
      </>
    );
  return (
    <>
      <Grp>
        <MCell
          testId="github-row"
          label={
            <span className="col" style={{ gap: 1 }}>
              <span className="err">This broker has no GitHub App.</span>
              <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
                Whoever runs the broker adds the App on its server:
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
