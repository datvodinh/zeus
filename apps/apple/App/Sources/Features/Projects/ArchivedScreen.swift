import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct ArchivedScreen: View {
    @Environment(AppModel.self) private var model
    @State private var deleting: Project?
    /// The faces stand in line with the title, and the times with the last button. A Mac's list keeps 8 points free beside its
    /// rows, and a row 14 more.
    private static let side = BarLine.words - 14 - 8

    var body: some View {
        Group {
            if model.archived.isEmpty {
                Nothing("No archived projects", mood: .sleep, place: Kit.wide ? .middle : .high)
            } else {
                List {
                    ForEach(model.archived, id: \.id) { row($0) }
                }
                .listStyle(.plain)
                .environment(\.defaultMinListRowHeight, 0)
                .contentMargins(.bottom, 40, for: .scrollContent)
                .frame(maxWidth: Kit.pick(.infinity, pad: 760, mac: .infinity))
                .padding(.horizontal, Kit.pick(0, pad: 0, mac: Self.side))
                .frame(maxWidth: .infinity)
            }
        }
        .screen()
        .bar(BarName(name: "Archived", plain: true))
        .sheet(isPresented: Binding(get: { deleting != nil }, set: { if !$0 { deleting = nil } })) {
            if let p = deleting { DeleteProjectSheet(project: p) }
        }
        .task { await model.loadArchived() }
        .region("archived")
    }

    private func row(_ p: Project) -> some View {
        Menu {
            choices(p)
        } label: {
            ProjectRow(project: p).contentShape(Rectangle())
        }
        .menuStyle(.button)
        .buttonStyle(.row)
        .menuIndicator(.hidden)
        .accessibilityIdentifier("archived-row")
        .padding(.top, p.id == model.archived.first?.id ? Kit.pick(0, pad: 0, mac: 10) : 0)
        .modifier(BareRow())
        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
            Button("Unarchive") { model.bringBack(p) }.tint(Theme.bg4).accessibilityIdentifier("unarchive-project")
        }
        .contextMenu { choices(p) }
    }

    @ViewBuilder private func choices(_ p: Project) -> some View {
        Button("Unarchive") { model.bringBack(p) }.accessibilityIdentifier("hold-unarchive-project")
        Divider()
        Button("Delete Project\u{2026}", role: .destructive) { deleting = p }.accessibilityIdentifier("hold-delete-project")
    }
}

struct ArchivedEntry: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        if !model.archived.isEmpty {
            Button {
                nav.open(.archived)
            } label: {
                Text("Archived \(model.archived.count)")
                    .words(.sub, .semibold)
                    .monospacedDigit()
                    .foregroundStyle(Theme.text3)
                    .padding(16)
                    .frame(maxWidth: .infinity)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.press)
            .accessibilityIdentifier("archived-entry")
        }
    }
}
