import DesignSystem
import SwiftUI

struct AboutSheet: View {
    private static let facts = [
        ("No internet", "It loads only its own files. What you type in it stays in the project."),
        ("Away from your session", "It has no cookie and no key of yours."),
        ("Checked before it was kept", "Every file was checked for secrets."),
        ("Never a sign-in page", "The app never fills a password in it, whatever it shows.")
    ]

    var body: some View {
        SheetPage("Made by an Agent") {
            Rows {
                ForEach(Self.facts, id: \.0) { title, words in
                    VStack(alignment: .leading, spacing: 0) {
                        Text(title).words(.body, .semibold).foregroundStyle(Theme.text)
                        Text(words).words(.sub).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, Kit.pick(18, pad: 14, mac: 14))
                    .padding(.vertical, Kit.pick(12, pad: 9, mac: 9))
                    .accessibilityElement(children: .combine)
                }
            }
        }
        .region("artifact-about")
    }
}
