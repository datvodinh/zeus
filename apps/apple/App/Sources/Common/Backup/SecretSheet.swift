import DesignSystem
import SwiftUI

struct SecretSheet<Content: View>: View {
    let title: String
    let words: String
    let secret: String
    let id: String
    let saved: () -> Void
    @ViewBuilder let content: Content
    @State private var copied = false

    var body: some View {
        SheetPage(title, width: 460, closes: false) {
            SheetQuestion(words)
            content
        } foot: {
            if Kit.wide {
                copy
                save
            } else {
                save
                copy
            }
        }
        .interactiveDismissDisabled()
        .region("\(id)-sheet")
    }

    private var save: some View {
        Button("I Saved Them") {
            if copied { Clipboard.clearSecret() }
            saved()
        }
        .buttonStyle(.main.wide)
        .accessibilityIdentifier("\(id)-saved")
    }

    private var copy: some View {
        Button(copied ? "Copied" : "Copy") {
            Clipboard.copy(secret: secret)
            copied = true
        }
        .buttonStyle(.quiet.wide)
        .accessibilityIdentifier("\(id)-copy")
    }
}

struct PhraseSheet: View {
    let words: String
    let saved: () -> Void

    var body: some View {
        SecretSheet(title: "Recovery Phrase", words: "Keep these 12 words. You see them only once.", secret: words, id: "phrase", saved: saved) {
            Grid(alignment: .leading, horizontalSpacing: Kit.pick(18, pad: 14, mac: 10), verticalSpacing: Kit.pick(14, pad: 12, mac: 10)) {
                ForEach(Array(rows.enumerated()), id: \.offset) { _, row in
                    GridRow {
                        ForEach(row, id: \.number) { word in
                            HStack(spacing: 0) {
                                Text(verbatim: "\(word.number)")
                                    .font(.role(.body, .regular))
                                    .monospacedDigit()
                                    .foregroundStyle(Theme.text3)
                                    .frame(width: CGFloat(Kit.pick(30, pad: 28, mac: 24)).grown, alignment: .leading)
                                Text(verbatim: word.text).words(.strong).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.8)
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .accessibilityElement(children: .combine)
                        }
                    }
                }
            }
            .padding(.vertical, Kit.pick(20, pad: 18, mac: 14))
            .padding(.horizontal, Kit.pick(22, pad: 20, mac: 16))
            .card()
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("phrase-words")
        }
    }

    private struct Word {
        let number: Int
        let text: String
    }

    private var rows: [[Word]] {
        let all = words.split(separator: " ").enumerated().map { Word(number: $0.offset + 1, text: String($0.element)) }
        let across = Kit.wide ? 3 : 2
        return stride(from: 0, to: all.count, by: across).map { Array(all[$0..<min($0 + across, all.count)]) }
    }
}

struct CodesSheet: View {
    let codes: [String]
    let saved: () -> Void

    var body: some View {
        SecretSheet(
            title: "Recovery Codes", words: "Each code signs you in once. You see them only once.", secret: codes.joined(separator: "\n"),
            id: "codes", saved: saved
        ) {
            Codes(codes: codes)
        }
    }
}

struct Codes: View {
    let codes: [String]

    var body: some View {
        let across = Array(repeating: GridItem(.flexible(), spacing: 14), count: 2)
        LazyVGrid(columns: across, spacing: Kit.pick(10, pad: 9, mac: 8)) {
            ForEach(codes, id: \.self) { code in
                Text(verbatim: code).words(.code).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.8).textSelection(.enabled)
            }
        }
        .padding(.vertical, Kit.pick(20, pad: 16, mac: 14))
        .padding(.horizontal, 14)
        .card()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("recovery-codes")
    }
}
