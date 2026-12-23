import { Icon } from "@app/ui";

export function Tuck({ onTuck }: { onTuck: () => void }) {
  return (
    <button
      type="button"
      className="tuck press"
      aria-label="Write a Message"
      title="Write a Message"
      onClick={onTuck}
      data-testid="question-fold"
    >
      <Icon name="chevD" size={13} weight={2.6} />
    </button>
  );
}
