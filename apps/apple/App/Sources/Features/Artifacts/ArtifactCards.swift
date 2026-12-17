import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// An artifact under a message or in its thread: the kind's tile, the title, and "Doc · v1". It opens the viewer.
struct ArtifactCard: View {
    @Environment(Nav.self) private var nav
    let project: String
    let ref: ArtifactRefVm

    var body: some View {
        Button {
            nav.open(.artifact(project, ref.name))
        } label: {
            HStack(spacing: 14) {
                Image(systemName: ArtifactWords.icon(ref.kind))
                    .font(.scaled(size: 20, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .frame(width: 54, height: 54)
                    .background(RoundedRectangle(cornerRadius: 15, style: .continuous).fill(Theme.bg3))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(ref.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(ArtifactWords.line(kind: ref.kind, version: ref.version)).font(.scaled(size: 15)).foregroundStyle(Theme.text3)
                }
                Spacer(minLength: 0)
            }
            .padding(.leading, 12)
            .padding(.trailing, 18)
            .padding(.vertical, 12)
            .frame(maxWidth: 440, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
            .contentShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("artifact-card")
    }
}

/// An artifact a thread published, under the thread's row on the Overview.
struct ArtifactChip: View {
    @Environment(Nav.self) private var nav
    let a: ArtifactVm

    var body: some View {
        Button {
            nav.open(.artifact(a.project, a.name))
        } label: {
            HStack(spacing: 8) {
                Image(systemName: ArtifactWords.icon(a.kind)).font(.scaled(size: 15)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                Text(a.title).font(.scaled(size: 17, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: 40)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("artifact-chip")
    }
}
