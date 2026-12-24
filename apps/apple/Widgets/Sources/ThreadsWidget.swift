import Glance
import SwiftUI
import UIKit
import WidgetKit

struct ThreadsWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "threads", provider: GlanceProvider()) { entry in
            AtWork(threads: entry.glance.threads).containerBackground(Paint.card, for: .widget)
        }
        .configurationDisplayName("At Work")
        .description("What your threads do now.")
        .supportedFamilies([.systemSmall, .systemMedium])
    }
}

private struct AtWork: View {
    @Environment(\.widgetFamily) private var family
    let threads: [Glance.Thread]

    var body: some View {
        if family == .systemSmall {
            let t = threads.first { $0.frame != nil } ?? threads.first
            One(t: t).widgetURL(t.flatMap { GlanceLink.thread($0.id) })
        } else if threads.isEmpty {
            VStack(spacing: 8) {
                GlassFace(look: "", mood: "sleep", size: 64)
                Text("Nothing at work").font(.small).foregroundStyle(Paint.text2)
            }
        } else {
            VStack(alignment: .leading, spacing: 13) { ForEach(threads.prefix(3), id: \.id, content: row) }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }

    @ViewBuilder private func row(_ t: Glance.Thread) -> some View {
        if let link = GlanceLink.thread(t.id) {
            Link(destination: link) {
                HStack(spacing: 11) {
                    GlassFace(look: t.look, mood: t.mood, size: 34)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(verbatim: t.name).font(.subStrong).foregroundStyle(Paint.text)
                        Text(verbatim: t.line).font(.small).foregroundStyle(Paint.text2)
                    }
                    .lineLimit(1)
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
    }
}

private struct One: View {
    let t: Glance.Thread?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let picture {
                Paint.picture
                    .aspectRatio(16 / 10, contentMode: .fit)
                    .overlay { Image(uiImage: picture).resizable().widgetAccentedRenderingMode(.fullColor).scaledToFill().accessibilityHidden(true) }
                    .clipShape(.rect(cornerRadius: 18, style: .continuous))
                    .padding(EdgeInsets(top: -8, leading: -8, bottom: 0, trailing: -8))
            } else {
                GlassFace(look: t?.look ?? "", mood: t?.mood ?? "sleep", size: 46)
            }
            Spacer(minLength: 6)
            Text(verbatim: t?.name ?? "Nothing at work").font(.strong).foregroundStyle(Paint.text).lineLimit(picture == nil ? 2 : 1)
            if let t { Text(verbatim: t.steps.isEmpty ? t.line : t.steps).font(.small).foregroundStyle(Paint.text2).lineLimit(1) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var picture: UIImage? {
        t?.frame.flatMap(GlanceStore.frameURL).flatMap { try? Data(contentsOf: $0) }.flatMap(UIImage.init(data:))
    }
}
