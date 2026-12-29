import type { AuthState } from "@app/client";
import { createContext, useContext } from "react";

// App-wide contexts: the signed-in owner and the project list.
export interface AuthUse {
  auth: AuthState;
  refresh: () => Promise<void>;
  /** Signs out, and the window goes back to the sign-in page. */
  leave: () => Promise<void>;
}

export const AuthContext = createContext<AuthUse>({
  auth: { setup: false, signedIn: false, name: "", providers: { email: true, github: false, apple: false } },
  refresh: async () => {},
  leave: async () => {},
});

export const useAuth = () => useContext(AuthContext);
