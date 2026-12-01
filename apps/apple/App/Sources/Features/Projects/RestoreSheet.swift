import CoreFFI
import DesignSystem
import SwiftUI

/// Entering the recovery phrase to restore a project (component 56): one field, Paste, a count, our own bar of up
/// to three words of the list, and Restore, on only when the words pass the checksum. Words that do not open the
/// backup say so with no call. `restore` gets the words once; nothing here keeps them.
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
        let ready = typed.count == 12 && phraseOk(words: words)
        VStack(spacing: 0) {
            ZStack {
                Text("Recovery Phrase")
                    .font(.scaled(size: 17, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .accessibilityAddTraits(.isHeader)
                HStack {
                    RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                        .keyboardShortcut(.cancelAction)
                        .accessibilityLabel("Close")
                        .accessibilityIdentifier("restore-close")
                    Spacer()
                }
            }
            .padding(.top, 10)
            VStack(alignment: .leading, spacing: 10) {
                TextEditor(text: $text)
                    .font(.scaled(size: 21))
                    .lineSpacing(5)
                    .scrollContentBackground(.hidden)
                    .autocorrectionDisabled()
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.asciiCapable)
                    #endif
                    .focused($typing)
                    .frame(minHeight: 90, maxHeight: 120)
                    .accessibilityLabel("Recovery phrase")
                    .accessibilityIdentifier("restore-words")
                HStack {
                    Text(verbatim: "\(min(typed.count, 12))/12")
                        .font(.scaled(size: 15))
                        .monospacedDigit()
                        .foregroundStyle(Theme.text3)
                        .accessibilityIdentifier("restore-count")
                    Spacer()
                    Button("Paste") { text = BackupWords.pasted() }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("restore-paste")
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 14)
            .padding(.bottom, 12)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.overlay(0.07)))
            .padding(.top, 12)
            Spacer(minLength: 8)
            offers(typed)
            HStack(spacing: 6) {
                if !wrong.isEmpty { StatusWords(.failed, wrong) }
            }
            .frame(height: 22)
            .padding(.top, 6)
            .padding(.bottom, 12)
            .accessibilityIdentifier("restore-wrong")
            Button {
                go(words)
            } label: {
                ZStack {
                    Text("Restore").opacity(busy ? 0 : 1)
                    if busy { Spinner(size: 18, line: 2, ink: Theme.onAccent) }
                }
            }
            .buttonStyle(.pillPrimaryLarge)
            .disabled(!ready || busy)
            .opacity(ready ? 1 : 0.4)
            .accessibilityIdentifier("restore-go")
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, Theme.mac ? 20 : 10)
        .interactiveDismissDisabled(busy)
        .phraseSheetSize(height: 400)
        .region("restore-sheet")
        .onAppear { typing = true }
        .onChange(of: text) { wrong = "" }
    }

    /// The bar of words that start with the letters typed: tapping one completes the word and adds a space.
    private func offers(_ typed: [String]) -> some View {
        let last = text.last.map(\.isWhitespace) ?? true ? "" : typed.last ?? ""
        let list = last.isEmpty || typed.count > 12 ? [] : phraseSuggest(prefix: last).filter { $0 != last }
        return HStack(spacing: 6) {
            ForEach(Array(list.enumerated()), id: \.element) { i, word in
                Button {
                    text = (typed.dropLast() + [word]).joined(separator: " ") + " "
                } label: {
                    Text(verbatim: word)
                        .font(.scaled(size: 17))
                        .foregroundStyle(i == 0 ? Theme.text : Theme.text2)
                        .frame(maxWidth: .infinity)
                        .frame(height: 40)
                        .background(RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.overlay(0.12)))
                }
                .buttonStyle(.plain)
            }
        }
        .frame(height: 52)
        .accessibilityIdentifier("restore-offers")
    }

    private func go(_ words: String) {
        guard !busy else { return }
        guard opens(words) else {
            wrong = "These words don’t open the backup"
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
                wrong = error.localizedDescription
            }
        }
    }
}
