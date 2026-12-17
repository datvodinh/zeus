import DesignSystem
import SwiftUI

/// What the sandbox keeps from a page an agent made.
struct ArtifactAbout: View {
    @Environment(\.dismiss) private var dismiss

    private struct Row: Identifiable {
        let icon: String
        let title: String
        let text: String
        var id: String { title }
    }

    private static let rows = [
        Row(icon: "globe", title: "No internet", text: "It loads only its own files from its own host. What you type in it stays in the project, kept with it."),
        Row(
            icon: "lock", title: "Away from your session",
            text: "It runs on another host with no cookie and no token: through the app it keeps its own data, and nothing else."),
        Row(icon: "checkmark.shield", title: "Checked before it was kept", text: "Every file was checked for secrets and the run\u{2019}s keys before it was kept."),
        Row(icon: "person.2", title: "Never a sign-in page", text: "The app never fills a password or a passkey in it, whatever it shows.")
    ]

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("Made by an agent")
                .font(.scaled(size: 20, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity)
                .padding(.bottom, 4)
                .accessibilityAddTraits(.isHeader)
            ForEach(Self.rows) { r in
                HStack(alignment: .top, spacing: 14) {
                    Image(systemName: r.icon)
                        .font(.scaled(size: 17, weight: .medium))
                        .foregroundStyle(Theme.text)
                        .frame(width: 24)
                        .accessibilityHidden(true)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(r.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                        Text(r.text).font(.scaled(size: 15)).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true)
                    }
                }
                .accessibilityElement(children: .combine)
            }
            Spacer(minLength: 0)
        }
        .padding(24)
        .presentationDetents([.medium])
        .presentationDragIndicator(.visible)
        .sheetStyle()
        .sheetSize(440, 380)
        #if os(macOS)
            // A Mac sheet has no grabber and no outside to tap: Done and Escape close it.
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Done") { dismiss() }.accessibilityIdentifier("artifact-about-done")
                }
            }
        #endif
        .region("artifact-about")
    }
}
