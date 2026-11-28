import type { AuthState } from "@app/client";
import { createContext, useContext } from "react";

// App-wide contexts: the signed-in owner and the project list.
export const AuthContext = createContext<{ auth: AuthState; refresh: () => Promise<void> }>({
  auth: { setup: false, signedIn: false, name: "", providers: { email: true, github: false, apple: false } },
  refresh: async () => {},
});

export const useAuth = () => useContext(AuthContext);
