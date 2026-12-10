import { Onb } from "./Onb.tsx";

/** The owner's recovery codes, shown once: after a passkey claim, Add Passkey, or Not on This Device. */
export function RecoveryCodes({ codes, onContinue }: { codes: string[]; onContinue: () => void }) {
  return (
    <Onb
      testId="recovery"
      title="Save Your Recovery Codes"
      foot={
        <>
          <button
            type="button"
            className="mbtn lg"
            onClick={() => void navigator.clipboard.writeText(codes.join("\n"))}
            data-testid="codes-copy"
          >
            Copy
          </button>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={onContinue} data-testid="codes-continue">
            Continue
          </button>
        </>
      }
    >
      <div className="col" style={{ gap: 12, color: "var(--l2)", lineHeight: "22px" }}>
        <p>
          Each code signs you in once if you lose your passkey or this device. They are shown only now: keep
          them in your password manager.
        </p>
        <ul className="cmdbox" style={{ listStyle: "none", columns: 2 }} data-testid="recovery-codes">
          {codes.map((c) => (
            <li key={c}>{c}</li>
          ))}
        </ul>
      </div>
    </Onb>
  );
}
