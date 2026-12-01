import DesignSystem
import SwiftUI

/// The recovery phrase, shown once (component 56): twelve numbered words, Copy, and one way out. It cannot be swiped
/// away and has no close button; the words are kept nowhere.
struct PhraseSheet: View {
    let words: String
    let saved: () -> Void
    @State private var copied = false

    var body: some View {
        let list = words.split(separator: " ").map(String.init)
        let columns = Theme.mac ? 3 : 2
        let rows = list.count / columns
        VStack(spacing: 0) {
            Text("Recovery Phrase")
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
                .padding(.top, 16)
            Text("Keep these 12 words")
                .font(.scaled(size: 22, weight: .semibold))
                .foregroundStyle(Theme.text)
                .padding(.top, 24)
            Text("They are shown only once")
                .font(.scaled(size: 17))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .padding(.top, 6)
                .padding(.bottom, 18)
            HStack(alignment: .top, spacing: 8) {
                ForEach(0..<columns, id: \.self) { c in
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(0..<rows, id: \.self) { r in
                            let i = c * rows + r
                            HStack(spacing: 12) {
                                Text(verbatim: "\(i + 1)")
                                    .font(.scaled(size: 15))
                                    .monospacedDigit()
                                    .foregroundStyle(Theme.text3)
                                    .frame(width: 22, alignment: .trailing)
                                Text(verbatim: list[i])
                                    .font(.scaled(size: 21, weight: .semibold))
                                    .foregroundStyle(Theme.text)
                                    .lineLimit(1)
                            }
                            .frame(height: 46)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Color.white.opacity(0.07)))
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("phrase-words")
            Button {
                BackupWords.copy(words)
                copied = true
            } label: {
                Text(copied ? "✓ Copied" : "Copy").frame(minWidth: 72)
            }
            .buttonStyle(.pillPrimary)
            .padding(.top, 16)
            .accessibilityIdentifier("phrase-copy")
            Spacer(minLength: 12)
            Button("I Saved Them", action: saved)
                .buttonStyle(.pillPrimaryLarge)
                .accessibilityIdentifier("phrase-saved")
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, Theme.mac ? 20 : 26)
        .interactiveDismissDisabled()
        .phraseSheetSize(height: 500)
        .region("phrase-sheet")
    }
}

extension View {
    /// The size of the phrase sheets: full height on iPhone with no grabber, a fixed panel on the Mac.
    func phraseSheetSize(height: CGFloat) -> some View {
        #if os(macOS)
            frame(width: 640, height: height).presentationBackground(.regularMaterial)
        #else
            presentationDetents([.large]).presentationDragIndicator(.hidden).presentationBackground(.regularMaterial)
        #endif
    }
}
