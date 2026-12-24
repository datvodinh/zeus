import { signOut } from "@app/client";
import { Row, Rows } from "@app/ui";
import { toast } from "../../lib/toast.ts";

const leave = () =>
  signOut().then(
    () => location.assign("/"),
    (e: Error) => toast(e.message),
  );

export function SignOut() {
  return (
    <Rows>
      <Row label="Sign Out" danger onClick={() => void leave()} className="lone" testId="sign-out" />
    </Rows>
  );
}
