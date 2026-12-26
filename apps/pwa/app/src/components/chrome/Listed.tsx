import { cx } from "@app/ui";

export function Listed({ words, count = 0 }: { words: string; count?: number }) {
  return (
    <h2 className={cx("sec", count > 0 && "counts")} data-moves={words}>
      {words}
      {count > 0 && <span className="num">{count}</span>}
    </h2>
  );
}
