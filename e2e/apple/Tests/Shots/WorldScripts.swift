import Foundation

/// What the fake coordinator and the fake agents of the pictures' workspace say and do.
@MainActor
enum WorldScripts {
    static let coordinator = script([
        rule(
            "chat.message", "Safari",
            [
                say("I can reproduce it on iOS 26. I started a thread on `mac-studio`."),
                start("Fix Safari checkout", "Safari checkout breaks on iOS 26. Find out why and fix it.")
            ]),
        rule(
            "chat.message", "charged twice",
            [
                start("Prepare refunds", "Find who the pay sheet charged twice on the 14th and get their refunds ready."),
                say(
                    "Found three customers charged twice:\n\n- **Northwind** is owed $2,140.18\n- **Lumen Labs** already got a credit note\n"
                        + "- **Fern & Co** too\n\nThe list goes into `refunds.csv`.")
            ]),
        rule(
            "chat.message", "receipt emails",
            [
                start("Trim the receipt emails", "The receipt emails are too long. Cut them to what people need."),
                say("Started. It reads the six templates first.")
            ]),
        rule("chat.message", "receipts match", [start("Match the receipts", "Compare every receipt with its charge.")]),
        rule(
            "chat.message", "screen",
            [
                start("Check the checkout screen", "Open the checkout in the browser and look at it. start: screen", needs: "computer")
            ]),
        rule("chat.message", "charts", [start("Make the Q4 pack", "start: kinds Make a deck, a chart, a table and a diagram for Q4.")]),
        rule("chat.message", "docs", [start("Update the docs", "Explain the new export on the refunds page.")]),
        rule("chat.message", "push", [start("Rename the pay button", "Call the button Pay, with the amount on it.")]),
        rule(
            "chat.message", "files",
            [
                write("outputs/refund-plan.md", plan), write("outputs/refunds.csv", refunds),
                write("receipts/october.md", "# October\n\nAll 212 receipts match a charge.\n"),
                write("receipts/september.md", "# September\n\nAll 198 receipts match.\n"),
                ["mcp": "post_message", "args": ["text": "The plan and the list are in Files.", "files": ["outputs/refund-plan.md", "outputs/refunds.csv"]]]
            ]),
        rule(
            "chat.message", "Which",
            [
                [
                    "mcp": "request_decision",
                    "args": [
                        "question": "Which Stripe account pays the refunds?", "options": ["The EU account", "The US account"], "recommended": 0
                    ]
                ]
            ]),
        rule("decision.answered", steps: [say("Using {{env.text}}.")]),
        rule("chat.message", steps: [say("Noted.")]),
        rule("New event", steps: [["sleep_ms": 1]])
    ])

