// A code host with a project, a machine that has its repository, and pull requests as GitHub would answer them.
import type { Broker, FakePull } from "./stack.ts";
import { changed, check } from "./stack.ts";

export const gitCoordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "start:"],
      steps: [
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code", repo: "acme/web" } },
        },
      ],
    },
    {
      match: ["chat.message", "what is open"],
      steps: [
        {
          mcp: "post_message",
          args: {
            text: "[#142](pr:acme/web#142) is open, [#139](pr:acme/web#139) merged, [#143](pr:acme/web#143) is a draft, [#137](pr:acme/web#137) is closed, covered by [a1b2c3d](commit:acme/web@a1b2c3d4e5), and [elsewhere](https://github.com/other/place/pull/9) is not ours.",
          },
        },
      ],
    },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

const edit =
  "printf 'one\\ntwo\\n' >> README.md && mkdir -p src/billing && printf 'export const fee = 1;\\n' > src/billing/fee.ts";

export const gitWorker = JSON.stringify({
  rules: [
    {
      match: ["start: fix"],
      steps: [
        { tool: "Bash", input: { command: edit, description: "Edit" } },
        { mcp: "open_pull_request", args: { title: "Refund in the invoice currency", head: "fix-rounding" } },
        { text: "Refunds now round once, in the invoice's currency." },
      ],
    },
    {
      match: ["start: draft"],
      steps: [{ tool: "Bash", input: { command: edit, description: "Edit" } }, { text: "Not pushed yet." }],
    },
    { match: ["Why not round each line?"], steps: [{ text: "Each line would lose a cent." }] },
    { match: [""], steps: [{ text: "Okay." }] },
  ],
});

const refunds = `@@ -44,7 +44,8 @@ refundTotal(invoice)
   const lines = invoice.lines
   let total = 0
-  for (const l of lines) {
-    total += round(l.amount * l.rate)
-  }
+  for (const l of lines) {
+    total += l.amount * l.rate
+  }
+  total = round(total, invoice.currency)
   return total
 }
@@ -63,3 +64,5 @@ round(value, currency)
 export function round(value, currency) {
-  return Math.round(value * 100) / 100
+  const d = digits(currency)
+  const f = 10 ** d
+  return Math.round(value * f) / f
 }`;

export const refund = (over: Partial<FakePull> = {}): FakePull => ({
  title: "Refund in the invoice currency",
  head: "fix-rounding",
  base: "main",
  sha: "sha1",
  files: [
    changed("src/billing/refunds.ts", 7, 4, refunds),
    changed(
      "src/billing/currency.ts",
      1,
      1,
      "@@ -1 +1 @@\n-export const usd = 2\n+export const usd = digits('USD')",
    ),
    changed("logo.png", 0, 0, "", "added"),
  ],
  runs: [check("e2e", "success"), check("lint", "success")],
  ...over,
});

/** A project on acme/web with a coordinator and a machine that has the repository. */
export async function gitProject(broker: Broker): Promise<string> {
  const p = await broker.project("Billing web", { repository: "acme/web", makeRepository: false });
  await broker.coordinator(gitCoordinator);
  await broker.machine("linux-01", gitWorker, "dev", [], false, [], ["claude-code"], "", ["acme/web"]);
  return p;
}
