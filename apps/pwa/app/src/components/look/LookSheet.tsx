import { type Look, Sheet } from "@app/ui";
import { LookPicker } from "./LookPicker.tsx";

export function LookSheet({
  look,
  onLook,
  onClose,
}: {
  look: Look;
  onLook: (look: Look) => void;
  onClose: () => void;
}) {
  return (
    <Sheet title="Appearance" bare width={440} onClose={onClose} testId="look-sheet">
      <LookPicker look={look} onLook={onLook} />
    </Sheet>
  );
}
