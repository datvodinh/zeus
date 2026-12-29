import type { AuthState } from "@app/client";
import type { AuthUse } from "../hooks/useAuth.ts";

/** The signed-in owner a screen reads from AuthContext. */
export const sessionOf = (over: Partial<AuthState> = {}): AuthUse => ({
  auth: {
    setup: false,
    signedIn: true,
    name: "Sam",
    providers: { email: true, github: false, apple: false },
    ...over,
  },
  refresh: () => Promise.resolve(),
  leave: () => Promise.resolve(),
});
