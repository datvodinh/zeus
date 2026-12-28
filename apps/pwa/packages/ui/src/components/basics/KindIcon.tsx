import { KIND_LINE, KIND_SIZE, type KindName, type KindPart, kindDrawings } from "../../kinds.gen.ts";
import { cx } from "../../lib/cx.ts";

const box = `0 0 ${KIND_SIZE} ${KIND_SIZE}`;

export function KindIcon({ name, className }: { name: KindName; className?: string }) {
  const { main, rest } = kindDrawings[name];
  return (
    <svg className={cx("kind", className)} viewBox={box} aria-hidden="true" data-kind={name}>
      {rest && <Part of={rest} className="rest" />}
      <Part of={main} />
    </svg>
  );
}

function Part({ of, className }: { of: KindPart; className?: string }) {
  if (of.solid) return <path className={className} d={of.solid} fill="currentColor" fillRule="evenodd" />;
  return (
    <path
      className={className}
      d={of.line}
      fill="none"
      stroke="currentColor"
      strokeWidth={KIND_LINE}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  );
}
