import { Icon } from "./Icon.tsx";

export function Radio({ on }: { on: boolean }) {
  return on ? <Icon name="check" className="radio" /> : <span className="radio" />;
}
