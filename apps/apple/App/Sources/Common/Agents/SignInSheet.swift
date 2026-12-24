import AppRules
import DesignSystem
import SwiftUI

struct SignInSheet: View {
    private static let commands = ["claude-code": "claude", "codex": "codex login", "opencode": "opencode auth login", "grok-build": "grok login"]
    private static let keys = ["gemini-cli": "GEMINI_API_KEY", "computer-use": "ANTHROPIC_API_KEY"]

    static func signsIn(_ harness: String) -> Bool { commands[harness] != nil || keys[harness] != nil }

    let harness: String
    let machine: String

    var body: some View {
        let command = Self.commands[harness]
        SheetPage(Fmt.harness(harness)) {
            Lead("\(command == nil ? "Set this where the daemon of \(machine) runs." : "Run this on \(machine).") It shows here within a minute.")
            CommandBox(text: command ?? "\(Self.keys[harness] ?? "")=", copies: true, id: "sign-in-command")
        }
        .region("sign-in-sheet")
    }
}
