import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct OverviewScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        @Bindable var nav = nav
        if let p = model.project(project) {
            Turning(key: nav.overviewTab, index: OverviewTab.allCases.firstIndex(of: nav.overviewTab) ?? 0) {
                switch nav.overviewTab {
                case .threads: ThreadsList(project: project)
                case .files: FilesList(project: project)
                case .schedules: ScheduleList(project: project)
                }
            }
            .screen()
            .modifier(OverviewBar(project: p, tab: $nav.overviewTab))
            .region("overview")
            .task(id: project) { await client.watching([Streams.chat(project), Streams.fleet]) }
        } else if model.projectsLoaded {
            Gone(what: .project)
        }
    }
}

private struct OverviewBar: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(Nav.self) private var nav
    let project: Project
    @Binding var tab: OverviewTab

    private var options: [(value: OverviewTab, label: String)] { OverviewTab.allCases.map { ($0, $0.rawValue) } }

    func body(content: Content) -> some View {
        if place == .pane {
            content.modifier(SegmentBar(id: "overview", options: options, selection: Binding(get: { tab }, set: { HitLogs.say("tab \($0)"); tab = $0 })) { plus })
        } else {
            content
                .lowBar { Segments("overview", place: .low, options: options, selection: $tab).frame(maxWidth: 480) }
                .bar(BarName(name: project.name, look: project.look, label: "\(project.name), settings", project: project.id)) {
                } buttons: {
                    plus
                }
        }
    }

    @ViewBuilder private var plus: some View {
        switch tab {
        case .threads:
            Button {
                HitLogs.say("plus pressed")
                nav.open(.newThread(project.id))
                HitLogs.say("pages \(nav.current.map { "\($0)".prefix(24) })")
            } label: {
                Image(systemName: "plus")
            }
            .accessibilityLabel("New thread")
            .accessibilityIdentifier("new-thread")
        case .files: AddFile(project: project.id)
        case .schedules:
            Button {
                nav.newSchedule = ScheduleDraftIn(project: project.id)
            } label: {
                Image(systemName: "plus")
            }
            .accessibilityLabel("New Schedule")
            .accessibilityIdentifier("new-schedule")
        }
    }
}
