import { Icon } from "@app/ui";

/** Scroll to bottom (design system 06): a 44 glass circle centred 12 above the input box, once you are well up. */
export function ScrollDown({ shown, onClick }: { shown: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      className={shown ? "scrolldown glass on" : "scrolldown glass"}
      aria-label="Scroll to Bottom"
      aria-hidden={!shown}
      tabIndex={shown ? 0 : -1}
      onClick={onClick}
      data-testid="scroll-to-bottom"
    >
      <Icon name="down" size="s" />
    </button>
  );
}
