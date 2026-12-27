import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct OverviewScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    #if os(macOS)
        @Environment(\.overviews) private var overviews
    #endif

    var body: some View {
        @Bindable var nav = nav
        if let p = model.project(project) {
            lists
                .screen()
                .modifier(OverviewBar(project: p, tab: $nav.overviewTab))
                .region("overview")
                .loads(FileQuery(project: project), and: .newest(project))
                .task(id: project) { await client.watching([Streams.chat(project), Streams.fleet]) }
        } else if model.projectsLoaded {
            Gone(what: .project)
        }
    }

    /// The pane of a Mac keeps the lists of the projects you were in, like the chats.
    @ViewBuilder private var lists: some View {
        #if os(macOS)
            if let overviews {
                KeptPlace(pages: overviews) { MacOverview(id: project, around: $0) }
            } else {
                OverviewLists(project: project)
            }
        #else
            OverviewLists(project: project)
        #endif
    }
}

struct OverviewLists: View {
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        let _ = noted("lists")
        Turning(key: nav.overview(of: project), keys: OverviewTab.allCases) { tab in
            switch tab {
            case .threads: ThreadsList(project: project)
            case .files: FolderList(project: project, folder: "")
            case .schedules: ScheduleList(project: project)
            }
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
            content.modifier(SegmentBar(id: "overview", options: options, selection: $tab) { plus })
        } else {
            content
                .safeAreaBar(edge: .top, spacing: 0) {
                    Segments("overview", place: .top, options: options, selection: $tab)
                        .frame(maxWidth: 480)
                        .padding(.horizontal, 16)
                        .padding(.vertical, 8)
                        .frame(maxWidth: .infinity)
                }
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
                nav.open(.newThread(project.id))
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
