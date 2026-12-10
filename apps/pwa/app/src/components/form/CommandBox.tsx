import { toast } from "../../lib/toast.ts";

/** A command to run elsewhere (on the server, a worker), with Copy. */
export function CommandBox({ command, testId }: { command: string; testId?: string }) {
  return (
    <div className="cmdbox row" style={{ gap: 10, alignItems: "center" }} data-testid={testId}>
      <code>{command}</code>
      <span className="sp" />
      <button
        type="button"
        className="mbtn"
        onClick={() => void navigator.clipboard.writeText(command).then(() => toast("Copied"))}
        data-testid="copy"
      >
        Copy
      </button>
    </div>
  );
}

/** What adds the GitHub App, run by whoever runs the broker. */
export const GITHUB_APP_COMMAND = "mise run configure --github-app";
