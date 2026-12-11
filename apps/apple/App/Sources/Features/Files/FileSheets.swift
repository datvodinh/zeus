import ClientKit
import DesignSystem
import PDFKit
import SwiftUI

/// Every version of a file, newest first; tapping one opens it.
struct FileVersionsSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: String
    let path: String
    let current: Int32
    let open: (Int32) -> Void
    @State private var list: [Protocol_V1_FileVersion] = []
    @State private var loaded = false

    var body: some View {
        NavigationStack {
            Page(spacing: 22) {
                if loaded, list.isEmpty {
                    Text("Only this version").font(Theme.F.body).foregroundStyle(Theme.text2).frame(maxWidth: .infinity).padding(.top, 40)
                } else {
                    Group2 {
                        ForEach(Array(list.enumerated()), id: \.element.version) { i, v in
                            if i > 0 { Sep() }
                            Button {
                                open(v.version)
                            } label: {
                                HStack(spacing: 14) {
                                    VStack(alignment: .leading, spacing: 2) {
                                        HStack(spacing: 6) {
                                            Text("v\(v.version)").font(Theme.mono(17, .medium))
                                            if v.version == current { Text("Current").font(Theme.F.status).foregroundStyle(Theme.text2) }
                                        }
                                        .foregroundStyle(Theme.text)
                                        FileWords.line([FileWords.who(v.by), FileWords.when(v.atMs), FileWords.size(v.size)])
                                            .font(Theme.F.status).foregroundStyle(Theme.text2)
                                    }
                                    Spacer()
                                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                                }
                                .padding(.horizontal, Theme.S.cell)
                                .frame(height: CGFloat(68).grown)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("file-version")
                        }
                    }
                }
            }
            .navigationTitle("Versions")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }.accessibilityLabel("Close")
                }
            }
        }
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .region("file-versions-sheet")
        .task {
            list =
                (try? await client.call(
                    .fileVersions(
                        .with {
                            $0.project = project
                            $0.path = path
                        }), { if case .fileVersions(let x) = $0 { x.versions } else { nil } })) ?? []
            loaded = true
        }
    }
}

/// The project's folders to move a file into.
struct FileMoveSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: String
    let path: String
    let move: (String) -> Void
    @State private var dirs: [String] = []

    var body: some View {
        let here = (path as NSString).deletingLastPathComponent
        NavigationStack {
            Page(spacing: 22) {
                Group2 {
                    ForEach(Array(([""] + dirs).enumerated()), id: \.element) { i, d in
                        if i > 0 { Sep() }
                        Button {
                            move(d)
                        } label: {
                            HStack(spacing: 14) {
                                FileIcon(project: project, path: d, symbol: "folder")
                                Text(d.isEmpty ? "Root" : d).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                                Spacer()
                                if d == here { Image(systemName: "checkmark").foregroundStyle(Theme.text2).accessibilityHidden(true) }
                            }
                            .padding(.horizontal, Theme.S.cell)
                            .frame(height: CGFloat(68).grown)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .disabled(d == here)
                        .accessibilityIdentifier("file-move-to")
                    }
                }
            }
            .navigationTitle("Move")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }.accessibilityLabel("Close")
                }
            }
        }
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .task {
            let all: [Protocol_V1_FileEntry] =
                (try? await client.call(
                    .filesList(
                        .with {
                            $0.project = project
                            $0.recursive = true
                        }), { if case .files(let x) = $0 { x.files } else { nil } })) ?? []
            var set = Set<String>()
            for f in all where !f.path.hasPrefix(".trash/") && !f.path.hasPrefix("memory/") {
                var d = (f.path as NSString).deletingLastPathComponent
                while !d.isEmpty {
                    set.insert(d)
                    d = (d as NSString).deletingLastPathComponent
                }
            }
            dirs = set.sorted { $0.localizedCaseInsensitiveCompare($1) == .orderedAscending }
        }
    }
}
