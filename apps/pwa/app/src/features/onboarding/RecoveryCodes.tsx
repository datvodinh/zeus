import { CodesSheet } from "../../components/backup/CodesSheet.tsx";
import { Intro } from "./Intro.tsx";

export function RecoveryCodes({ codes, onContinue }: { codes: string[]; onContinue: () => void }) {
  return (
    <Intro
      testId="recovery"
      mood="done"
      title="You’re in"
      words="Keep these codes for the day you lose your passkey."
    >
      <CodesSheet codes={codes} onSaved={onContinue} />
    </Intro>
  );
}
