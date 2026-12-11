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

/// The widgets' colors: the app's tokens in the system's mode (a widget cannot follow the app's own mode) and the
/// accent chosen in Account > Appearance, read from the App Group (design system 57).
private enum Look {
    static let surface = Color(light: Tokens.nativeLightBg2, dark: Tokens.nativeColorBg2)
    static let raised = Color(light: Tokens.nativeLightBg3, dark: Tokens.nativeColorBg3)
    static let text = Color(light: Tokens.nativeLightText, dark: Tokens.nativeColorText)
    static let text2 = Color(light: Tokens.nativeLightText2, dark: Tokens.nativeColorText2)
    static let text3 = Color(light: Tokens.nativeLightText3, dark: Tokens.nativeColorText3)
    static let text4 = Color(light: Tokens.nativeLightText4, dark: Tokens.nativeColorText4)
    static let danger = Color(light: Tokens.nativeLightDanger, dark: Tokens.nativeColorDanger)
    static var accent: Color { AppearanceStore.accent.fill }
    static let onAccent = AccentChoice.onFill
    /// Behind a Live Activity that does not need you, over the Lock Screen.
    static let scrim = Color(light: Tokens.nativeLightBg2.opacity(0.6), dark: Tokens.nativeColorShadow.opacity(0.45))
    /// The Dynamic Island is black in both modes.
    static let islandText = Tokens.nativeColorText
    static let islandText2 = Tokens.nativeColorText2
    static let islandText4 = Tokens.nativeColorText4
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
    [
        "working": "Working", "needs_you": "Needs you", "review_ready": "Review ready", "done": "Done", "failed": "Failed",
        "paused": "Paused"
    ][s] ?? s
}

/// Small: the Inbox count and the top item. Lock screen: the count (circular) and the top item (rectangular).
struct InboxWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "inbox", provider: GlanceProvider()) { e in
            InboxView(g: e.glance)
                .containerBackground(Look.surface, for: .widget)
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
                    Image(systemName: "tray").font(.caption2).accessibilityLabel("Inbox")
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
                Text("\(g.inboxCount)").font(.system(size: 40, weight: .bold)).foregroundStyle(Look.text)
                Text("Inbox").font(.subheadline.weight(.semibold)).foregroundStyle(Look.text2)
                Spacer(minLength: 0)
                if let t = g.top {
                    Text(t.title).font(.footnote.weight(.semibold)).foregroundStyle(Look.text).lineLimit(2)
                    Text(t.detail).font(.caption).foregroundStyle(Look.text2).lineLimit(1)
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
            ThreadsView(g: e.glance).containerBackground(Look.surface, for: .widget)
        }
        .configurationDisplayName("Working")
        .supportedFamilies([.systemMedium])
    }
}

struct ThreadsView: View {
    let g: Glance

