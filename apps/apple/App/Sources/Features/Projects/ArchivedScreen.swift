import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The Archived list (contract 18): the archived projects, newest first, with the rows of Projects. Swipe or hold a
/// row to unarchive it; hold it (right-click on the Mac) to delete it for good.
struct ArchivedScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var deleting: Project?

    var body: some View {
        List {
            ForEach(model.archived, id: \.id) { p in
                ProjectRowView(project: p)
                    .listRowInsets(EdgeInsets())
                    .listRowSeparator(.hidden)
                    .listRowBackground(Color.clear)
                    .accessibilityIdentifier("archived-row")
                    .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                        Button {
                            Task { await model.unarchive(p.id) }
                        } label: {
                            Label("Unarchive", systemImage: "tray.and.arrow.up")
                        }
                        .tint(Theme.bg4)
                        .accessibilityIdentifier("unarchive-project")
                    }
                    .contextMenu {
                        Button {
                            Task { await model.unarchive(p.id) }
                        } label: {
                            Label("Unarchive", systemImage: "tray.and.arrow.up")
                        }
                        .accessibilityIdentifier("hold-unarchive-project")
                        Button(role: .destructive) {
                            deleting = p
                        } label: {
                            Label("Delete Project\u{2026}", systemImage: "trash")
                        }
                        .accessibilityIdentifier("hold-delete-project")
                    }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .environment(\.defaultMinListRowHeight, 88)
        .overlay {
            if model.archived.isEmpty { EmptyState(title: "No archived projects") }
        }
        .screen()
        .navigationTitle("Archived")
        .inlineTitle()
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button("Done") { dismiss() }.accessibilityIdentifier("archived-done")
            }
        }
        .sheet(isPresented: Binding(get: { deleting != nil }, set: { if !$0 { deleting = nil } })) {
            if let p = deleting { DeleteProjectSheet(project: p) }
        }
        .task { await model.loadArchived() }
        .region("archived")
    }
}

/// The last row of Projects (iPhone and iPad), shown only when there are archived projects: Archived and the count.
struct ArchivedRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        if !model.archived.isEmpty {
            Button {
                nav.archived = true
            } label: {
                HStack {
                    Text("Archived").font(Theme.F.body).foregroundStyle(Theme.text)
                    Spacer(minLength: 4)
                    Text("\(model.archived.count)").font(Theme.F.body).monospacedDigit().foregroundStyle(Theme.text2)
                    Image(systemName: "chevron.right").font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                }
                .padding(.horizontal, Theme.S.edge)
                .frame(minHeight: 50)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("archived-entry")
        }
    }
}
