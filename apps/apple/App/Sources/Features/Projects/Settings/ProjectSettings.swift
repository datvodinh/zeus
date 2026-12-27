import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ProjectSettingsPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var edits = ProjectEdits()
    @State private var dressing = false
    @State private var choosing = false

    var body: some View {
        if let p = model.project(project) {
            Page {
                ProjectMain(project: p, edits: edits) { part in
                    switch part {
                    case .main: break
                    case .look: dressing = true
                    case .code: choosing = true
                    case .machines: nav.open(.projectMachines(project))
                    case .runsOn: nav.open(.runsOn(project))
                    }
                } leave: {
                    nav.projectsPath = []
                }
            }
            .scrollDismissesKeyboard(.interactively)
            .inlineTitle()
            .region("project-settings")
            .sheet(isPresented: $dressing) {
                LookSheet(look: Binding(get: { edits.look(p) }, set: { edits.wear(p, $0, model: model) }))
            }
            .sheet(isPresented: $choosing) { RepositorySheet(project: p) }
            .task(id: "fleet") { await client.watching([Streams.fleet]) }
        } else {
            Gone(what: .project)
        }
    }
}

struct ProjectMachinesPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @State private var edits = ProjectEdits()

    var body: some View {
        if let p = model.project(project) {
            Page { RunsOn(project: p.id, edits: edits) }
                .titled("Machines")
                .region("project-machine-list")
                .task(id: "fleet") { await client.watching([Streams.fleet]) }
        } else {
            Gone(what: .project)
        }
    }
}

struct RunsOnPage: View {
    @Environment(AppModel.self) private var model
    let project: String
    @State private var edits = ProjectEdits()

    var body: some View {
        if model.project(project) != nil {
            Page { RunsOn(project: project, edits: edits) }.titled("Machines").region("coordinator-page")
        } else {
            Gone(what: .project)
        }
    }
}

struct ProjectSettingsPopover: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var part: ProjectPart
    @State private var edits = ProjectEdits()
    @State private var choice = RepositoryChoice()
    @State private var high: CGFloat = 0
    @State private var low: CGFloat = 0

    init(_ popover: ProjectPopover) {
        project = popover.project
        _part = State(initialValue: popover.part)
    }

    var body: some View {
        if let p = model.project(project) {
            ScrollView {
                VStack(spacing: Kit.now.gap) {
                    if part != .main { head }
                    switch part {
                    case .main: ProjectMain(project: p, edits: edits, open: go) { nav.projectSettings = nil }
                    case .look:
                        LookPicker(look: Binding(get: { edits.look(p) }, set: { edits.wear(p, $0, model: model) }), place: .popover)
                    case .code: RepositoryChoices(project: p, choice: choice)
                    case .machines, .runsOn: RunsOn(project: project, edits: edits)
                    }
                }
                .id(part)
                .transition(.part(deeper: part != .main))
                .padding(EdgeInsets(top: Kit.pointer ? 16 : 20, leading: 12, bottom: 12, trailing: 12))
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    high = $0
                }
            }
            .scrollBounceBehavior(.basedOnSize)
            .scrollIndicators(.never)
            .lower {
                if part == .code {
                    ChooseButton(project: p, choice: choice) { go(.main) }
                        .padding(EdgeInsets(top: 0, leading: 12, bottom: 12, trailing: 12))
                        .onGeometryChange(for: CGFloat.self) {
                            $0.size.height
                        } action: {
                            low = $0
                        }
                }
            }
            .frame(width: Kit.pick(340, pad: 380, mac: 340), height: min(max(high + (part == .code ? low : 0), 120), 640))
            .environment(\.ground, .sheet)
            .presentationBackground(Theme.sheet)
            .region("project-settings")
            .task(id: "fleet") { await client.watching([Streams.fleet]) }
        }
    }

    private var head: some View {
        HStack(spacing: 6) {
            RoundButton("chevron.left", label: "Back") { go(.main) }.accessibilityIdentifier("settings-back")
            Text(title).words(.strong).foregroundStyle(Theme.text)
            Spacer(minLength: 0)
        }
    }

    private var title: String {
        switch part {
        case .main: ""
        case .look: "Look"
        case .code: "Choose a Repository"
        case .machines: "Machines"
        case .runsOn: "Machines"
        }
    }

    private func go(_ to: ProjectPart) { withAnimation(.travel) { part = to } }
}
