/** The iOS segmented control (phone filters). */
export function Seg<T extends string>({
  options,
  value,
  onChange,
  testIds,
}: {
  options: readonly T[];
  value: T;
  onChange: (v: T) => void;
  testIds?: (v: T) => string;
}) {
  return (
    <div className="seg" role="tablist">
      {options.map((o) => (
        <button
          type="button"
          role="tab"
          aria-selected={o === value}
          key={o}
          className={o === value ? "on" : ""}
          onClick={() => onChange(o)}
          data-testid={testIds?.(o)}
        >
          {o}
        </button>
      ))}
    </div>
  );
}
