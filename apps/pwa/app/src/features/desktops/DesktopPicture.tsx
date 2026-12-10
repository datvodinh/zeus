import type { DesktopVm } from "@app/client";
import { Dots, Icon, LiveScreen } from "@app/ui";
import type { ComponentProps, CSSProperties } from "react";
import { useDesktop } from "./useDesktop.ts";

/** A desktop's full picture at its own shape: an agent's live screen by its run, a standing desktop's frames, or a
 * mark while it is off, booting or locked. With onInput you drive it. */
export function DesktopPicture({
  d,
  locked,
  onInput,
  style,
}: {
  d: DesktopVm;
  locked?: boolean;
  onInput?: ComponentProps<typeof LiveScreen>["onInput"];
  style?: CSSProperties;
}) {
  const fr = useDesktop(d, false, !locked);
  const rest =
    locked || d.state === "off" ? (
      <Icon name={locked ? "lock" : "monitor"} size="l" />
    ) : (
      <Dots testId="desktop-wait" />
    );
  const shape = d.width > 0 && d.height > 0 ? `${d.width} / ${d.height}` : undefined;
  return (
    <LiveScreen
      src={fr?.url || null}
      video={fr?.video}
      live={!!fr && d.state === "ready"}
      driving={!!onInput}
      placeholder={rest}
      onInput={onInput}
      style={{ aspectRatio: shape, borderRadius: 14, ...style }}
    />
  );
}
