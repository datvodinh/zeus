import { useEffect, useState } from "react";

/** The window is named after the open project, for the browser's tabs and the desktop shell's Window menu; with no
 * project open it keeps the app's name. */
export function useWindowTitle(name: string | undefined) {
  const [base] = useState(() => document.title);
  useEffect(() => {
    document.title = name || base;
    return () => {
      document.title = base;
    };
  }, [name, base]);
}
