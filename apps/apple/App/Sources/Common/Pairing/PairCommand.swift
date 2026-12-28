import ClientKit
import DesignSystem
import SwiftUI

struct PairCommand: View {
    @Bindable var pair: PairCode
    var quiet = false

    var body: some View {
        VStack(alignment: .leading, spacing: Kit.now.gap) {
            Segments("pair-os", place: .sheet, options: PairSystem.allCases.map { ($0, $0.rawValue) }, selection: $pair.system)
            if pair.expired {
                Lead("The command you copied before has expired. Use this one.", leading: true).accessibilityIdentifier("pair-expired")
            }
            Lead("Paste this in its terminal. \(once)", leading: true).monospacedDigit().accessibilityIdentifier("pair-time")
            CommandBox(text: pair.command.isEmpty ? "Getting a code" : pair.command, tall: true)
            if quiet { hints }
        }
        .region("pair-command")
    }

    private var once: String {
        let left = pair.minutesLeft
        return left > 0 ? "It works once, for \(left) \(left == 1 ? "minute" : "minutes")." : "It works once."
    }

    private var hints: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("An error in the terminal says what went wrong.")
            if !address.isEmpty {
                hint("Can the machine reach \(host)? Try ", code: "curl -I \(address)", " there.")
            }
            hint("\(AppInfo.product) on the machine writes to ", code: "~/.local/state/daemon.log")
        }
        .words(.sub)
        .foregroundStyle(Theme.text2)
        .fixedSize(horizontal: false, vertical: true)
        .padding(.horizontal, 6)
        .padding(.top, 2)
        .region("pair-nocontact")
    }

    private var address: String { pair.command.firstMatch(of: #/https?:\/\/[^\/\s]+/#).map { String($0.output) } ?? "" }

    private var host: String { address.replacing(#/^https?:\/\//#, with: "") }

    private func hint(_ words: String, code: String, _ after: String = "") -> Text {
        var line = AttributedString(words)
        var typed = AttributedString(code)
        typed.font = Theme.code(Role.sub.size * 0.94)
        typed.foregroundColor = Theme.text
        line.append(typed)
        line.append(AttributedString(after))
        return Text(line)
    }
}

struct CopyCommand: View {
    @Environment(AppModel.self) private var model
    let pair: PairCode

    var body: some View {
        Button(pair.copied ? "Copied" : "Copy Command") { pair.copy(model) }
            .buttonStyle(.main.wide)
            .disabled(pair.command.isEmpty)
            .contentTransition(.opacity)
            .animation(.fade, value: pair.copied)
            .accessibilityIdentifier("copy-command")
    }
}
