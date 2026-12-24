import { cx } from "@app/ui";
import { CopyButton } from "./CopyButton.tsx";

export const GITHUB_APP_COMMAND = "mise run configure --github-app";

const keeps = (word: string) => word.length < 30 && /[-/.]/.test(word);

export function Command({
  text,
  copy,
  testId,
  className,
}: {
  text: string;
  copy?: boolean;
  testId?: string;
  className?: string;
}) {
  const words = text.split(/( +)/);
  const body = words.map((w, i) =>
    keeps(w) ? (
      <span className="wrd" key={i}>
        {w}
      </span>
    ) : (
      w
    ),
  );
  if (!copy)
    return (
      <div className={cx("cmd", className)} data-testid={testId}>
        {body}
      </div>
    );
  return (
    <div className={cx("cmd copies", className)} data-testid={testId}>
      <span className="grow">{body}</span>
      <CopyButton text={text} />
    </div>
  );
}
