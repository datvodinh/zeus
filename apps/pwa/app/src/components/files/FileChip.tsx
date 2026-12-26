import { Icon, type IconName } from "@app/ui";
import { Cut } from "./Cut.tsx";

export function FileChip({
  icon,
  name,
  disabled,
  onClick,
  testId,
}: {
  icon: IconName;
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
      <Icon name={icon} />
      <Cut words={name} />
    </button>
  );
}
