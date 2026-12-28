import { Button } from "@app/ui";
import { Nothing } from "../../components/chrome/Nothing.tsx";

export function NoKeys({ size, onAdd }: { size?: number; onAdd: () => void }) {
  return (
    <Nothing words="No keys yet" size={size} testId="connections-empty">
      <Button main onClick={onAdd} testId="empty-add-connection">
        Add a Key
      </Button>
    </Nothing>
  );
}
