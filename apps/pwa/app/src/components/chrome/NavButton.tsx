import { IconButton, type IconButtonProps, useDesk } from "@app/ui";

export function NavButton({
  bare,
  ...props
}: Omit<IconButtonProps, "size" | "weight" | "glass"> & { bare?: boolean }) {
  const wide = useDesk();
  const size = wide ? 18 : props.icon === "x" ? 20 : 21;
  return <IconButton {...props} size={size} weight={wide ? 2 : 2.2} glass={!bare && !wide} />;
}
