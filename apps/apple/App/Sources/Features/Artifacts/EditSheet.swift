import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct EditSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let a: ArtifactVm
    let saved: () -> Void
    @State private var text = ""
    @State private var was: String?
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        SheetPage("Edit \(a.title)", size: .tall, width: 760) {
            TextEditor(text: $text)
                .font(Theme.code(Kit.pick(14, pad: 13, mac: 12)))
                .foregroundStyle(Theme.text)
                .tint(Theme.accent)
                .scrollContentBackground(.hidden)
                .disabled(was == nil || busy)
                .autocorrectionDisabled(a.kind != "doc")
                #if os(iOS)
                    .textInputAutocapitalization(a.kind == "doc" ? .sentences : .never)
                #endif
                .padding(10)
                .containerRelativeFrame(.vertical) { height, _ in max(180, height - (err.isEmpty ? 0 : 44)) }
                .background(Theme.fillCard, in: Theme.rounded(Kit.now.radius.inner))
                .accessibilityLabel("\(a.entry) of \(a.title)")
                .accessibilityIdentifier("artifact-edit-text")
            if !err.isEmpty { Text(err).words(.sub).foregroundStyle(Theme.danger).accessibilityIdentifier("artifact-edit-error") }
        } foot: {
            Button("Save as v\(a.version + 1)") { Task { await save() } }
                .buttonStyle(.main.wide)
                .disabled(busy || was == nil || text == was)
                .accessibilityIdentifier("artifact-edit-save")
        }
        .region("artifact-edit")
        .task { await load() }
    }

    private func load() async {
        do {
            let now = try await ArtifactLoad.text(client.base, a)
            text = now
            was = now
        } catch {
            err = ArtifactLoad.words(error)
        }
    }

    private func save() async {
        busy = true
        err = ""
        defer { busy = false }
        let (a, text) = (a, text)
        do {
            _ = try await client.send(
                .artifactEdit(
                    .with {
                        $0.project = a.project
                        $0.name = a.name
                        $0.base = a.version
                        $0.text = text
                    }))
            saved()
            dismiss()
        } catch {
            err = ArtifactLoad.words(error)
        }
    }
}
