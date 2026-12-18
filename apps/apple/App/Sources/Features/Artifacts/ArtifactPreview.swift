import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One artifact as a live preview (docs/product/artifacts.md, The Overview): its first page on paper in a gray tile,
/// then a dot when it changed since you opened it, the title, and "Doc · v3 · 15:18". It opens the viewer.
struct ArtifactPreview: View {
    @Environment(Nav.self) private var nav
    let a: ArtifactVm
    /// The tile's height and the paper's margin in it: smaller in See all's two columns.
    var tile: CGFloat = 158
    var margin: CGFloat = 18

    var body: some View {
        let unseen = ArtifactsSeen.shared.unseen(a)
        let label = unseen ? "Open \(a.title), updated" : "Open \(a.title)"
        Button {
            nav.open(.artifact(a.project, a.name))
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                ArtifactThumb(a: a, margin: margin).frame(height: tile)
                HStack(alignment: .top, spacing: 6) {
                    if unseen {
                        Circle().fill(Theme.text).frame(width: 8, height: 8).padding(.top, 8)
                    }
                    VStack(alignment: .leading, spacing: 1) {
                        Text(a.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                        Text(ArtifactWords.line(kind: a.kind, version: a.version, ms: a.updatedMs))
                            .font(.scaled(size: 15))
                            .foregroundStyle(Theme.text3)
                            .lineLimit(1)
                    }
                }
                .padding(.horizontal, 4)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(label)
        .accessibilityAddTraits(.isButton)
        .accessibilityAction { nav.open(.artifact(a.project, a.name)) }
        .accessibilityIdentifier("artifact-preview")
    }
}

/// An artifact's first page on paper, laid out 360 wide and scaled into the tile: a doc's opening lines drawn by the
/// app, or a page running in a web view that nothing can touch.
struct ArtifactThumb: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    let margin: CGFloat

    var body: some View {
        GeometryReader { g in
            let w = max(1, g.size.width - margin * 2)
            let k = w / 360
            // The paper runs past the tile's foot, which cuts it straight.
            let h = g.size.height - margin + 12
            paper(w: w, h: h, k: k)
                .frame(width: w, height: h, alignment: .topLeading)
                .background(Theme.bg)
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .shadow(color: Theme.shadow.opacity(0.18), radius: 5, y: 3)
                .offset(x: margin, y: margin)
        }
        .background(Theme.bg2)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }

    @ViewBuilder
    private func paper(w: CGFloat, h: CGFloat, k: CGFloat) -> some View {
        if a.kind == "html" {
            ArtifactPageThumb(a: a, zoom: k)
        } else {
            MarkdownStack(blocks: MarkdownBlocks.parse(a.excerpt, images: true), project: nil, size: 17, pictures: ArtifactLoad.pictures(client.base, a))
                .padding(18)
                .frame(width: 360, height: h / k, alignment: .topLeading)
                .scaleEffect(k, anchor: .topLeading)
                .frame(width: w, height: h, alignment: .topLeading)
        }
    }
}

/// A page's live preview: its newest version, drawn at the tile's zoom.
private struct ArtifactPageThumb: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    let zoom: CGFloat
    @State private var url: URL?

    var body: some View {
        Group {
            if let url {
                ArtifactWeb(
                    url: url, zoom: zoom, preview: true,
                    rows: ArtifactRowsLink(client: client, project: a.project, name: a.name, writes: false, rowsMs: a.rowsMs)
                )
                .id(url)
            } else {
                Theme.bg
            }
        }
        .task(id: a.version) { url = try? await ArtifactLoad.page(client.base, a) }
    }
}
