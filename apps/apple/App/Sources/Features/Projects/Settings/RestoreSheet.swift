import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

struct RestoreSheet: View {
    @Environment(\.dismiss) private var dismiss
    let opens: (String) -> Bool
    let restore: (String) async throws -> Void
    @State private var text = ""
    @State private var wrong = ""
    @State private var busy = false
    @FocusState private var typing: Bool

    var body: some View {
        let typed = BackupWords.typed(text)
        let words = typed.joined(separator: " ")
        SheetPage("Recovery Phrase", width: 460) {
            Text("The 12 words you saved when you turned on backup.")
                .words(.sub)
                .foregroundStyle(Theme.text2)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 6)
            TextField("Recovery phrase", text: $text, prompt: Text("Recovery phrase").foregroundStyle(Theme.text3), axis: .vertical)
                .lineLimit(3...4)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                    .keyboardType(.asciiCapable)
                #endif
                .field(lines: true)
                .focused($typing)
                .accessibilityLabel("Recovery phrase")
                .accessibilityIdentifier("restore-words")
            offers(typed)
            HStack(spacing: 10) {
                Text("\(min(typed.count, 12)) of 12")
                    .words(.sub)
                    .monospacedDigit()
                    .foregroundStyle(Theme.text3)
                    .accessibilityIdentifier("restore-count")
                Spacer(minLength: 0)
                Button("Paste") { text = BackupWords.pasted() }
                    .buttonStyle(.quiet.small)
                    .accessibilityIdentifier("restore-paste")
            }
            .padding(.horizontal, 6)
            if !wrong.isEmpty {
                Text(wrong)
                    .words(.sub)
                    .foregroundStyle(Theme.danger)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 6)
                    .accessibilityIdentifier("restore-wrong")
            }
        } foot: {
            Button(busy ? "Restoring" : "Restore") { go(words) }
                .buttonStyle(.main.wide)
                .disabled(typed.count != 12 || !phraseOk(words: words) || busy)
                .accessibilityIdentifier("restore-go")
        }
        .interactiveDismissDisabled(busy)
        .region("restore-sheet")
        .onAppear { typing = true }
        .onChange(of: text) { wrong = "" }
    }

    private func offers(_ typed: [String]) -> some View {
        let last = text.last.map(\.isWhitespace) ?? true ? "" : typed.last ?? ""
        let list = last.isEmpty || typed.count > 12 ? [] : phraseSuggest(prefix: last).filter { $0 != last }
        return HStack(spacing: 8) {
            ForEach(list, id: \.self) { word in
                Button(word) { text = (typed.dropLast() + [word]).joined(separator: " ") + " " }.buttonStyle(.quiet.small)
            }
            Spacer(minLength: 0)
        }
        .frame(height: Kit.pick(36, pad: 36, mac: 24))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("restore-offers")
    }

    private func go(_ words: String) {
        guard !busy else { return }
        guard opens(words) else {
            wrong = "These words don\u{2019}t open the backup."
            return
        }
        busy = true
        Task {
            defer { busy = false }
            do {
                try await restore(words)
                text = ""
                dismiss()
            } catch {
                wrong = Fmt.nice(error.localizedDescription)
            }
        }
    }
}
