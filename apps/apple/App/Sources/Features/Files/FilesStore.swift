import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct FileQuery: Hashable {
    let project: String
    var prefix = ""
    var recursive = false
    var order = ""
    var limit: Int32 = 0

    static func newest(_ project: String) -> Self { Self(project: project, recursive: true, order: "modified_desc", limit: 60) }
    static func trash(_ project: String) -> Self { Self(project: project, prefix: ".trash", recursive: true) }

    var kept: String {
        let key = "\(project)|\(prefix)|\(recursive)|\(order)|\(limit)"
        return "files-" + Data(key.utf8).base64EncodedString().replacing("/", with: "-")
    }
}

@MainActor
@Observable
final class FilesStore {
    static let shared = FilesStore()

    private var lists: [FileQuery: [Protocol_V1_FileEntry]] = [:]
    private var errors: [FileQuery: String] = [:]
    @ObservationIgnored private weak var owner: Client?

    func list(_ q: FileQuery) -> [Protocol_V1_FileEntry]? {
        lists[q]?.filter { !Later.shared.isOut($0.removal(in: q.project)) }
    }

    func failed(_ q: FileQuery) -> String { errors[q] ?? "" }

    func answered(_ all: FileQuery?...) -> Bool {
        all.compactMap(\.self).allSatisfy { lists[$0] != nil || errors[$0] != nil }
    }

    func load(_ q: FileQuery, and more: FileQuery? = nil, _ client: Client) async {
        async let first: Void = read(q, client)
        if let more { await read(more, client) }
        await first
    }

    private func read(_ q: FileQuery, _ client: Client) async {
        if owner !== client {
            owner = client
            lists = [:]
            errors = [:]
        }
        let disk = DiskCache(broker: client.base)
        if lists[q] == nil, let kept = disk.readMessage(q.kept, as: Protocol_V1_Files.self) { lists[q] = kept.files }
        do {
            let got = try await client.call(
                .filesList(
                    .with {
                        $0.project = q.project
                        $0.prefix = q.prefix
                        $0.recursive = q.recursive
                        $0.order = q.order
                        $0.limit = q.limit
                    })
            ) { if case .files(let x) = $0 { x } else { nil } }
            guard owner === client else { return }
            if errors[q] != nil { errors[q] = nil }
            guard lists[q] != got.files else { return }
            withAnimation(.settle) { lists[q] = got.files }
            disk.writeMessage(q.kept, got)
        } catch is CancellationError {
            return
        } catch {
            if owner === client { errors[q] = error.localizedDescription }
        }
    }
}

private struct LoadsFiles: ViewModifier {
    private struct Key: Equatable {
        let query: FileQuery
        let rev: Int
    }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let query: FileQuery
    let more: FileQuery?

    func body(content: Content) -> some View {
        let stream = "files:\(query.project)"
        content
            .task(id: stream) { await client.watching([stream]) }
            .task(id: Key(query: query, rev: client.rev(stream))) {
                if FilesStore.shared.list(query) != nil { try? await Task.sleep(for: .milliseconds(120)) }
                if !Task.isCancelled, model.debugState != "cold" { await FilesStore.shared.load(query, and: more, client) }
            }
    }
}

extension View {
    func loads(_ query: FileQuery, and more: FileQuery? = nil) -> some View { modifier(LoadsFiles(query: query, more: more)) }
}

extension Protocol_V1_FileEntry {
    func removal(in project: String) -> String { "file:\(project)/\(path)@\(modifiedMs)" }
}

extension AppModel {
    func remove(_ e: Protocol_V1_FileEntry, from project: String) {
        guard let client else { return }
        Later.shared.hold(e.removal(in: project), "Deleted", model: self) {
            _ = try await client.send(
                .fileDelete(
                    .with {
                        $0.project = project
                        $0.path = e.path
                    }))
        }
    }

    func restore(_ path: String, in project: String) async -> Bool {
        await run(
            .fileRestore(
                .with {
                    $0.project = project
                    $0.path = path
                })) != nil
    }

    func move(_ from: String, to: String, in project: String) async -> Protocol_V1_FileEntry? {
        let answer = await run(
            .fileMove(
                .with {
                    $0.project = project
                    $0.from = from
                    $0.to = to
                }))
        if case .file(let moved)? = answer?.result { return moved }
        return nil
    }
}