    static let worker: String = {
        let kinds = (try? JSONSerialization.jsonObject(with: Data(ArtifactKindScenarios.worker.utf8)) as? JSON)?["rules"] as? [JSON] ?? []
        let checkout = ["Break it on purpose", "Find the cause", "Fix it", "Run every checkout test"]
        let refund = ["Find the double charges", "Check the credit notes", "Prepare refunds", "Update the export", "Report back"]
        return script(
            kinds + [
                rule(
                    "Safari checkout breaks",
                    steps: [
                        steps(checkout, 1), ["think": "The pay sheet loses its focus when the keyboard opens."],
                        bash("mkdir -p src && printf 'export const pay = () => submit();\\n' > src/pay-sheet.ts && echo ok", "Read pay-sheet.ts"),
                        ["tool": "Read", "input": ["file_path": "src/pay-sheet.ts"]],
                        ["text": "The pay sheet lost its focus when Safari opened the keyboard."],
                        [
                            "tool": "Write",
                            "input": ["file_path": "src/pay-sheet.ts", "content": "btn.addEventListener('pointerup', submit, { once: true })\n"]
                        ],
                        bash("echo '34 passed'", "Run 34 tests"), steps(checkout, 3),
                        ["text": "It holds it now, and all 34 checkout tests pass. The fix is in `src/pay-sheet.ts`."],
                        bash("git push origin main 2>/dev/null; echo pushed", "Push the fix"), ["text": "Pushed."]
                    ]),
                rule(
                    "charged twice",
                    steps: [
                        steps(refund, 1), bash("echo '1,204 charges'", "Read 1,204 charges"),
                        bash("printf 'a,b\\n1,2\\n' > refunds.csv; echo 3 rows", "Write refunds.csv"),
                        ["text": "Found three customers charged twice. Two already got a credit note in October."],
                        ["tool": "Read", "input": ["file_path": "refunds.csv"]], ["usage": 0.38],
                        ["think": "The October notes are in the old format."], bash("sleep 20000", "Check the October credit notes")
                    ]),
                rule(
                    "receipt emails",
                    steps: [
                        ["text": "Six templates say the same thing twice. I am cutting the second half of each."],
                        ["tool": "Read", "input": ["file_path": "README.md"]], ["sleep_ms": 30_000_000]
                    ]),
                rule(
                    "Compare every receipt",
                    steps: [
                        bash("echo '41 receipts'", "Download the receipts"), ["fail": "The receipts export timed out"]
                    ]),
                rule(
                    "Explain the new export",
                    steps: [
                        bash("echo docs", "Read docs/refunds.md"),
                        ["text": "The refunds page explains the export now, with one example and one picture."]
                    ]),
                rule(
                    "Call the button Pay",
                    steps: [
                        bash(
                            "printf 'one\\ntwo\\n' >> README.md && mkdir -p src/billing && printf 'export const fee = 1;\\n' > src/billing/fee.ts",
                            "Change pay-button.ts"),
                        ["mcp": "open_pull_request", "args": ["title": "Say the amount on the pay button", "head": "pay-button"]],
                        ["text": "The button says \u{201C}Pay $128.00\u{201D} now, in every language."]
                    ]),
                rule(
                    "start: screen",
                    steps: [
                        ["mcp": "computer_screenshot", "args": JSON()],
                        ["mcp": "computer_click", "args": ["x": 300, "y": 230, "intent": "fill", "why": "Open the checkout"]],
                        ["mcp": "computer_type", "args": ["text": "hello from the agent"]], ["sleep_ms": 30_000_000]
                    ]),
                rule("", steps: [["text": "Okay."]])
            ])
    }()

    private static let plan = """
        # Refund plan

        Three customers paid twice on the 14th. Two of them got a credit note in October.

        ## Who is owed

        | Customer | Owed |
        | --- | --- |
        | Northwind | $2,140.18 |
        | Lumen Labs | Credited |
        | Fern & Co | Credited |

        ## What happens next

        The refund goes out on Friday through the EU account.

        ```ts
        export const account = "acct_9Qa";
        for (const l of lines) total += l.amount * l.rate;
        ```

        > The export then shows all three on one line each.

        """

    private static let refunds = """
        customer,reason,amount
        Northwind,"Charged twice, no credit note",2140.18
        Lumen Labs,Credited Oct 21,640.00
        Fern & Co,Credited Oct 22,312.50

        """

    private static func script(_ rules: [JSON]) -> String {
        guard let data = try? JSONSerialization.data(withJSONObject: ["rules": rules]) else { return #"{"rules":[]}"# }
        return String(decoding: data, as: UTF8.self)
    }

    private static func rule(_ one: String, _ two: String, _ steps: [JSON]) -> JSON { ["match": [one, two], "steps": steps] }

    private static func rule(_ one: String, steps: [JSON]) -> JSON { ["match": [one], "steps": steps] }

    private static func say(_ text: String) -> JSON { ["mcp": "post_message", "args": ["text": text]] }

    private static func write(_ path: String, _ text: String) -> JSON { ["mcp": "files_write", "args": ["path": path, "text": text]] }

    private static func start(_ title: String, _ goal: String, needs: String = "code") -> JSON {
        ["mcp": "start_thread", "args": ["title": title, "goal": goal, "needs": ["kind": needs]] as JSON]
    }

    private static func bash(_ command: String, _ what: String) -> JSON {
        ["tool": "Bash", "input": ["command": command, "description": what]]
    }

    private static func steps(_ texts: [String], _ done: Int) -> JSON {
        let list = texts.enumerated().map { ["text": $1, "state": $0 < done ? "done" : $0 == done ? "now" : "todo"] }
        return ["mcp": "post_progress", "args": ["checklist": list]]
    }
}
