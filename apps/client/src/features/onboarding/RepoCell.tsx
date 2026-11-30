import { Check } from "../../components/form/Check.tsx";

/** A repository you can give a new project: its name, its computers, and a check when it is picked. */
export function RepoCell({
  name,
  places,
  on,
  onClick,
}: {
  name: string;
  places: string;
  on: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      className="mcell"
      style={{ width: "100%", textAlign: "left" }}
      role="checkbox"
      aria-checked={on}
      onClick={onClick}
      data-testid="repo"
    >
      <span className="col" style={{ gap: 1, minWidth: 0 }}>
        <span>{name}</span>
        <span className="t-fn l2">{places}</span>
      </span>
      <Check on={on} />
    </button>
  );
}
