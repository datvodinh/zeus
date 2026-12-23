import { useEffect, useState } from "react";

export function useWindowTitle(name: string | undefined) {
  const [base] = useState(() => document.title);
  useEffect(() => {
    document.title = name || base;
    return () => {
      document.title = base;
    };
  }, [name, base]);
}
