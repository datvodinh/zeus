import { Mochi } from "../../components/mochi/Mochi.tsx";
import { toast } from "../../lib/toast.ts";
import { Onb } from "./Onb.tsx";

const COMMAND = "mise run setup-link";

/** A broker with no owner, opened without its setup link: nothing to sign in to, and how its owner gets the link. */
export function NoOwnerScreen({ error }: { error: string }) {
  return (
    <Onb testId="no-owner" foot={null}>
      <div className="col" style={{ alignItems: "center", marginTop: 24, gap: 14, textAlign: "center" }}>
        <Mochi state="hello" size={160} />
        <h1>This Broker Has No Owner Yet</h1>
        <p className="l2" style={{ lineHeight: "22px" }}>
          Whoever runs it claims it with the setup link the setup printed. On the server, this prints it
          again:
        </p>
      </div>
      <div className="cmdbox row" style={{ marginTop: 16, gap: 10, alignItems: "center" }}>
        <code data-testid="setup-link-command">{COMMAND}</code>
        <span className="sp" />
        <button
          type="button"
          className="mbtn"
          onClick={() => void navigator.clipboard.writeText(COMMAND).then(() => toast("Copied"))}
        >
          Copy
        </button>
      </div>
      {error && (
        <p className="err" data-testid="error">
          {error}
        </p>
      )}
      <p className="t-fn l3" style={{ textAlign: "center", marginTop: 16 }}>
        Not yours? There is nothing to sign in to here until its owner claims it.
      </p>
    </Onb>
  );
}
