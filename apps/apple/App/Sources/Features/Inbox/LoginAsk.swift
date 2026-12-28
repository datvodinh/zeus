import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct LoginAsk: View {
    @Environment(\.openURL) private var openURL
    let l: LoginVm
    let head: AskHead
    let close: () -> Void
    @State private var copied = false

    private var inRow: Bool { Kit.wide && !head.alone }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            AskWords(
                question: l.code.isEmpty ? l.words : "Sign in to \(Fmt.loginName(l.harness)) with this code", who: head.who, at: head.at,
                corner: Corner(id: "sign-in-close", action: close))
            if !l.code.isEmpty { BigCode(code: l.code, big: head.alone, id: "sign-in-code").padding(.bottom, 10) }
            HStack(spacing: 8) {
                if inRow { Spacer(minLength: 0) }
                if !l.code.isEmpty {
                    Button(copied ? "Copied" : "Copy Code") {
                        Clipboard.copy(l.code)
                        copied = true
                    }
                    .buttonStyle(.quiet.wide)
                    .accessibilityIdentifier("copy-code")
                }
                Button("Open Page") { if let url = URL(string: l.url) { openURL(url) } }
                    .buttonStyle(.main.wide)
                    .accessibilityIdentifier("open-login")
            }
            .environment(\.asksInRow, inRow)
        }
        .padding(Kit.pick(10, pad: 12, mac: 12))
        .environment(\.ground, .card)
        .modifier(CopiedFades(copied: $copied))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("sign-in-page")
    }
}
