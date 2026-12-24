import Foundation

/// The pictures' workspace: what it holds, and what the fake coordinator and the fake agents in it say and do. The Mac's
/// pictures read the same text (`e2e/apple/mac/broker.py`).
enum WorldScripts {
    /// The workspace, each `"@name"` in it replaced by that text's lines. Read anew each time, so a part can be sent.
    static var data: JSON { json(whole) }

    private static let whole: String = {
        var whole = world
        for (name, lines) in json(world)["texts"] as? [String: [String]] ?? [:] {
            whole = whole.replacingOccurrences(of: "\"@\(name)\"", with: text([lines.joined(separator: "\n")]).dropFirst().dropLast())
        }
        return whole
    }()

    static var coordinator: String { text(["rules": rules(data["coordinator"])]) }
    @MainActor static var worker: String { text(["rules": rules(json(ArtifactKindScenarios.worker)["rules"]) + rules(data["worker"])]) }

    private static func rules(_ list: Any?) -> [Any] { list as? [Any] ?? [] }

    private static func json(_ text: String) -> JSON { (try? JSONSerialization.jsonObject(with: Data(text.utf8)) as? JSON) ?? [:] }

    private static func text(_ value: Any) -> String {
        guard let data = try? JSONSerialization.data(withJSONObject: value) else { return "{}" }
        return String(decoding: data, as: UTF8.self)
    }

