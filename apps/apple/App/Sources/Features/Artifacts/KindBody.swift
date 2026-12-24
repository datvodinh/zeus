import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct KindBody: View {
    @Environment(Client.self) private var client
    let b: ArtifactBodyVm
    let a: ArtifactVm
    let parts: Parts
    let boxes: Parts

    var body: some View {
        LazyVStack(alignment: .leading, spacing: b.kind == "doc" ? 12 : 18) {
            switch b.kind {
            case "deck": deck
            case "media":
                head
                ForEach(b.items, id: \.anchor) { item in
                    Part(parts: parts, anchor: item.anchor, label: item.label, shift: corner) { ArtifactMediaItem(item: item, a: a) }
                }
            case "doc":
                ForEach(b.sections, id: \.anchor) { s in
                    Part(parts: parts, anchor: s.anchor, label: s.label, shift: CGSize(width: 8, height: -2)) {
                        MarkdownText(s.markdown, pictures: ArtifactLoad.pictures(client.base, a))
                            .environment(\.reading, .document)
                            .environment(\.ink, Theme.text2)
                    }
                }
            default:
                head
                figure
            }
        }
        .frame(maxWidth: 860)
        .frame(maxWidth: .infinity)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("artifact-\(b.kind)")
    }

    private var corner: CGSize { CGSize(width: -8, height: 8) }
    private var head: some View { DocTitle(b.title.isEmpty ? a.title : b.title, sub: b.caption) }

    private var deck: some View {
        ForEach(Array(b.slides.enumerated()), id: \.element.anchor) { n, s in
            Part(parts: parts, anchor: s.anchor, label: s.label, shift: corner) {
                VStack(alignment: .leading, spacing: 8) {
                    SlideCard(s: s, a: a)
                    Text("\(n + 1). \(s.title.isEmpty ? s.id : s.title)").words(.sub).foregroundStyle(Theme.text3).lineLimit(1).padding(.horizontal, 4)
                }
            }
        }
    }

    private var figure: some View {
        VStack(spacing: 0) {
            if let chart = b.chart { ArtifactChart(c: chart) }
            if let table = b.table { ArtifactTable(t: table, parts: parts) }
            if let diagram = b.diagram { ArtifactDiagram(d: diagram, parts: boxes) }
        }
        .padding(.horizontal, b.table == nil ? Kit.pick(16, pad: 14, mac: 14) : Kit.pick(18, pad: 14, mac: 14))
        .padding(.vertical, b.table == nil ? Kit.pick(16, pad: 14, mac: 14) : 2)
        .card()
    }
}
