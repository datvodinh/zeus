import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct SheetKey: Identifiable, Hashable {
    let id: String
}

struct RootSheets: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(AppModel.self) private var model

    func body(content: Content) -> some View {
        @Bindable var nav = nav
        content
            .modifier(NewProjectOver())
            .sheet(isPresented: $nav.addMachine) { AddMachineSheet() }
            .sheet(isPresented: $nav.addConnection) { AddConnectionSheet() }
            .sheet(isPresented: $nav.showsKeys) { KeysSheet() }
            .sheet(item: $nav.newSchedule) { draft in
                NewScheduleSheet(project: draft.project) { made in
                    if nav.desk || !draft.project.isEmpty { nav.open(.schedule(made.project, made.id)) }
                }
            }
            .sheet(item: Binding(get: { nav.newThreadFrom.map(SheetKey.init) }, set: { nav.newThreadFrom = $0?.id })) { key in
                NewThreadSheet(from: key.id)
            }
            .overlay { Pip() }
            .onChange(of: model.deleted?.id) { _, id in if let id { nav.forget(id) } }
    }
}

private struct Pip: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let id = nav.pip.flatMap { nav.top(.thread($0)) ? nil : $0 }
        ZStack {
            if let id { PipScreen(id: id).id(id).transition(.scale(scale: 0.8, anchor: .topTrailing).combined(with: .opacity)) }
        }
        .animation(.travel, value: id)
    }
}

private struct NewProjectOver: ViewModifier {
    @Environment(Nav.self) private var nav

    func body(content: Content) -> some View {
        @Bindable var nav = nav
        #if os(iOS)
            if nav.desk {
                content.sheet(isPresented: $nav.newProject) { NewProjectDialog(created: open) }
            } else {
                content.fullScreenCover(isPresented: $nav.newProject) { NewProjectPage(created: open) }
            }
        #else
            content.sheet(isPresented: $nav.newProject) { NewProjectDialog(created: open) }
        #endif
    }

    private func open(_ project: String) {
        nav.newProject = false
        nav.select(.chat(project))
    }
}
