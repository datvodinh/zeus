import { Mochi } from "../../components/mochi/Mochi.tsx";
import { Onb } from "./Onb.tsx";

// First run: Welcome, Sign In (Apple, GitHub, Email code; passkey as the second factor), Connect, Pair, New Project.
declare const __PRODUCT__: string;
export function WelcomeScreen({ onContinue }: { onContinue: () => void }) {
  return (
    <Onb
      testId="welcome"
      foot={
        <>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={onContinue}>
            Continue
          </button>
        </>
      }
    >
      <div className="col" style={{ alignItems: "center", marginTop: 48, gap: 16 }}>
        <Mochi state="hello" size={280} />
        <span style={{ fontSize: 30, fontWeight: 600 }}>Welcome to {__PRODUCT__}</span>
      </div>
    </Onb>
  );
}
