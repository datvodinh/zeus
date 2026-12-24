import { useState } from "react";

export function useTries(first = "") {
  const [error, setError] = useState(first);
  const [busy, setBusy] = useState(false);
  const run = async (send: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await send();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return { error, busy, run };
}
