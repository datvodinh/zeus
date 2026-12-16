import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A part a comment pins to: its anchor, and what the composer and the thread call it ("Slide 2 · +18%").
struct ArtifactAnchor: Equatable, Identifiable {
    let anchor: String
    let label: String
    var id: String { anchor }
}

/// What the viewer adds to a body's parts: comment mode's pick, each part's pin, and on the desk the composer or a
/// part's comments, under the part.
struct ArtifactMarks {
    var picking = false
    var pick: (ArtifactAnchor) -> Void = { _ in }
    var pins: [String: CommentPinVm] = [:]
    var busy: Set<String> = []
    var openPin: (String) -> Void = { _ in }
    var inline: (anchor: String, view: AnyView)?
    /// The ground a pin's ring cuts it out of: gray beside a slide, white on a card.
    var ring = Theme.bg2

    /// What opens under a part that is one of `anchors`.
    func under(_ anchors: [String]) -> AnyView? {
        guard let inline, anchors.contains(inline.anchor) else { return nil }
        return inline.view
    }

    /// The same marks for the parts of a white card.
    func onCard() -> Self {
        var m = self
        m.ring = Theme.bg
        return m
    }

    @MainActor @ViewBuilder
    func pin(_ anchor: String) -> some View {
        if let p = pins[anchor] {
            ArtifactPin(count: Int(p.count), done: p.done, busy: busy.contains(anchor), ring: ring) { openPin(anchor) }
        }
    }
}

/// A typed kind or a doc, drawn by the app from the core's view of the entry, on gray with its parts in white, with
/// comment mode and pins on its parts.
struct ArtifactKindBody: View {
    @Environment(Client.self) private var client
    let b: ArtifactBodyVm
    let a: ArtifactVm
    let marks: ArtifactMarks
    var wide = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                switch b.kind {
                case "deck": deck
                case "media": media
                case "doc": doc
                case "chart": chart
                default: whole
                }
            }
            .frame(maxWidth: wide ? 860 : 720)
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 12)
            .padding(.bottom, 120)
            .frame(maxWidth: .infinity)
        }
        .region("artifact-\(b.kind)")
    }

    @ViewBuilder private var deck: some View {
        ArtifactWhole(kind: b.kind, marks: marks)
        ForEach(Array(b.slides.enumerated()), id: \.element.anchor) { i, s in
            ArtifactPart(at: ArtifactAnchor(anchor: s.anchor, label: s.label), marks: marks, line: "\(i + 1) \u{00B7} \(s.title.isEmpty ? s.id : s.title)") {
                SlideCard(s: s, a: a)
            }
        }
    }

    @ViewBuilder private var media: some View {
        ArtifactHead(b: b)
        ArtifactWhole(kind: b.kind, marks: marks)
        ForEach(b.items, id: \.anchor) { it in
            ArtifactPart(at: ArtifactAnchor(anchor: it.anchor, label: it.label), marks: marks) {
                ArtifactMediaItem(item: it, a: a)
            }
        }
    }

    private var doc: some View {
        let intro = b.sections.first?.anchor.isEmpty ?? false
        let m = marks.onCard()
        return VStack(alignment: .leading, spacing: 4) {
            if !intro { ArtifactWhole(kind: b.kind, marks: m).padding(.bottom, 8) }
            ForEach(b.sections, id: \.anchor) { s in
                ArtifactPart(at: ArtifactAnchor(anchor: s.anchor, label: s.anchor.isEmpty ? a.title : s.label), marks: m) {
                    MarkdownStack(blocks: MarkdownBlocks.parse(s.markdown, images: true), project: nil, size: 17, pictures: ArtifactLoad.pictures(client.base, a))
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
        .padding(EdgeInsets(top: 22, leading: 20, bottom: 26, trailing: 20))
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.bg))
    }

    private var chart: some View {
        ArtifactPart(at: ArtifactAnchor(anchor: "", label: a.title), marks: marks.onCard(), card: true) {
            VStack(alignment: .leading, spacing: 0) {
                ArtifactHead(b: b)
                if let c = b.chart { ArtifactChart(c: c) }
            }
        }
    }

    /// A table or a diagram: its rows or boxes each take a comment, and the whole takes one on the card's corner.
    private var whole: some View {
        let parts = (b.table?.rows.map(\.anchor) ?? []) + (b.diagram?.nodes.map(\.anchor) ?? [])
        let m = marks.onCard()
        return VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 0) {
                ArtifactHead(b: b)
                if let t = b.table { ArtifactTable(t: t, marks: m) }
                if let d = b.diagram { ArtifactDiagram(d: d, marks: m) }
            }
            .padding(EdgeInsets(top: 18, leading: 16, bottom: 16, trailing: 16))
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.bg))
            .overlay(alignment: .topTrailing) { m.pin("").offset(x: 7, y: -9) }
            if let under = marks.under([""] + parts) { under }
        }
    }
}

