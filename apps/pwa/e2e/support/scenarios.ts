// Scripts for the fake coordinator host and the fake worker harness (e2e/go/fakes/claude).

/** The coordinator: starts a thread for "start: …" messages, answers, and asks a decision on "which". */
export const coordinator = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "start: screen"],
      steps: [
        { mcp: "post_message", args: { text: "On it." } },
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "computer" } },
        },
      ],
    },
    {
      match: ["chat.message", "start: deploy"],
      steps: [
        { mcp: "post_message", args: { text: "On it." } },
        {
          mcp: "start_thread",
          args: {
            title: "{{env.text}}",
            goal: "{{env.text}}",
            needs: { kind: "code", secrets: ["stripe/deploy-key"] },
          },
        },
      ],
    },
    {
      match: ["chat.message", "start: codex"],
      steps: [
        { mcp: "post_message", args: { text: "On it." } },
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code" }, harness: "codex" },
        },
      ],
    },
    {
      match: ["chat.message", "start: tagged"],
      steps: [
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code" } },
        },
        { mcp: "post_message", args: { text: "On it. I started [it](thread:{{last.thread}}) for you." } },
      ],
    },
    {
      match: ["chat.message", "start:"],
      steps: [
        { mcp: "post_message", args: { text: "On it." } },
        {
          mcp: "start_thread",
          args: { title: "{{env.text}}", goal: "{{env.text}}", needs: { kind: "code" } },
        },
      ],
    },
    {
      match: ["chat.message", "which"],
      steps: [
        {
          mcp: "request_decision",
          args: {
            question: "Which Stripe account is canonical for refunds?",
            options: ["acct_1Nx · US", "acct_9Qa · EU"],
            recommended: 0,
          },
        },
      ],
    },
    { match: ["decision.answered"], steps: [{ mcp: "post_message", args: { text: "Using {{env.text}}." } }] },
    { match: ["chat.message", "say nothing"], steps: [{ sleep_ms: 3000 }] },
    { match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] },
    { match: ["thread.idle"], steps: [{ mcp: "post_message", args: { text: "{{env.name}} is done." } }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});

/** A code worker: checklist, a failing then passing test run, an edit with a diff, an output, then waits for you. */
export const worker = JSON.stringify({
  rules: [
    { match: ["stopped"], steps: [{ text: "Picked up again." }] },
    {
      match: ["start: fix"],
      steps: [
        {
          mcp: "post_progress",
          args: {
            checklist: [
              { text: "Reproduce the bug", state: "done" },
              { text: "Fix the handler", state: "now" },
              { text: "Open the PR", state: "todo" },
            ],
          },
        },
        { text: "Reproduced. The first listener disables the button, so the second is dropped." },
        {
          tool: "Bash",
          input: { command: "echo '2 failed, 38 passed'", description: "Run the checkout tests" },
        },
        {
          tool: "Write",
          input: {
            file_path: "pay.ts",
            content: "btn.addEventListener('pointerup', submit, { once: true })\n",
          },
        },
        { tool: "Bash", input: { command: "echo '40 passed'", description: "Run them again" } },
        { mcp: "report_output", args: { kind: "pr", name: "PR #486", url: "https://example.com/pr/486" } },
        {
          mcp: "post_progress",
          args: {
            checklist: [
              { text: "Reproduce the bug", state: "done" },
              { text: "Fix the handler", state: "done" },
              { text: "Open the PR", state: "done" },
            ],
          },
        },
        { text: "Patched: listen to pointerup only." },
      ],
    },
    {
      match: ["start: slow"],
      steps: [
        { text: "Working on it." },
        { tool: "Bash", input: { command: "echo step one", description: "First" } },
        { sleep_ms: 60000 },
        { text: "Slow work done." },
      ],
    },
    {
      match: ["start: risky"],
      steps: [
        { tool: "Bash", input: { command: "docker compose down -v", description: "Deletes 3 volumes" } },
        { text: "Volumes removed." },
      ],
    },
    {
      match: ["start: deploy"],
      steps: [
        {
          tool: "Bash",
          input: {
            // The value comes in the run's file once you allow the connection; the key is not in the command, so
            // a run without it has nothing to redact.
            command:
              'for i in $(seq 150); do set -a; . "$CONNECTORS_FILE"; set +a; [ -n "$STRIPE_DEPLOY_KEY" ] && break; sleep 0.2; done; ' +
              'test "${STRIPE_DEPLOY_KEY#sk-or-test-}" = 1234 && echo has-key || echo no-key',
            description: "Check the key",
          },
        },
        { text: "Checked the key." },
        { sleep_ms: 60000 },
      ],
    },
    {
      match: ["start: tag"],
      steps: [
        {
          tool: "Bash",
          input: { command: "git push origin --tags 2>/dev/null; echo tagged", description: "Push the tags" },
        },
        { text: "Tagged." },
      ],
    },
    {
      match: ["start: branch"],
      steps: [
        {
          tool: "Bash",
          input: {
            command: "git push origin fix/branch 2>/dev/null; echo pushed",
            description: "Push the branch",
          },
        },
        { text: "Pushed the branch." },
      ],
    },
    {
      match: ["start: push"],
      steps: [
        {
          tool: "Bash",
          input: { command: "git push origin main 2>/dev/null; echo pushed", description: "Push the branch" },
        },
        { text: "Pushed." },
      ],
    },
    { match: ["Why do you need this"], steps: [{ text: "The old volumes hold Node 20 caches." }] },
    { match: ["start: codex"], steps: [{ text: "Signed in and done." }] },
    { match: [""], steps: [{ text: "Okay." }] },
  ],
});

