import { useEffect } from "react";
import { usePath } from "../../lib/router.ts";
import { forgetPane } from "../../lib/window/inspector.ts";
import { Nothing } from "./Nothing.tsx";
import { Page } from "./Page.tsx";

export function Gone({ what, home }: { what: string; home: string }) {
  const path = usePath();
  useEffect(() => forgetPane(path), [path]);
  return (
    <Page title={what} back={home} testId="gone">
      <Nothing words={`This ${what.toLowerCase()} is gone`} mood="error" size={128} />
    </Page>
  );
}
