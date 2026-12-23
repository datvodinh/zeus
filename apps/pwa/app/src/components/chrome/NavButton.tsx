import { IconButton, type IconButtonProps, type IconName } from "@app/ui";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";

const inPane: Partial<Record<IconName, number>> = { chevL: 16, more: 16, plus: 18, x: 15 };

export function NavButton(props: Omit<IconButtonProps, "size" | "weight" | "glass">) {
  const wide = useWideWindow();
  const main = usePlace() === "main";
  const size = !wide ? (props.icon === "x" ? 20 : 21) : main ? 18 : (inPane[props.icon] ?? 17);
  return <IconButton {...props} size={size} weight={wide ? 2 : 2.2} glass={!wide || main} />;
}
