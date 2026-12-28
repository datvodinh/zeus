import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

/// Your projects, each with the last that was said in it, and the way to the archived ones at the foot.
struct DeskProjects: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        VStack(spacing: 0) {
            SideColumn(title: "Projects", last: model.archived.isEmpty) {
                ForEach(model.projects, id: \.id) { SideProject(project: $0) }
            } buttons: {
                Button {
                    nav.newProject = true
                } label: {
                    Image(systemName: "plus")
                }
                .help("New Project (\u{2318}N)")
                .accessibilityLabel("New Project")
                .accessibilityIdentifier("new-project")
            }
            .animation(.settle, value: model.projects.map(\.id))
            .modifier(DeskSidebarKeys(over: .projects))
            .region("side-projects")
            if !model.archived.isEmpty { archived.padding(.top, 4).padding(.bottom, Kit.pick(8, pad: 8, mac: 10) + SideGround.lift) }
        }
        .ignoresSafeArea(edges: .bottom)
    }

    /// On the line of your own face at the foot of the strip.
    private var archived: some View {
        let open = { nav.select(.archived) }
        return Button(action: open) {
            HStack(spacing: SideList.gap) {
                PlaceIcon(name: "archivebox").foregroundStyle(nav.archived ? Theme.text : Theme.text2).frame(width: SideList.face)
                Text("Archived").words(.body, .medium).foregroundStyle(Theme.text).frame(maxWidth: .infinity, alignment: .leading)
                Text(verbatim: "\(model.archived.count)").words(.sub).monospacedDigit().foregroundStyle(Theme.text3)
            }
            .lineLimit(1)
            .padding(.leading, SideList.lead)
            .padding(.trailing, SideList.trail)
            .frame(height: Kit.pick(50, pad: 50, mac: 40))
        }
        .buttonStyle(SidePress(on: nav.archived, opens: open))
        .padding(.horizontal, Kit.tileEdge)
        .accessibilityAddTraits(nav.archived ? .isSelected : [])
        .accessibilityIdentifier("side-archived")
    }
}

/// With a pointer a row opens as you press it, like in every sidebar on a Mac. A finger there may want to scroll.
struct SidePress: ButtonStyle {
    let on: Bool
    let opens: () -> Void

    func makeBody(configuration: Configuration) -> some View {
        RowPress(radius: SideList.radius, on: on).makeBody(configuration: configuration)
            .onChange(of: configuration.isPressed) { _, down in if down, Kit.pointer { opens() } }
    }
}

private struct SideProject: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project

    var body: some View { SideProjectRow(project: project, on: nav.opened(of: model.projects) == project.id) }
}

private struct SideProjectRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project
    let on: Bool

    var body: some View {
        Button(action: open) {
            HStack(spacing: SideList.gap) {
                Face(project.look, mood: project.mood, size: SideList.face).opacity(project.muted ? 0.55 : 1).readiesPages(of: project)
                VStack(alignment: .leading, spacing: 2) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(project.name)
                            .words(.strong)
                            .foregroundStyle(project.muted ? Theme.text3 : Theme.text)
                            .frame(maxWidth: .infinity, alignment: .leading)
                        Text(verbatim: project.muted ? "Muted" : Fmt.when(project.lastAt)).words(.sub).monospacedDigit().foregroundStyle(Theme.text3).fixedSize()
                    }
                    Text(project.lastWords).words(.sub).foregroundStyle(project.asks || project.unread > 0 ? Theme.text : Theme.text2)
                }
                .lineLimit(1)
            }
            .padding(.leading, SideList.lead)
            .padding(.trailing, SideList.trail)
            .frame(minHeight: SideList.row)
        }
        .buttonStyle(SidePress(on: on, opens: open))
        .animation(.fade, value: project.muted)
        .contextMenu { ProjectMenu(model: model, nav: nav, project: project) }
        .accessibilityLabel(said)
        .accessibilityValue(project.lastWords)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("project-row")
    }

    private func open() { nav.select(.chat(project.id)) }

    private var said: String {
        let state = project.mood == .ask ? ", needs you" : project.mood == .work ? ", working" : ""
        return "\(project.name)\(state)\(project.muted ? ", muted" : "")"
    }
}
