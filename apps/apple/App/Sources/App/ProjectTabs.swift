import ClientKit
import DesignSystem
import SwiftUI

/// A project's own pages on the Mac and iPad: Chat · Threads · Schedules · Library, a segmented control centered in
/// the toolbar. The window title is the project's name. iPhone keeps its own navigation.
enum ProjectPage: String, CaseIterable, Identifiable {
    case chat = "Chat"
    case threads = "Threads"
    case schedules = "Schedules"
    case library = "Library"

    var id: String { rawValue }

    func route(_ project: String) -> Route {
        switch self {
        case .chat: .chat(project)
        case .threads: .threads(project)
        case .schedules: .schedules(project)
        case .library: .library(project)
        }
    }
}

private struct ProjectTabs: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: String
    let page: ProjectPage
    let fallback: String

    func body(content: Content) -> some View {
        if Theme.mac || !nav.compact {
            content
                .navigationTitle(model.project(project)?.name ?? "")
                .toolbar {
                    ToolbarItem(placement: .principal) {
                        Picker("Page", selection: Binding(get: { page }, set: { nav.select($0.route(project)) })) {
                            ForEach(ProjectPage.allCases) { Text($0.rawValue).tag($0) }
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                        .fixedSize()
                        .accessibilityIdentifier("project-tabs")
                    }
                }
        } else {
            content.navigationTitle(fallback)
        }
    }
}

extension View {
    /// The project's pages as toolbar tabs on the Mac and iPad; `title` is the iPhone title.
    func projectTabs(_ project: String, _ page: ProjectPage, title: String) -> some View {
        modifier(ProjectTabs(project: project, page: page, fallback: title))
    }
}
