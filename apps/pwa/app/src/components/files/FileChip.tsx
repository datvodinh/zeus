import { KindIcon, type KindName } from "@app/ui";
import { Cut } from "./Cut.tsx";

export function FileChip({
  icon,
  name,
  disabled,
  onClick,
  testId,
}: {
  icon: KindName;
  name: string;
  disabled?: boolean;
  onClick: () => void;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className="fchip press t-sub"
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      <KindIcon name={icon} />
      <Cut words={name} />
    </button>
  );
}
