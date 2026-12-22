import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// How a thread started (design system 67), the first row of its page: a line saying who started it and when, your
/// own messages word for word with their files, then the brief its agent got, folded when it is long (`BriefText`).
/// A thread you started yourself shows only your words: they are the brief.
struct ThreadStart: View {
    let id: String
    let by: String
    let title: String
    let ts: Int64
    let from: [StartedFromVm]
    let briefLabel: String
    let brief: String
    let project: String

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Theme.timed(StartLine.words(title: title, by: by, when: Fmt.mark(ts)), 13)
                .font(.small(13, weight: .medium))
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
                .frame(maxWidth: .infinity)
                .frame(minHeight: 18)
                .accessibilityIdentifier("thread-start-line")
            ForEach(Array(from.enumerated()), id: \.offset) { _, m in
                VStack(alignment: .trailing, spacing: 6) {
                    if !m.files.isEmpty { SentFiles(project: project, files: m.files) }
                    if !m.text.isEmpty { YouBubble(text: m.text) }
                }
                .frame(maxWidth: .infinity, alignment: .trailing)
            }
            if !brief.isEmpty {
                Group {
                    if Voices.on {
                        ToldBubble(id: id, text: brief, project: project, by: by == "coordinator" ? "Coordinator" : briefLabel, more: "brief-more")
                    } else {
                        // The coordinator's brief says who, as its messages do; a schedule's task has a plain label.
                        GrayBubble(label: by == "coordinator" ? "" : briefLabel) {
                            if by == "coordinator" { CoordinatorLabel(project: project, name: briefLabel) }
                        } content: {
                            BriefText(id: id, text: brief, project: project)
                        }
                    }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("thread-brief")
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("thread-start")
    }
}
