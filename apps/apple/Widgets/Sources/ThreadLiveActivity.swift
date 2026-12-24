import ActivityKit
import AppIntents
import Glance
import SwiftUI
import WidgetKit

struct ThreadLiveActivity: Widget {
    var body: some WidgetConfiguration {
        ActivityConfiguration(for: ThreadActivity.self) { it in
            Note(about: it.attributes, now: it.state)
                .padding(14)
                .activityBackgroundTint(Paint.note)
                .activitySystemActionForegroundColor(Paint.text)
                .widgetURL(link(it.attributes, it.state))
        } dynamicIsland: { it in
            DynamicIsland {
                DynamicIslandExpandedRegion(.bottom) { Note(about: it.attributes, now: it.state, island: true) }
            } compactLeading: {
                GlassFace(look: it.attributes.look, mood: it.state.mood, size: 26).environment(\.colorScheme, .dark)
            } compactTrailing: {
                Text(verbatim: count(it.state)).font(.small.monospacedDigit())
            } minimal: {
                GlassFace(look: it.attributes.look, mood: it.state.mood, size: 24).environment(\.colorScheme, .dark)
            }
            .widgetURL(link(it.attributes, it.state))
        }
    }

    private func link(_ about: ThreadActivity, _ now: ThreadActivity.ContentState) -> URL? {
        now.ask.map { GlanceLink.approval($0.id) } ?? GlanceLink.thread(about.thread)
    }

    private func count(_ now: ThreadActivity.ContentState) -> String {
        now.ask == nil && now.total > 0 ? "\(min(now.done + 1, now.total)) of \(now.total)" : ""
    }
}

private struct Note: View {
    let about: ThreadActivity
    let now: ThreadActivity.ContentState
    var island = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 12) {
                GlassFace(look: about.look, mood: now.mood, size: island ? 46 : 42)
                VStack(alignment: .leading, spacing: 1) {
                    Text(verbatim: now.ask?.words ?? about.name).font(.strong).foregroundStyle(Paint.text)
                    Text(verbatim: now.ask == nil ? now.line : about.project).font(.sub).foregroundStyle(now.failed ? Paint.danger : Paint.text2)
                }
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                if !island, let ask = now.ask {
                    Text(verbatim: ask.at).font(.small.monospacedDigit()).foregroundStyle(Paint.text2).frame(maxHeight: 42, alignment: .top)
                }
            }
            if let ask = now.ask {
                asks(ask)
            } else if now.total > 0 {
                Steps(now: now).padding(.top, 13)
            }
        }
        .modifier(OnIsland(on: island))
    }

    @ViewBuilder private func asks(_ ask: GlanceAsk) -> some View {
        if !ask.command.isEmpty, !island {
            Text(verbatim: ask.command)
                .font(.command)
                .tracking(-0.3)
                .foregroundStyle(Paint.text)
                .lineLimit(1)
                .padding(.horizontal, 14)
                .frame(maxWidth: .infinity, minHeight: 32, alignment: .leading)
                .background(Paint.well, in: .rect(cornerRadius: 13, style: .continuous))
                .padding(.top, 10)
                .privacySensitive()
        }
        HStack(spacing: 8) {
            if ask.yes.isEmpty {
                if let link = GlanceLink.approval(ask.id) { Link(destination: link) { capsule("Open to Answer", main: true) } }
            } else {
                Button(intent: AnswerIntent(ask, allows: false)) { capsule(ask.no, main: false) }
                Button(intent: AnswerIntent(ask, allows: true)) { capsule(ask.yes, main: true) }
            }
        }
        .buttonStyle(.plain)
        .padding(.top, island ? 14 : 8)
    }

    private func capsule(_ words: String, main: Bool) -> some View {
        Text(verbatim: words)
            .font(.subStrong)
            .lineLimit(1)
            .foregroundStyle(main ? Paint.onYou : Paint.text)
            .frame(maxWidth: .infinity, minHeight: 40)
            .background(main ? Paint.you : Paint.fill, in: .capsule)
    }
}

private struct OnIsland: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        if on { content.environment(\.colorScheme, .dark) } else { content }
    }
}

private struct Steps: View {
    let now: ThreadActivity.ContentState

    var body: some View {
        let bars = min(max(now.total, 1), 8)
        let done = now.total > 8 ? now.done * 8 / now.total : now.done
        HStack(spacing: 5) {
            ForEach(0..<bars, id: \.self) { i in
                Capsule().fill(i < done ? Paint.text : i == done && now.failed ? Paint.danger : Paint.fill).frame(height: 5)
            }
        }
        .accessibilityElement()
        .accessibilityLabel("\(now.done) of \(now.total) done")
    }
}
