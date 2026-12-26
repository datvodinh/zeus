import type { LoginVm } from "@app/client";
import { useNow } from "../../../hooks/useNow.ts";
import { pageOf } from "./step.ts";

const two = (n: number) => String(n).padStart(2, "0");

export function SignInCode({ login }: { login: LoginVm | undefined }) {
  const now = useNow(1000);
  if (!login)
    return (
      <div className="signcode" aria-hidden="true">
        <span className="bone" style={{ width: 132 }} />
        <span className="bone" style={{ width: 190 }} />
        <span className="bone big" />
        <span className="bone" style={{ width: 104 }} />
      </div>
    );
  const left = Math.max(0, Math.round((login.expiresMs - now) / 1000));
  return (
    <div className="signcode t-sub" key={login.code}>
      <span className="t2">Confirm this code at</span>
      <span className="wrap">{pageOf(login.url)}</span>
      <span className="code" data-testid="sign-in-code">
        {login.code}
      </span>
      <span className="t2 num">
        Expires in {Math.floor(left / 60)}:{two(left % 60)}
      </span>
    </div>
  );
}
