import ClientKit
import DesignSystem
import SwiftUI

/// New Project as a sheet (component 54): full height on the iPhone so the keyboard never resizes it. Create is pinned
/// under the form, with a line above it for anything that goes wrong. On the Mac it is a dialog 520 wide: the title
/// leading, Cancel beside Create at the trailing edge (design system 03, Dialogs).
struct NewProjectSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let created: (String) -> Void
    @State private var draft = ProjectDraft()
    @FocusState private var typing: Bool

    var body: some View {
        VStack(spacing: 0) {
            header.modifier(TouchClosesKeyboard(alone: false))
            ProjectForm(draft: draft, create: create, typing: $typing)
            if DeskLook.pointer {
                HStack(spacing: 8) {
                    CreateStatus(failed: draft.failed)
                    Button("Cancel") { dismiss() }
                        .buttonStyle(.pillLarge)
                        .keyboardShortcut(.cancelAction)
                        .accessibilityIdentifier("new-project-close")
                    CreateButton(draft: draft, create: create)
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 10)
                .padding(.bottom, 16)
            } else {
                VStack(spacing: 12) {
                    CreateStatus(failed: draft.failed)
                    CreateButton(draft: draft, create: create)
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, typing ? 0 : 6)
                .padding(.bottom, typing ? 10 : 26)
                .modifier(TouchClosesKeyboard(alone: false))
            }
        }
        .padding(.top, 10)
        .ignoresSafeArea(.container, edges: .bottom)
        .environment(\.groupFill, Theme.overlay(0.07))
        .environment(\.inSheet, true)
        .interactiveDismissDisabled(draft.busy)
        .newProjectSize()
        .region("new-project-sheet")
        .onAppear { if DeskLook.pointer { typing = true } }
    }

    @ViewBuilder private var header: some View {
        if DeskLook.pointer {
            Text("New Project")
                .font(.mac(size: DeskLook.title, weight: .semibold))
                .foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.top, 8)
                .padding(.bottom, 4)
                .padding(.horizontal, Theme.S.edge)
        } else {
            phoneHeader
        }
    }

    private var phoneHeader: some View {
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
            frame(width: 520, height: min(640, (NSApp.mainWindow?.frame.height ?? 900) - 80)).presentationBackground(.regularMaterial)
        #else
            presentationDetents([.large]).presentationDragIndicator(.visible).presentationBackground(.regularMaterial)
        #endif
    }
}
