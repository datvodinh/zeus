import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One slide at 16:9, its words sized to the slide's width so it reads the same in a card and on a wide screen. A
/// slide with only a title is a cover; a chart or a picture beside words takes the right half.
struct SlideCard: View {
    @Environment(Client.self) private var client
    let s: SlideVm
    let a: ArtifactVm

    private var visual: Bool { s.chart != nil || !s.image.isEmpty }
    private var words: Bool { !s.text.isEmpty || !s.points.isEmpty }
    private var cover: Bool { !visual && !words && s.columns.isEmpty }

    var body: some View {
        Color.clear
            .aspectRatio(16 / 9, contentMode: .fit)
            .overlay {
                GeometryReader { g in
                    let u = g.size.width / 100
                    inside(u)
                        .padding(.horizontal, 7 * u)
                        .padding(.vertical, 6.5 * u)
                        .frame(width: g.size.width, height: g.size.height, alignment: .topLeading)
                }
            }
            .foregroundStyle(Theme.text)
            .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.bg))
            .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.sep, lineWidth: 0.5))
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            .accessibilityElement(children: .contain)
    }

    private func inside(_ u: CGFloat) -> some View {
        VStack(alignment: .leading, spacing: 2.4 * u) {
            if !s.eyebrow.isEmpty {
                Text(s.eyebrow).font(.system(size: 3 * u, weight: .semibold)).foregroundStyle(Theme.text2).lineLimit(1)
            }
            if cover { Spacer(minLength: 0) }
            if visual && words {
                HStack(alignment: .top, spacing: 6 * u) {
                    wordsStack(u).frame(maxWidth: .infinity, alignment: .leading).layoutPriority(1.1)
                    picture(u).frame(maxWidth: .infinity, maxHeight: .infinity)
                }
                .frame(maxHeight: .infinity, alignment: .top)
            } else {
                wordsStack(u)
                if visual { picture(u).frame(maxWidth: .infinity, maxHeight: .infinity) }
            }
            if !s.columns.isEmpty { columns(u) }
        }
    }

    private func wordsStack(_ u: CGFloat) -> some View {
        VStack(alignment: .leading, spacing: 2 * u) {
            if !s.title.isEmpty {
                let size = (cover ? 10 : 6) * u
                Text(s.title)
                    .font(.system(size: size, weight: .bold))
                    .tracking(-(cover ? 0.05 : 0.04) * size)
                    .lineLimit(cover ? 3 : 2)
                    .minimumScaleFactor(0.6)
                    .accessibilityAddTraits(.isHeader)
            }
            if !s.subtitle.isEmpty {
                Text(s.subtitle).font(.system(size: 3.6 * u)).foregroundStyle(Theme.text2).lineLimit(3)
            }
            if !s.text.isEmpty {
                Text(s.text).font(.system(size: 3.2 * u)).lineSpacing(0.8 * u).lineLimit(6)
            }
            if !s.points.isEmpty {
                VStack(alignment: .leading, spacing: 1.4 * u) {
                    ForEach(Array(s.points.enumerated()), id: \.offset) { _, p in
                        HStack(alignment: .firstTextBaseline, spacing: 1.6 * u) {
                            Text(verbatim: "\u{2022}").accessibilityHidden(true)
                            Text(p).lineLimit(2)
                        }
                        .font(.system(size: 3.2 * u))
                    }
                }
                .padding(.leading, 1.6 * u)
            }
        }
    }

    @ViewBuilder
    private func picture(_ u: CGFloat) -> some View {
        if let c = s.chart {
            ArtifactChart(c: c, fill: true)
        } else if let url = ArtifactWords.raw(client.base, a.project, a.name, version: a.version, path: s.image) {
            AsyncImage(url: url) { phase in
                if let image = phase.image {
                    image.resizable().scaledToFit().clipShape(RoundedRectangle(cornerRadius: 1.4 * u, style: .continuous))
                } else {
                    Color.clear
                }
            }
            .accessibilityHidden(true)
        }
    }

    private func columns(_ u: CGFloat) -> some View {
        HStack(alignment: .top, spacing: 2.4 * u) {
            ForEach(Array(s.columns.enumerated()), id: \.offset) { _, c in
                VStack(alignment: .leading, spacing: 1 * u) {
                    if !c.title.isEmpty { Text(c.title).font(.system(size: 2.6 * u, weight: .semibold)).foregroundStyle(Theme.text2).lineLimit(1) }
                    if !c.value.isEmpty {
                        Text(c.value).font(.system(size: 6 * u, weight: .bold)).tracking(-0.24 * u).lineLimit(1).minimumScaleFactor(0.5)
                    }
                    if !c.text.isEmpty { Text(c.text).font(.system(size: 2.6 * u)).foregroundStyle(Theme.text2).lineLimit(3) }
                }
                .padding(.horizontal, 2.6 * u)
                .padding(.vertical, 2.4 * u)
                .frame(maxWidth: .infinity, alignment: .topLeading)
                .background(RoundedRectangle(cornerRadius: 1.8 * u, style: .continuous).fill(Theme.bg2))
            }
        }
    }
}