    static let world = #"""
        {
          "projects": [
            {"name": "Billing web", "look": "flower.honey.mug", "repository": "acme/web"},
            {"name": "Payments", "look": "shades.coral.camera"},
            {"name": "Docs site", "look": "glasses.sky.books"},
            {"name": "Data reports", "look": "headphones.grape.laptop"},
            {"name": "Mobile app", "look": "hard-hat.mint.wrench"},
            {"name": "Landing page", "look": "beanie.rose.brush"}
          ],
          "says": [
            {"text": "Make me charts for Q4", "wait": 9},
            {"text": "Update the docs", "wait": 4},
            {"text": "Rename it and push", "wait": 8},
            {"text": "The checkout button does nothing on Safari. Can you look?", "wait": 6},
            {"text": "The receipt emails are too long.", "wait": 4},
            {"text": "Write the files", "wait": 4},
            {"text": "Do the receipts match?", "wait": 5},
            {"text": "Some customers were charged twice on the 14th.", "wait": 6},
            {"text": "Look at the screen", "wait": 8},
            {"text": "Which account pays?", "wait": 3}
          ],
          "schedules": [
            {"name": "Nightly backup", "in": 0, "kind": "script", "cron": "0 2 * * *", "run": "echo backup-ok && echo 3 files"},
            {"name": "Refresh the cache", "in": 1, "kind": "script", "every": "1h", "run": "echo 'The disk was full' >&2; exit 1"},
            {"name": "Order totals", "in": 3, "kind": "script", "cron": "0 7 * * *", "run": "echo ok"},
            {"name": "Refund totals", "in": 0, "kind": "agent", "goal": "Add up today’s refunds and tell me if one is over $1,000.", "cron": "0 18 * * 1-5"},
            {"name": "Week in review", "in": 2, "kind": "agent", "goal": "Say in five lines what changed this week.", "cron": "0 9 * * 5"}
          ],
          "connections": [
            {"name": "stripe", "host": "api.stripe.com", "about": "Stripe, to pay refunds."},
            {"name": "deploy-token", "host": "deploy.acme.dev", "about": "Deploys the billing web app."},
            {"name": "production-db", "host": "db.acme.dev", "about": "Reads the production database."}
          ],
          "pull": {
            "id": "acme/web#1",
            "pull": {
              "title": "Say the amount on the pay button",
              "head": "pay-button",
              "base": "main",
              "sha": "sha1",
              "files": [
                {"filename": "src/billing/refunds.ts", "status": "modified", "additions": 7, "deletions": 4, "changes": 11, "patch": "@patch"},
                {
                  "filename": "src/billing/currency.ts",
                  "status": "modified",
                  "additions": 1,
                  "deletions": 1,
                  "changes": 2,
                  "patch": "@@ -1 +1 @@\n-export const usd = 2\n+export const usd = digits('USD')"
                },
                {"filename": "logo.png", "status": "added", "additions": 0, "deletions": 0, "changes": 0, "patch": ""}
              ],
              "runs": [
                {"name": "e2e", "status": "completed", "conclusion": "success", "html_url": "https://ci.example.com/e2e", "output": {"title": ""}},
                {"name": "lint", "status": "completed", "conclusion": "success", "html_url": "https://ci.example.com/lint", "output": {"title": ""}}
              ]
            }
          },
          "texts": {
            "patch": [
              "@@ -44,7 +44,8 @@ refundTotal(invoice)",
              "   const lines = invoice.lines",
              "   let total = 0",
              "-  for (const l of lines) {",
              "-    total += round(l.amount * l.rate)",
              "-  }",
              "+  for (const l of lines) {",
              "+    total += l.amount * l.rate",
              "+  }",
              "+  total = round(total, invoice.currency)",
              "   return total",
              " }",
              "@@ -63,3 +64,5 @@ round(value, currency)",
              " export function round(value, currency) {",
              "-  return Math.round(value * 100) / 100",
              "+  const d = digits(currency)",
              "+  const f = 10 ** d",
              "+  return Math.round(value * f) / f",
              " }"
            ],
            "found": [
              "Found three customers charged twice:",
              "",
              "- **Northwind** is owed $2,140.18",
              "- **Lumen Labs** already got a credit note",
              "- **Fern & Co** too",
              "",
              "The list goes into `refunds.csv`."
            ],
            "plan": [
              "# Refund plan",
              "",
              "Three customers paid twice on the 14th. Two of them got a credit note in October.",
              "",
              "## Who is owed",
              "",
              "| Customer | Owed |",
              "| --- | --- |",
              "| Northwind | $2,140.18 |",
              "| Lumen Labs | Credited |",
              "| Fern & Co | Credited |",
              "",
              "## What happens next",
              "",
              "The refund goes out on Friday through the EU account.",
              "",
              "```ts",
              "export const account = \"acct_9Qa\";",
              "for (const l of lines) total += l.amount * l.rate;",
              "```",
              "",
              "> The export then shows all three on one line each.",
              ""
            ],
            "refunds": [
              "customer,reason,amount",
              "Northwind,\"Charged twice, no credit note\",2140.18",
              "Lumen Labs,Credited Oct 21,640.00",
              "Fern & Co,Credited Oct 22,312.50",
              ""
            ]
          },
          "coordinator": [
            {
              "match": ["chat.message", "Safari"],
              "steps": [
                {"mcp": "post_message", "args": {"text": "I can reproduce it on iOS 26. I started a thread on `mac-studio`."}},
                {
                  "mcp": "start_thread",
                  "args": {"title": "Fix Safari checkout", "goal": "Safari checkout breaks on iOS 26. Find out why and fix it.", "needs": {"kind": "code"}}
                }
              ]
            },
            {
              "match": ["chat.message", "charged twice"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {
                    "title": "Prepare refunds",
                    "goal": "Find who the pay sheet charged twice on the 14th and get their refunds ready.",
                    "needs": {"kind": "code"}
                  }
                },
                {"mcp": "post_message", "args": {"text": "@found"}}
              ]
            },
            {
              "match": ["chat.message", "receipt emails"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {
                    "title": "Trim the receipt emails",
                    "goal": "The receipt emails are too long. Cut them to what people need.",
                    "needs": {"kind": "code"}
                  }
                },
                {"mcp": "post_message", "args": {"text": "Started. It reads the six templates first."}}
              ]
            },
            {
              "match": ["chat.message", "receipts match"],
              "steps": [
                {"mcp": "start_thread", "args": {"title": "Match the receipts", "goal": "Compare every receipt with its charge.", "needs": {"kind": "code"}}}
              ]
            },
            {
              "match": ["chat.message", "screen"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {
                    "title": "Check the checkout screen",
                    "goal": "Open the checkout in the browser and look at it. start: screen",
                    "needs": {"kind": "computer"}
                  }
                }
              ]
            },
            {
              "match": ["chat.message", "charts"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {"title": "Make the Q4 pack", "goal": "start: kinds Make a deck, a chart, a table and a diagram for Q4.", "needs": {"kind": "code"}}
                }
              ]
            },
            {
              "match": ["chat.message", "docs"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {"title": "Update the docs", "goal": "Explain the new export on the refunds page.", "needs": {"kind": "code"}}
                }
              ]
            },
            {
              "match": ["chat.message", "push"],
              "steps": [
                {
                  "mcp": "start_thread",
                  "args": {"title": "Rename the pay button", "goal": "Call the button Pay, with the amount on it.", "needs": {"kind": "code"}}
                }
              ]
            },
            {
              "match": ["chat.message", "files"],
              "steps": [
                {"mcp": "files_write", "args": {"text": "@plan", "path": "outputs/refund-plan.md"}},
                {"mcp": "files_write", "args": {"text": "@refunds", "path": "outputs/refunds.csv"}},
                {"mcp": "files_write", "args": {"text": "# October\n\nAll 212 receipts match a charge.\n", "path": "receipts/october.md"}},
                {"mcp": "files_write", "args": {"text": "# September\n\nAll 198 receipts match.\n", "path": "receipts/september.md"}},
                {"mcp": "post_message", "args": {"text": "The plan and the list are in Files.", "files": ["outputs/refund-plan.md", "outputs/refunds.csv"]}}
              ]
            },
            {
              "match": ["chat.message", "Which"],
              "steps": [
                {
                  "mcp": "request_decision",
                  "args": {"options": ["The EU account", "The US account"], "question": "Which Stripe account pays the refunds?", "recommended": 0}
                }
              ]
            },
            {"match": ["decision.answered"], "steps": [{"mcp": "post_message", "args": {"text": "Using {{env.text}}."}}]},
            {"match": ["chat.message"], "steps": [{"mcp": "post_message", "args": {"text": "Noted."}}]},
            {"match": ["New event"], "steps": [{"sleep_ms": 1}]}
          ],
          "worker": [
            {
              "match": ["Safari checkout breaks"],
              "steps": [
                {
                  "mcp": "post_progress",
                  "args": {
                    "checklist": [
                      {"text": "Break it on purpose", "state": "done"},
                      {"text": "Find the cause", "state": "now"},
                      {"text": "Fix it", "state": "todo"},
                      {"text": "Run every checkout test", "state": "todo"}
                    ]
                  }
                },
                {"think": "The pay sheet loses its focus when the keyboard opens."},
                {
                  "tool": "Bash",
                  "input": {
                    "command": "mkdir -p src && printf 'export const pay = () => submit();\\n' > src/pay-sheet.ts && echo ok",
                    "description": "Read pay-sheet.ts"
                  }
                },
                {"tool": "Read", "input": {"file_path": "src/pay-sheet.ts"}},
                {"text": "The pay sheet lost its focus when Safari opened the keyboard."},
                {"tool": "Write", "input": {"file_path": "src/pay-sheet.ts", "content": "btn.addEventListener('pointerup', submit, { once: true })\n"}},
                {"tool": "Bash", "input": {"command": "echo '34 passed'", "description": "Run 34 tests"}},
                {
                  "mcp": "post_progress",
                  "args": {
                    "checklist": [
                      {"text": "Break it on purpose", "state": "done"},
                      {"text": "Find the cause", "state": "done"},
                      {"text": "Fix it", "state": "done"},
                      {"text": "Run every checkout test", "state": "now"}
                    ]
                  }
                },
                {"text": "It holds it now, and all 34 checkout tests pass. The fix is in `src/pay-sheet.ts`."},
                {"tool": "Bash", "input": {"command": "git push origin main 2>/dev/null; echo pushed", "description": "Push the fix"}},
                {"text": "Pushed."}
              ]
            },
            {
              "match": ["charged twice"],
              "steps": [
                {
                  "mcp": "post_progress",
                  "args": {
                    "checklist": [
                      {"text": "Find the double charges", "state": "done"},
                      {"text": "Check the credit notes", "state": "now"},
                      {"text": "Prepare refunds", "state": "todo"},
                      {"text": "Update the export", "state": "todo"},
                      {"text": "Report back", "state": "todo"}
                    ]
                  }
                },
                {"tool": "Bash", "input": {"command": "echo '1,204 charges'", "description": "Read 1,204 charges"}},
                {"tool": "Bash", "input": {"command": "printf 'a,b\\n1,2\\n' > refunds.csv; echo 3 rows", "description": "Write refunds.csv"}},
                {"text": "Found three customers charged twice. Two already got a credit note in October."},
                {"tool": "Read", "input": {"file_path": "refunds.csv"}},
                {"usage": 0.38},
                {"think": "The October notes are in the old format."},
                {"tool": "Bash", "input": {"command": "sleep 20000", "description": "Check the October credit notes"}}
              ]
            },
            {
              "match": ["receipt emails"],
              "steps": [
                {"text": "Six templates say the same thing twice. I am cutting the second half of each."},
                {"tool": "Read", "input": {"file_path": "README.md"}},
                {"sleep_ms": 30000000}
              ]
            },
            {
              "match": ["Compare every receipt"],
              "steps": [
                {"tool": "Bash", "input": {"command": "echo '41 receipts'", "description": "Download the receipts"}},
                {"fail": "The receipts export timed out"}
              ]
            },
            {
              "match": ["Explain the new export"],
              "steps": [
                {"tool": "Bash", "input": {"command": "echo docs", "description": "Read docs/refunds.md"}},
                {"text": "The refunds page explains the export now, with one example and one picture."}
              ]
            },
            {
              "match": ["Call the button Pay"],
              "steps": [
                {
                  "tool": "Bash",
                  "input": {
                    "command": "printf 'one\\ntwo\\n' >> README.md && mkdir -p src/billing && printf 'export const fee = 1;\\n' > src/billing/fee.ts",
                    "description": "Change pay-button.ts"
                  }
                },
                {"mcp": "open_pull_request", "args": {"title": "Say the amount on the pay button", "head": "pay-button"}},
                {"text": "The button says “Pay $128.00” now, in every language."}
              ]
            },
            {
              "match": ["start: screen"],
              "steps": [
                {"mcp": "computer_screenshot", "args": {}},
                {"mcp": "computer_click", "args": {"intent": "fill", "why": "Open the checkout", "x": 300, "y": 230}},
                {"mcp": "computer_type", "args": {"text": "hello from the agent"}},
                {"sleep_ms": 30000000}
              ]
            },
            {"match": [""], "steps": [{"text": "Okay."}]}
          ]
        }
        """#
}