/// A part commented on as one: a slide, a section, an item, or a whole chart. In comment mode it is a button that
/// picks it; its pin sits on its corner.
struct ArtifactPart<Content: View>: View {
    let at: ArtifactAnchor
    let marks: ArtifactMarks
    var line = ""
    var card = false
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 7) {
            content
                .padding(card ? EdgeInsets(top: 18, leading: 16, bottom: 16, trailing: 16) : EdgeInsets())
                .background {
                    if card { RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.bg) }
                }
                .overlay {
                    if marks.picking { ArtifactPickTarget(at: at, pick: marks.pick) }
                }
                .overlay(alignment: .topTrailing) { marks.pin(at.anchor).offset(x: 7, y: -9) }
            if !line.isEmpty {
                Text(line).font(.scaled(size: 15)).foregroundStyle(Theme.text3).padding(.leading, 4)
            }
            if let under = marks.under([at.anchor]) { under.padding(.top, 3) }
        }
    }
}

/// Comment mode's target over a part: a dashed outline, and a button VoiceOver reads as "Comment on Slide 2 · +18%".
struct ArtifactPickTarget: View {
    let at: ArtifactAnchor
    let pick: (ArtifactAnchor) -> Void
    var radius: CGFloat = 17
    var inset: CGFloat = -5

    var body: some View {
        Button {
            pick(at)
        } label: {
            RoundedRectangle(cornerRadius: radius, style: .continuous)
                .strokeBorder(Theme.text4, style: StrokeStyle(lineWidth: 2, dash: [6, 5]))
                .padding(inset)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Comment on \(at.label)")
        .accessibilityIdentifier("artifact-pick")
    }
}

/// The whole artifact's pin, over parts that each take their own.
struct ArtifactWhole: View {
    let kind: String
    let marks: ArtifactMarks

    var body: some View {
        if marks.pins[""] != nil {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 10) {
                    Text("On the whole \(ArtifactWords.kind(kind).lowercased())").font(.scaled(size: 15)).foregroundStyle(Theme.text2)
                    Spacer(minLength: 0)
                    marks.pin("")
                }
                .padding(.leading, 14)
                .padding(.trailing, 6)
                .frame(minHeight: 40)
                .background(Capsule().fill(Theme.bg))
                if let under = marks.under([""]) { under }
            }
        }
    }
}

/// A kind's own title and caption, over what it draws.
struct ArtifactHead: View {
    let b: ArtifactBodyVm

    var body: some View {
        if !b.title.isEmpty || !b.caption.isEmpty {
            VStack(alignment: .leading, spacing: 4) {
                if !b.title.isEmpty {
                    Text(b.title).font(.scaled(size: 22, weight: .bold)).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader)
                }
                if !b.caption.isEmpty { Text(b.caption).font(.scaled(size: 15)).foregroundStyle(Theme.text2) }
            }
            .padding(.horizontal, 2)
            .padding(.bottom, 12)
        }
    }
}
