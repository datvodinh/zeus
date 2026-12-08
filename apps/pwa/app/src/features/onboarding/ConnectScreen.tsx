import { Icon } from "@app/ui";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { GitHubConnect } from "./GitHubConnect.tsx";
import { Onb } from "./Onb.tsx";

const ok = (
  <span className="v row" style={{ gap: 6 }} data-testid="connected">
    Connected <Icon name="check" size="s" />
  </span>
);

/**
 * Where agents sign in: on your workers, never here. The app keeps no sign-in and no key for a model, so this step
 * only says what to do after a worker is added, and offers GitHub.
 */
export function ConnectScreen({ onContinue }: { onContinue: () => void }) {
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const github = creds.data?.credentials.some((c) => c.kind === "github_token") ?? false;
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
      <Grp>
        <MCell label="GitHub" right={github ? ok : <GitHubConnect />} testId="github-row" />
      </Grp>
    </Onb>
  );
}
