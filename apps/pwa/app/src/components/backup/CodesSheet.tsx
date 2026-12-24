import { Codes } from "./Codes.tsx";
import { SecretSheet } from "./SecretSheet.tsx";

const testIds = { sheet: "codes-sheet", copy: "codes-copy", saved: "codes-saved" };

export function CodesSheet({ codes, onSaved }: { codes: string[]; onSaved: () => void }) {
  return (
    <SecretSheet
      title="Recovery Codes"
      words="Each code signs you in once. You see them only once."
      secret={codes.join("\n")}
      onSaved={onSaved}
      testIds={testIds}
    >
      <Codes codes={codes} />
    </SecretSheet>
  );
}
