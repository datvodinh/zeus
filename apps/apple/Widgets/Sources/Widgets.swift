import SwiftUI
import WidgetKit

// Live Activities and widgets land with the Apple phase.
@main
struct Widgets: WidgetBundle {
    var body: some Widget {
        EmptyWidget()
    }
}

struct EmptyWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "empty", provider: EmptyProvider()) { _ in EmptyView() }
    }
}

struct EmptyEntry: TimelineEntry { let date: Date }

struct EmptyProvider: TimelineProvider {
    func placeholder(in context: Context) -> EmptyEntry { EmptyEntry(date: .now) }
    func getSnapshot(in context: Context, completion: @escaping (EmptyEntry) -> Void) { completion(EmptyEntry(date: .now)) }
    func getTimeline(in context: Context, completion: @escaping (Timeline<EmptyEntry>) -> Void) {
        completion(Timeline(entries: [EmptyEntry(date: .now)], policy: .never))
    }
}
