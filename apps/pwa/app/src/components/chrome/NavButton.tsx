import { IconButton, type IconButtonProps, useDesk } from "@app/ui";

export function NavButton({
  bare,
  ...props
}: Omit<IconButtonProps, "size" | "weight" | "glass"> & { bare?: boolean }) {
  const wide = useDesk();
  const size = wide ? 15 : props.icon === "x" ? 20 : 21;
  return <IconButton {...props} size={size} weight={2.2} glass={!bare} />;
}
