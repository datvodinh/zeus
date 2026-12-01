import { lazy, Suspense } from "react";
import { App } from "./App.tsx";
import { usePage } from "./router.ts";

// The business page has its own sections, stylesheets and marks: they load only when it is shown.
const Business = lazy(async () => {
  const page = await import("./business/App.tsx");
  return { default: page.App };
});

/** The site: one app that shows the page of the current address (router.ts). */
export function Site() {
  const page = usePage();
  if (page === "main") return <App />;
  return (
    <Suspense fallback={null}>
      <Business />
    </Suspense>
  );
}
