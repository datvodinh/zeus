import type { DesktopVm } from "@app/client";
import { Icon, LiveScreen } from "@app/ui";
import type { ComponentProps } from "react";
import { useDesktop } from "../../hooks/machines/useDesktop.ts";

export function DesktopPicture({
  d,
  shut,
  onInput,
}: {
  d: DesktopVm;
  shut?: boolean;
  onInput?: ComponentProps<typeof LiveScreen>["onInput"];
}) {
  const frame = useDesktop(d, false, !shut);
  const rest =
    shut || d.state === "off" ? (
      <Icon name={shut ? "lock" : "monitor"} size={34} weight={1.8} />
    ) : (
      <span className="t-sub" data-testid="desktop-wait">
        Starting the screen
      </span>
    );
  return (
    <LiveScreen
      src={shut || d.state !== "ready" ? undefined : frame?.url}
      driving={!!onInput}
      placeholder={rest}
      onInput={onInput}
    />
  );
}
