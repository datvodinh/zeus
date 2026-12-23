import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct NewProjectPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let created: (String) -> Void
    @State private var draft = ProjectDraft()
    @State private var coding = false
    @State private var dressing = false
    @State private var adding = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 16) {
                    Button {
                        dressing = true
                    } label: {
                        Face(draft.look, mood: .hello, size: 132, seat: .whole)
                    }
                    .buttonStyle(.press)
                    .accessibilityLabel("Look")
                    .accessibilityIdentifier("project-look")
                    NewProjectName(draft: draft, create: create)
                }
                .padding(.horizontal, 24)
            }
            .scrollBounceBehavior(.basedOnSize)
            .safeAreaInset(edge: .bottom, spacing: 0) {
                VStack(spacing: Kit.now.gap) {
                    NewProjectRows(draft: draft, code: { coding = true }, add: { adding = true })
                    Button(draft.busy ? "Starting" : "Start Project", action: create)
                        .buttonStyle(.main.wide)
                        .disabled(!draft.ready(client.fleet().machines))
                        .padding(.top, 8)
                        .accessibilityIdentifier("create-project")
                }
                .padding(.horizontal, 16)
                .padding(.bottom, 12)
            }
            .screen()
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }
                    .accessibilityLabel("Close")
                    .accessibilityIdentifier("new-project-close")
                }
            }
        }
        .modifier(NewProjectTasks(draft: draft))
        .sheet(isPresented: $coding) {
            SheetPage("Code", size: .tall) {
                RepositoryList(reach: draft.reach, repo: draft.repo, fresh: picked) {
                    draft.take($0)
                    coding = false
                }
            }
            .region("code-sheet")
        }
        .sheet(isPresented: $dressing) { LookSheet(look: $draft.look) }
        .sheet(isPresented: $adding) { AddMachineSheet() }
        .interactiveDismissDisabled(draft.busy)
        .region("new-project-sheet")
    }

    private var picked: RepositoryList.Fresh {
        let fresh = draft.fresh
        return RepositoryList.Fresh(owner: fresh.owner, name: fresh.name, chosen: fresh.chosen) {
            fresh.make($0)
            coding = false
        }
    }

    private func create() { draft.create(model, done: created) }
}

struct NewProjectDialog: View {
    private enum Part { case code, look }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    var later = false
    let created: (String) -> Void
    @State private var draft = ProjectDraft()
    @State private var part: Part?
    @State private var adding = false

    var body: some View {
        SheetPage(part == .code ? "Code" : part == .look ? "Look" : "New Project", back: back, done: later ? "Not Now" : nil) {
            switch part {
            case .code:
                RepositoryList(reach: draft.reach, repo: draft.repo, fresh: picked) {
                    draft.take($0)
                    part = nil
                }
            case .look: LookPicker(look: $draft.look)
            case nil:
                Button {
                    part = .look
                } label: {
                    Face(draft.look, mood: .hello, size: Kit.pick(88, pad: 104, mac: 88), seat: .whole)
                }
                .buttonStyle(.press)
                .accessibilityLabel("Look")
                .accessibilityIdentifier("project-look")
                NewProjectName(draft: draft, create: create).padding(.top, 2).padding(.bottom, 6)
                NewProjectRows(draft: draft, code: { part = .code }, add: { adding = true })
            }
        } foot: {
            if part == nil {
                Button(draft.busy ? "Starting" : "Start Project", action: create)
                    .buttonStyle(.main.wide)
                    .disabled(!draft.ready(client.fleet().machines))
                    .accessibilityIdentifier("create-project")
            }
        }
        .modifier(NewProjectTasks(draft: draft))
        .sheet(isPresented: $adding) { AddMachineSheet() }
        .interactiveDismissDisabled(draft.busy)
        .region("new-project-sheet")
    }

    private var back: (() -> Void)? { part == nil ? nil : { part = nil } }

    private var picked: RepositoryList.Fresh {
        let fresh = draft.fresh
        return RepositoryList.Fresh(owner: fresh.owner, name: fresh.name, chosen: fresh.chosen) {
            fresh.make($0)
            part = nil
        }
    }

    private func create() { draft.create(model, done: created) }
}
