import ClientKit
import DesignSystem
import SwiftUI

/// New Project as a sheet (component 54): full height on the iPhone so the keyboard never resizes it, 576 wide on the
/// Mac. Create is pinned under the form, with a line above it for anything that goes wrong.
struct NewProjectSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let created: (String) -> Void
    @State private var draft = ProjectDraft()
    @FocusState private var typing: Bool

    var body: some View {
        VStack(spacing: 0) {
            header
            PinnedBar(top: 12) {
                ProjectForm(draft: draft, create: create, typing: $typing)
                    .padding(.top, 12)
                    .padding(.horizontal, Theme.S.edge)
            } bar: {
                VStack(spacing: 12) {
                    CreateStatus(failed: draft.failed)
                    CreateButton(draft: draft, create: create)
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 6)
                .padding(.bottom, Theme.mac ? 20 : typing ? 10 : 26)
            }
        }
        .padding(.top, 10)
        .ignoresSafeArea(.container, edges: .bottom)
        .environment(\.groupFill, Color.white.opacity(0.07))
        .environment(\.inSheet, true)
        .interactiveDismissDisabled(draft.busy)
        .newProjectSize()
        .region("new-project-sheet")
        .onAppear { if Theme.mac { typing = true } }
    }

    private var header: some View {
        ZStack {
            Text("New Project")
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
            HStack {
                RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                    .keyboardShortcut(.cancelAction)
                    .accessibilityLabel("Close")
                    .accessibilityIdentifier("new-project-close")
                Spacer()
            }
        }
        .padding(.top, 6)
        .padding(.horizontal, Theme.S.edge)
    }

    private func create() {
        draft.create(model, done: created)
    }
}

extension View {
    fileprivate func newProjectSize() -> some View {
        #if os(macOS)
            frame(width: 576, height: min(810, (NSApp.mainWindow?.frame.height ?? 900) - 80)).presentationBackground(.regularMaterial)
        #else
            presentationDetents([.large]).presentationDragIndicator(.visible).presentationBackground(.regularMaterial)
        #endif
    }
}
