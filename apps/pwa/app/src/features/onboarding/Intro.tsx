import { cx, IconButton } from "@app/ui";
import type { ReactNode } from "react";
import { Face, type Mood } from "../../components/glass/index.ts";

export function Intro({
  mood = "ready",
  item = "",
  title,
  words,
  children,
  foot,
  onBack,
  error,
  testId,
}: {
  mood?: Mood;
  item?: string;
  title: string;
  words?: ReactNode;
  children?: ReactNode;
  foot?: ReactNode;
  onBack?: () => void;
  error?: string;
  testId: string;
}) {
  return (
    <main className="intro" data-testid={testId}>
      {onBack && (
        <IconButton glass icon="chevL" label="Back" onClick={onBack} className="intro-back" testId="back" />
      )}
      <div className="intro-mid">
        <Face look={{ hat: "classic", color: "clear", item }} mood={mood} large follow />
        <h1 className="t-title">{title}</h1>
        {words && <p className="t-body t2">{words}</p>}
        {children}
      </div>
      <div className={cx("intro-foot", !foot && !error && "empty")}>
        {error && (
          <p className="red" role="alert" data-testid="error">
            {error}
          </p>
        )}
        {foot}
      </div>
    </main>
  );
}
