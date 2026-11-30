import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { toast } from "../../lib/toast.ts";
import type { Change } from "./useChange.ts";

const copy = (text: string) => void navigator.clipboard.writeText(text).then(() => toast("Copied"));

export function ChangeMenu({ change }: { change: Change }) {
  const { pull, work } = change;
  if (pull)
    return (
      <MoreMenu
        testId="change-more"
        items={[
          { label: "Open on GitHub", onClick: () => void window.open(pull.url, "_blank", "noreferrer") },
          { label: "Copy Link", onClick: () => copy(pull.url) },
        ]}
      />
    );
  if (!work) return null;
  return (
    <MoreMenu testId="change-more" items={[{ label: "Copy Branch", onClick: () => copy(work.branch) }]} />
  );
}
