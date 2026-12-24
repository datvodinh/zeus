import { useState } from "react";

export function NameField({ name, onDone }: { name: string; onDone: (to: string) => void }) {
  const [v, setV] = useState(name);
  const done = (to: string) => onDone(to.trim() || name);
  return (
    <input
      className="rename"
      aria-label="Name"
      value={v}
      size={Math.max(8, v.length)}
      autoFocus
      onFocus={(e) => e.currentTarget.setSelectionRange(0, Math.max(0, name.lastIndexOf(".")) || name.length)}
      onChange={(e) => setV(e.target.value)}
      onBlur={() => done(v)}
      onKeyDown={(e) => {
        if (e.key === "Enter") done(v);
        if (e.key === "Escape") {
          e.stopPropagation();
          done(name);
        }
      }}
      data-testid="file-rename-field"
    />
  );
}
