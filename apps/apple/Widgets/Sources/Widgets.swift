import ActivityKit
import Glance
import SwiftUI
import Tokens
import WidgetKit

@main
struct Widgets: WidgetBundle {
    var body: some Widget {
        InboxWidget()
        ThreadsWidget()
        ThreadLiveActivity()
    }
}

struct GlanceEntry: TimelineEntry {
    let date: Date
    let glance: Glance
}

struct GlanceProvider: TimelineProvider {
    func placeholder(in context: Context) -> GlanceEntry { GlanceEntry(date: .now, glance: .placeholder) }

    func getSnapshot(in context: Context, completion: @escaping (GlanceEntry) -> Void) {
        completion(GlanceEntry(date: .now, glance: context.isPreview ? .placeholder : GlanceStore.read() ?? Glance()))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<GlanceEntry>) -> Void) {
        // The app reloads timelines when its fold changes; refresh hourly so a stale snapshot ages out.
        completion(Timeline(entries: [GlanceEntry(date: .now, glance: GlanceStore.read() ?? Glance())], policy: .after(.now.addingTimeInterval(3600))))
    }
}

private func stateWord(_ s: String) -> String {
    ["working": "Working", "needs_you": "Needs you", "review_ready": "Review ready", "done": "Done", "failed": "Failed",
     "paused": "Paused"][s] ?? s
}

/// Small: the Inbox count and the top item. Lock screen: the count (circular) and the top item (rectangular).
struct InboxWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "inbox", provider: GlanceProvider()) { e in
            InboxView(g: e.glance)
                .containerBackground(Tokens.colorSurface, for: .widget)
                .widgetURL(e.glance.top.map { GlanceLink.approval($0.id) } ?? GlanceLink.inbox)
        }
        .configurationDisplayName("Inbox")
        .supportedFamilies([.systemSmall, .accessoryCircular, .accessoryRectangular])
    }
}

struct InboxView: View {
    @Environment(\.widgetFamily) private var family
    let g: Glance

    var body: some View {
        switch family {
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                VStack(spacing: 0) {
                    Text("\(g.inboxCount)").font(.title2.weight(.bold))
                    Image(systemName: "tray").font(.caption2)
                }
            }
        case .accessoryRectangular:
            VStack(alignment: .leading, spacing: 2) {
                Text(g.inboxCount == 0 ? "Inbox" : "Inbox · \(g.inboxCount)").font(.headline)
                if let t = g.top {
                    Text(t.title).lineLimit(1)
                    Text(t.detail).foregroundStyle(.secondary).lineLimit(1)
                } else {
                    Text("Nothing waiting").foregroundStyle(.secondary)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        default:
            VStack(alignment: .leading, spacing: 6) {
                Text("\(g.inboxCount)").font(.system(size: 40, weight: .bold)).foregroundStyle(Tokens.colorText)
                Text("Inbox").font(.subheadline.weight(.semibold)).foregroundStyle(Tokens.colorText2)
                Spacer(minLength: 0)
                if let t = g.top {
                    Text(t.title).font(.footnote.weight(.semibold)).foregroundStyle(Tokens.colorText).lineLimit(2)
                    Text(t.detail).font(.caption).foregroundStyle(Tokens.colorText2).lineLimit(1)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
    }
}

/// Medium: three working threads, each with its last frame, state and latest line.
struct ThreadsWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "threads", provider: GlanceProvider()) { e in
            ThreadsView(g: e.glance).containerBackground(Tokens.colorSurface, for: .widget)
        }
        .configurationDisplayName("Working")
        .supportedFamilies([.systemMedium])
    }
}

struct ThreadsView: View {
    let g: Glance

    var body: some View {
        if g.threads.isEmpty {
            Text("Nothing working").font(.subheadline).foregroundStyle(Tokens.colorText2)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            HStack(spacing: 8) {
                ForEach(g.threads.prefix(3), id: \.id) { t in
                    Link(destination: GlanceLink.thread(t.id)) {
                        VStack(alignment: .leading, spacing: 4) {
                            ZStack {
                                RoundedRectangle(cornerRadius: 8).fill(Tokens.colorSurface2)
                                if let f = t.frame, let u = GlanceStore.frameURL(f), let img = loadImage(u) {
                                    img.resizable().scaledToFill()
                                }
                            }
                            .aspectRatio(16 / 10, contentMode: .fit)
                            .clipShape(RoundedRectangle(cornerRadius: 8))
                            Text(t.title).font(.caption.weight(.semibold)).foregroundStyle(Tokens.colorText).lineLimit(1)
                            Text(stateWord(t.state)).font(.caption2).foregroundStyle(Tokens.colorText2)
                            Text(t.line).font(.caption2).foregroundStyle(Tokens.colorText3).lineLimit(1)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .topLeading)
                }
            }
        }
    }

    private func loadImage(_ u: URL) -> Image? {
        guard let d = try? Data(contentsOf: u), let ui = UIImage(data: d) else { return nil }
        return Image(uiImage: ui)
    }
}

/// A followed thread or one that needs you: Lock Screen and Dynamic Island. Open only; nothing approves here.
struct ThreadLiveActivity: Widget {
    var body: some WidgetConfiguration {
        ActivityConfiguration(for: ThreadActivity.self) { ctx in
            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text(ctx.attributes.title).font(.headline).lineLimit(1)
                    Spacer()
                    Text(progress(ctx.state)).font(.subheadline).foregroundStyle(Tokens.colorText2)
                }
                Text(stateWord(ctx.state.state)).font(.subheadline.weight(.semibold))
                Text(ctx.state.step).font(.subheadline).foregroundStyle(Tokens.colorText2).lineLimit(2)
            }
            .padding(16)
            .foregroundStyle(Tokens.colorText)
            .activityBackgroundTint(Tokens.colorSurface)
            .widgetURL(GlanceLink.thread(ctx.attributes.thread))
        } dynamicIsland: { ctx in
            DynamicIsland {
                DynamicIslandExpandedRegion(.leading) {
                    Text(stateWord(ctx.state.state)).font(.caption.weight(.semibold))
                }
                DynamicIslandExpandedRegion(.trailing) {
                    Text(progress(ctx.state)).font(.caption)
                }
                DynamicIslandExpandedRegion(.center) {
                    Text(ctx.attributes.title).font(.caption.weight(.semibold)).lineLimit(1)
                }
                DynamicIslandExpandedRegion(.bottom) {
                    HStack {
                        Text(ctx.state.step).font(.caption).lineLimit(2)
                        Spacer()
                        Link("Open", destination: GlanceLink.thread(ctx.attributes.thread))
                            .font(.caption.weight(.semibold))
                    }
                }
            } compactLeading: {
                Text(stateWord(ctx.state.state)).font(.caption2.weight(.semibold))
            } compactTrailing: {
                Text(progress(ctx.state)).font(.caption2)
            } minimal: {
                Image(systemName: ctx.state.state == "needs_you" ? "exclamationmark" : "circle.dotted")
            }
            .widgetURL(GlanceLink.thread(ctx.attributes.thread))
        }
    }

    private func progress(_ s: ThreadActivity.ContentState) -> String {
        s.total > 0 ? "\(s.done) of \(s.total)" : ""
    }
}
