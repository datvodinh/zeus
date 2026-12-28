import { IconButton, type IconButtonProps, type IconName, useDesk } from "@app/ui";
import { usePlace } from "../../hooks/page/usePlace.ts";

const inPane: Partial<Record<IconName, number>> = { chevL: 16, more: 16, plus: 18, x: 15 };

export function NavButton({
  bare,
  ...props
}: Omit<IconButtonProps, "size" | "weight" | "glass"> & { bare?: boolean }) {
  const wide = useDesk();
  const main = usePlace() === "main";
  const size = !wide ? (props.icon === "x" ? 20 : 21) : main ? 18 : (inPane[props.icon] ?? 17);
  return <IconButton {...props} size={size} weight={wide ? 2 : 2.2} glass={!bare && (!wide || main)} />;
}