    var body: some View {
        if g.threads.isEmpty {
            Text("Nothing working").font(.subheadline).foregroundStyle(Look.text2)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            HStack(spacing: 8) {
                ForEach(g.threads.prefix(3), id: \.id) { t in
                    Link(destination: GlanceLink.thread(t.id)) {
                        VStack(alignment: .leading, spacing: 4) {
                            ZStack {
                                RoundedRectangle(cornerRadius: 8).fill(Look.raised)
                                if let f = t.frame, let u = GlanceStore.frameURL(f), let img = loadImage(u) {
                                    img.resizable().scaledToFill().accessibilityHidden(true)
                                }
                            }
                            .aspectRatio(16 / 10, contentMode: .fit)
                            .clipShape(RoundedRectangle(cornerRadius: 8))
                            Text(t.title).font(.caption.weight(.semibold)).foregroundStyle(Look.text).lineLimit(1)
                            Text(stateWord(t.state)).font(.caption2).foregroundStyle(Look.text2)
                            Text(t.line).font(.caption2).foregroundStyle(Look.text3).lineLimit(1)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .topLeading)
                }
            }
        }
    }

    private func loadImage(_ u: URL) -> Image? {
        guard let d = try? Data(contentsOf: u), let ui = UIImage(data: d) else { return nil }
        // swiftlint:disable:next accessibility_label_for_image - hidden where it is drawn: the thread's title is beside it
        return Image(uiImage: ui)
    }
}

/// A followed thread or one that needs you: Lock Screen and Dynamic Island. Open only; nothing approves here.
struct ThreadLiveActivity: Widget {
    var body: some WidgetConfiguration {
        ActivityConfiguration(for: ThreadActivity.self) { ctx in
            let needs = ctx.state.state == "needs_you"
            HStack(spacing: 12) {
                if needs { Image("mochi-ask").resizable().scaledToFit().frame(width: 44, height: 44) }
                VStack(alignment: .leading, spacing: 6) {
                    HStack(alignment: .firstTextBaseline) {
                        Text(ctx.attributes.title).font(.system(size: 15, weight: .semibold)).lineLimit(1)
                        Spacer()
                        if !needs { Text(count(ctx.state)).font(.system(size: 13).monospacedDigit()).foregroundStyle(Look.text2) }
                    }
                    Text(needs ? "\(ctx.state.line.isEmpty ? ctx.state.step : ctx.state.line) needs you" : ctx.state.step)
                        .font(.system(size: 13))
                        .foregroundStyle(needs ? Look.onAccent.opacity(0.85) : Look.text2)
                        .lineLimit(1)
                    if !needs, ctx.state.total > 0 { Segments(state: ctx.state).padding(.top, 4) }
                }
            }
            .padding(16)
            .foregroundStyle(needs ? Look.onAccent : Look.text)
            .activityBackgroundTint(needs ? Look.accent : Look.scrim)
            .activitySystemActionForegroundColor(needs ? Look.onAccent : Look.text)
            .widgetURL(GlanceLink.thread(ctx.attributes.thread))
        } dynamicIsland: { ctx in
            DynamicIsland {
                DynamicIslandExpandedRegion(.leading) {
                    if ctx.state.state == "needs_you" {
                        Image("mochi-ask").resizable().scaledToFit().frame(width: 44, height: 44)
                    } else {
                        Arc(needs: false).frame(width: 22, height: 22).padding(.leading, 4)
                    }
                }
                DynamicIslandExpandedRegion(.trailing) {
                    Text(count(ctx.state)).font(.system(size: 13).monospacedDigit()).foregroundStyle(Look.islandText2)
                }
                DynamicIslandExpandedRegion(.center) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(ctx.attributes.title).font(.system(size: 15, weight: .semibold)).lineLimit(1)
                        Text(ctx.state.step).font(.system(size: 13)).foregroundStyle(Look.islandText2).lineLimit(1)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            } compactLeading: {
                if ctx.state.state == "needs_you" {
                    Image("mochi-head").resizable().scaledToFit().frame(width: 24, height: 24)
                } else {
                    Arc(needs: false).frame(width: 14, height: 14)
                }
            } compactTrailing: {
                Text(count(ctx.state)).font(.system(size: 13).monospacedDigit())
            } minimal: {
                if ctx.state.state == "needs_you" {
                    Image("mochi-head").resizable().scaledToFit().frame(width: 24, height: 24)
                } else {
                    Arc(needs: false).frame(width: 14, height: 14)
                }
            }
            .widgetURL(GlanceLink.thread(ctx.attributes.thread))
        }
    }

    private func count(_ s: ThreadActivity.ContentState) -> String {
        s.total > 0 ? "\(min(s.done + 1, s.total))/\(s.total)" : ""
    }
}

/// The spinner as a still arc (widgets do not animate), or a dot when the thread needs you. Only in the Dynamic
/// Island, which is black in both modes.
private struct Arc: View {
    let needs: Bool

    var body: some View {
        if needs {
            Circle().fill(Look.islandText).padding(3)
        } else {
            ZStack {
                Circle().stroke(Look.islandText4, lineWidth: 1.7)
                Circle().trim(from: 0, to: 0.25).stroke(Look.islandText, style: StrokeStyle(lineWidth: 1.7, lineCap: .round))
                    .rotationEffect(.degrees(-90))
            }
        }
    }
}

/// Up to eight 4 pt bars: done steps gray, the current one in text color, a failed one red, the rest faint.
private struct Segments: View {
    let state: ThreadActivity.ContentState

    var body: some View {
        let n = min(max(state.total, 1), 8)
        let done = state.total > 8 ? state.done * 8 / state.total : state.done
        HStack(spacing: 3) {
            ForEach(0..<n, id: \.self) { i in
                Capsule()
                    .fill(
                        i < done
                            ? Look.text2
                            : i == done ? (state.state == "failed" ? Look.danger : Look.text) : Look.text4
                    )
                    .frame(height: 4)
            }
        }
    }
}
