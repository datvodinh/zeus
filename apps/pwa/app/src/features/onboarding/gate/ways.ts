import { type AuthState, oauthURL } from "@app/client";
import { canPasskey } from "../words.ts";

/** One way to sign in. The first of a page is its main button. */
export interface Way {
  label: string;
  waits: string;
  testId?: string;
  href?: string;
  onPress?: () => void;
  github?: boolean;
}

export function waysOf({
  auth,
  setup,
  passkey,
  onEmail,
  onRecovery,
}: {
  auth: AuthState;
  setup?: string;
  passkey: { go: () => void; testId: string };
  onEmail: () => void;
  onRecovery?: () => void;
}): Way[] {
  const { email, github, apple } = auth.providers;
  const ways: Way[] = [];
  if (github)
    ways.push({
      label: "Continue with GitHub",
      waits: "Waiting for GitHub",
      testId: "github",
      href: oauthURL("github", { setup }),
      github: true,
    });
  if (canPasskey())
    ways.push({
      label: "Continue with a Passkey",
      waits: "Waiting for Your Passkey",
      testId: passkey.testId,
      onPress: passkey.go,
    });
  if (email)
    ways.push({
      label: canPasskey() ? "Use Email Instead" : "Continue with Email",
      waits: "",
      testId: "use-email",
      onPress: onEmail,
    });
  if (apple)
    ways.push({
      label: "Continue with Apple",
      waits: "Waiting for Apple",
      testId: "apple",
      href: oauthURL("apple", { setup }),
    });
  if (onRecovery && !email && !apple)
    ways.push({ label: "Use a Recovery Code", waits: "", testId: "use-recovery-code", onPress: onRecovery });
  return ways;
}