/** A computer-use worker that clicks and types on its own desktop and waits so you can watch. */
export const screenWorker = JSON.stringify({
  rules: [
    {
      match: ["start: screen"],
      steps: [
        { mcp: "computer_screenshot", args: {} },
        { mcp: "computer_click", args: { x: 300, y: 230, intent: "fill", why: "focus the field" } },
        { mcp: "computer_type", args: { text: "hello from the agent" } },
        { sleep_ms: 90000 },
        { text: "Typed it." },
      ],
    },
  ],
});

/** Two threads that talk: the target works for a while; the sender messages it when told to. */
export const talkers = JSON.stringify({
  rules: [
    {
      match: ["Can you re-run the export?"],
      steps: [{ text: "Re-running it." }, { sleep_ms: 2000 }, { text: "Export re-run." }],
    },
    {
      match: ["send now"],
      steps: [
        {
          mcp: "sessions_send",
          args: {
            to: "{{env.to}}",
            text: "Can you re-run the export?\nThe March one failed.",
            mode: "notify",
          },
        },
        { text: "Sent." },
      ],
    },
    {
      match: ["start: export"],
      steps: [{ text: "Exporting." }, { sleep_ms: 30000 }, { text: "Export ready." }],
    },
    { match: ["start: notes"], steps: [{ text: "Ready." }] },
  ],
});

/** "seed files": the coordinator writes a plan, a CSV, invoice notes and a conflict copy, then points at two files
 * (the Apple suite's Scenarios.files); the plan is written twice, so it has two versions. */
export const files = JSON.stringify({
  rules: [
    {
      match: ["chat.message", "seed files"],
      steps: [
        { mcp: "files_write", args: { path: "outputs/currency-fix-plan.md", text: "# Draft plan\n" } },
        {
          mcp: "files_write",
          args: {
            path: "outputs/currency-fix-plan.md",
            text: "# Currency fix plan\n\nThree October invoices were billed in USD.\n\n```\nacct_1Nx · US · canonical for refunds\n```\n",
          },
        },
        { mcp: "files_write", args: { path: "outputs/refunds.csv", text: "customer,amount\nAcme,812.40\n" } },
        {
          mcp: "files_write",
          args: { path: "invoices/october.md", text: "# October\n\nEU customers sit on acct_9Qa.\n" },
        },
        { mcp: "files_write", args: { path: "invoices/totals.md", text: "Total 2,140.18" } },
        { mcp: "files_write", args: { path: "invoices/totals.md", text: "Total 2,140.81", if_version: 0 } },
        {
          mcp: "post_message",
          args: {
            text: "Done. The plan and the refunds are in Outputs.",
            files: ["outputs/currency-fix-plan.md", "outputs/refunds.csv"],
          },
        },
      ],
    },
    { match: ["chat.message"], steps: [{ mcp: "post_message", args: { text: "Noted." } }] },
    { match: ["New event"], steps: [{ sleep_ms: 1 }] },
  ],
});
