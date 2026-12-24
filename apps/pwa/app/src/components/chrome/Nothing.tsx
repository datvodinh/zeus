import type { Look } from "@app/ui";
import type { ReactNode } from "react";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { Face, type Mood } from "../glass/index.ts";

const clear: Look = { hat: "classic", color: "clear", item: "" };

export interface NothingProps {
  words: string;
  look?: Look;
  item?: string;
  mood?: Mood;
  size?: number;
  children?: ReactNode;
  testId?: string;
}

export function Nothing({ words, look, item, mood = "ready", size, children, testId }: NothingProps) {
  const inside = usePlace() === "embedded";
  const wide = useWideWindow();
  const own = look ? (wide ? 110 : 128) : inside ? 128 : wide ? 170 : 200;
  const drawn = look ?? clear;
  return (
    <div className="none" data-testid={testId}>
      <Face
        look={{ ...drawn, item: item ?? drawn.item }}
        mood={mood}
        size={size ?? own}
        large={!look}
        whole={!!look}
      />
      <b className="t-name">{words}</b>
      {children}
    </div>
  );
}
