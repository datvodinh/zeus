import { Check } from "../form/Check.tsx";

/** A repository you can give a new project: its name, a second line, and a check when it is the one chosen. */
export function RepoCell({
  name,
  places,
  on,
  onClick,
  disabled,
  testId = "repo",
}: {
  name: string;
  places: string;
  on: boolean;
  onClick: () => void;
  disabled?: boolean;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className="mcell"
      style={{ width: "100%", textAlign: "left", opacity: disabled ? 0.5 : undefined }}
      role="radio"
      aria-checked={on}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      <span className="col" style={{ gap: 1, minWidth: 0 }}>
        <span>{name}</span>
        <span className="t-fn l2">{places}</span>
      </span>
      <Check on={on} />
    </button>
  );
}
