import type { LoginVm } from "@app/client";
import { Icon } from "@app/ui";
import { loginName } from "./words.ts";

/** A sign-in's page: the computer, what to sign in to, the code, and Open. */
export function SignInPage({ l }: { l: LoginVm }) {
  return (
    <div className="iitem isign" data-testid="sign-in-page">
      <span className="ihead">
        <span className="iav">
          <Icon name="monitor" size="s" />
        </span>
      </span>
      <span className="iwhat">{l.machineName}</span>
      <h1 className="ititle">
        Sign in to {loginName(l.harness)}
        {l.machine === "coordinator" ? " for the coordinator" : ""}
      </h1>
      <span className="code mono" data-testid="sign-in-code">
        {l.code}
      </span>
      <button
        type="button"
        className="mbtn pri"
        onClick={() => window.open(l.url, "_blank", "noopener")}
        data-testid="open-login"
      >
        Open
      </button>
    </div>
  );
}
