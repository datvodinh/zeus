import { Row, Rows } from "@app/ui";
import { useAuth } from "../../hooks/useAuth.ts";
import { toast } from "../../lib/toast.ts";

export function SignOut() {
  const { leave } = useAuth();
  return (
    <Rows>
      <Row
        label="Sign Out"
        danger
        onClick={() => void leave().catch((e: Error) => toast(e.message))}
        className="lone"
        testId="sign-out"
      />
    </Rows>
  );
}
