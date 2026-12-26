import { useLayoutEffect, useRef, useState } from "react";
import { sized } from "../../lib/window/sized.ts";

export function useHeight(part = "") {
  const ref = useRef<HTMLDivElement>(null);
  const [height, setHeight] = useState<number>();
  useLayoutEffect(() => {
    const el = ref.current;
    return el ? sized(el, () => setHeight(el.offsetHeight || undefined)) : undefined;
  }, [part]);
  return { ref, height };
}
