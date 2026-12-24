import Glance
import SwiftUI
import WidgetKit

struct InboxWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "inbox", provider: GlanceProvider()) { entry in
            Waiting(waiting: entry.glance.waiting, top: entry.glance.top)
                .containerBackground(Paint.card, for: .widget)
                .widgetURL(entry.glance.top.map { GlanceLink.approval($0.id) } ?? GlanceLink.inbox)
        }
        .configurationDisplayName("Inbox")
        .description("What waits for you.")
        .supportedFamilies([.systemSmall, .accessoryCircular, .accessoryRectangular])
    }
}

private struct Waiting: View {
    @Environment(\.widgetFamily) private var family
    let waiting: Int
    let top: Glance.Item?

    var body: some View {
        switch family {
        case .accessoryCircular: circle
        case .accessoryRectangular: lines
        default: card
        }
    }

    private var words: String { top?.words ?? "Nothing needs you" }

    private var card: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(alignment: .top) {
                GlassFace(look: top?.look ?? "", mood: top == nil ? "sleep" : "ask", size: 46)
                Spacer(minLength: 0)
                if waiting > 1 {
                    Text(verbatim: "\(waiting)")
                        .font(.system(size: 12, weight: .bold))
                        .foregroundStyle(Paint.onYou)
                        .padding(.horizontal, 5)
                        .frame(minWidth: 19, minHeight: 19)
                        .background(Paint.you, in: .capsule)
                        .accessibilityLabel("\(waiting) waiting")
                }
            }
            Spacer(minLength: 8)
            Text(verbatim: words).font(.strong).foregroundStyle(Paint.text).lineLimit(2).minimumScaleFactor(0.85)
            if let top { Text(verbatim: top.project).font(.small).foregroundStyle(Paint.text2).lineLimit(1) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var circle: some View {
        ZStack {
            AccessoryWidgetBackground()
            VStack(spacing: 0) {
                Text(verbatim: "\(waiting)").font(.title2.weight(.bold))
                Image(systemName: "tray").font(.caption2).accessibilityLabel("Inbox")
            }
        }
    }

    private var lines: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(verbatim: words).font(.headline).lineLimit(2)
            if let top { Text(verbatim: top.project).foregroundStyle(.secondary).lineLimit(1) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
