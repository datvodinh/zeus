import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// An artifact's versions, newest first: each one's note, the newest marked Latest, when and which thread made it.
/// Picking one shows it.
struct ArtifactVersionList: View {
    @Environment(Client.self) private var client
    let project: String
    let name: String
    let live: Int32
    let shown: Int32
    let pick: (Protocol_V1_ArtifactVersionInfo) -> Void
    @State private var list: [Protocol_V1_ArtifactVersionInfo] = []
    @State private var err = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if !err.isEmpty { Text(err).font(.scaled(size: 15)).foregroundStyle(Theme.danger) }
            Group2 {
                ForEach(Array(list.enumerated()), id: \.element.version) { i, v in
                    if i > 0 { Sep() }
                    Button {
                        pick(v)
                    } label: {
                        row(v)
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("artifact-version-row")
                }
            }
        }
        .task(id: live) { await load() }
    }

    private func row(_ v: Protocol_V1_ArtifactVersionInfo) -> some View {
        HStack(spacing: 12) {
            Text(verbatim: "v\(v.version)").font(Theme.mono(16, .semibold)).foregroundStyle(Theme.text).frame(width: 40, alignment: .leading)
            VStack(alignment: .leading, spacing: 2) {
                Text(v.note.isEmpty ? v.title : v.note).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(2)
                Text(verbatim: [v.version == live ? "Latest" : "", Fmt.mark(v.createdMs), v.threadTitle].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                    .font(.scaled(size: 15))
                    .foregroundStyle(Theme.text3)
                    .lineLimit(1)
            }
            Spacer(minLength: 0)
            if v.version == shown {
                Image(systemName: "checkmark").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text).accessibilityHidden(true)
            }
        }
        .padding(.horizontal, Theme.S.cell)
        .padding(.vertical, 12)
        .frame(minHeight: CGFloat(60).grown)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(v.version == shown ? [.isButton, .isSelected] : .isButton)
    }

    private func load() async {
        err = ""
        do {
            list = try await client.call(
                .artifactVersions(
                    .with {
                        $0.project = project
                        $0.name = name
                    }), { if case .artifactVersions(let x) = $0 { x.versions } else { nil } })
        } catch {
            err = (error as? BrokerError)?.message ?? "Couldn\u{2019}t load the versions."
        }
    }
}

/// The versions as a sheet, on the iPhone.
struct ArtifactVersionsSheet: View {
    @Environment(\.dismiss) private var dismiss
    let project: String
    let name: String
    let live: Int32
    let shown: Int32
    let pick: (Protocol_V1_ArtifactVersionInfo) -> Void

    var body: some View {
        NavigationStack {
            Page(spacing: 22) {
                ArtifactVersionList(project: project, name: name, live: live, shown: shown, pick: pick)
            }
            .navigationTitle("Versions")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }
                    .accessibilityLabel("Close")
                }
            }
        }
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .region("artifact-versions")
    }
}
