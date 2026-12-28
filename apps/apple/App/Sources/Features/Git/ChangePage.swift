import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ChangePage: View {
    enum Lines: String, CaseIterable { case unified = "One Column", split = "Side by Side" }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.barPlace) private var place
    @Environment(\.ground) private var ground
    let target: ChangeTarget
    @State private var view = Lines.unified
    @State private var folds: [String: Bool] = [:]

    private var alone: Bool { Kit.wide && place == .page }
    /// What is known of a pull request before it is read.
    private var asked: (project: String, name: String) {
        if case .pull(let project, _, let number, _) = target { (project, "#\(number)") } else { ("", "") }
    }

    var body: some View {
        let change = ChangeModel.of(target)
        let id = change.thread(client)
        let thread = id.isEmpty ? nil : client.thread(id)
        if case .work = target, thread?.loaded == true, thread?.thread == nil {
            Gone(what: .change).bar(BarName(name: "What Changed"))
        } else {
            page(change, thread?.thread).modifier(ChangeLoads(change: change)).region("change")
        }
    }

    private func page(_ change: ChangeModel, _ thread: ThreadVm?) -> some View {
        let pull = change.pull(client)
        let stage = pull.flatMap { MergeStage($0, clock: Later.shared.stages[$0.mergeId]) }
        let names = ChangeWords.names(change.files.map(\.path))
        let first = ChangeWords.openAtFirst(change.files.map { ($0.path, Int($0.additions + $0.deletions)) })
        return ScrollViewReader { scroll in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: Kit.pick(12, pad: 10, mac: 10)) {
                    if pull != nil || change.work != nil || thread != nil {
                        ChangeHead(change: change, pull: pull, title: pull?.title ?? thread?.title ?? "", justMerged: stage == .merged)
                    }
                    ForEach(change.files, id: \.path) { file in
                        let open = folds[file.path] ?? first.contains(file.path)
                        FileDiff(file: file, name: names[file.path] ?? file.path, open: open, split: alone && view == .split) {
                            withAnimation(.settle) { folds[file.path] = !open }
                        }
                        .id(file.path)
                    }
                    switch change.stand {
                    case .waits: ChangeBones(head: pull == nil && thread == nil && change.files.isEmpty)
                    case .failed(let why):
                        CantOpen("Couldn\u{2019}t load the \(change.files.isEmpty ? "changes" : "other files")", why: why, place: .bare) {
                            Task { await change.readFiles(client, again: true) }
                        }
                        .padding(.top, 40)
                        .region("change-failed")
                    case .has where change.files.isEmpty: Note(change.work?.source == "none" ? "Nothing was saved" : "No changed files")
                    case .has: EmptyView()
                    }
                }
                .animation(.fade, value: change.stand)
                .overlayPreferenceValue(HeldLines.Key.self) { held in
                    if let held { LinesMenu(held: held, thread: change.thread(client)).onChange(of: stage) { _, _ in held.close() } }
                }
                .padding(.horizontal, ground == .pane ? Kit.paneSide : Kit.pick(16, pad: 28, mac: 28))
                .padding(.top, ground == .pane ? Kit.paneTop : Kit.pick(2, pad: 8, mac: 12))
                .padding(.bottom, 40)
                .frame(maxWidth: alone ? 1136 : .infinity)
                .frame(maxWidth: .infinity)
            }
            .screen()
            .lower {
                if let pull, let stage {
                    FootButtons { MergeButton(change: change, pull: pull, stage: stage) }
                        .padding(.horizontal, alone ? 4 : 0)
                        .frame(maxWidth: alone ? 1136 : .infinity)
                }
            }
            .bar(title(change, pull, thread, names, scroll)) {
                Text(about(pull, thread))
            } buttons: {
                if pull != nil || change.work != nil { ChangeMenu(change: change, pull: pull, thread: change.thread(client), alone: alone) }
            }
        }
        .onChange(of: pull.map { !$0.open && Later.shared.waits($0.mergeId) } ?? false, initial: true) { _, late in
            if late, let pull { Later.shared.undo(pull.mergeId) }
        }
    }

    private func about(_ pull: PullVm?, _ thread: ThreadVm?) -> String {
        [thread?.title, pull?.threadTitle].compactMap { $0 }.first { !$0.isEmpty } ?? asked.name
    }

    private func title(
        _ change: ChangeModel, _ pull: PullVm?, _ thread: ThreadVm?, _ names: [String: String], _ scroll: ScrollViewProxy
    ) -> BarName {
        let files = change.files
        let about = about(pull, thread)
        let name = Kit.wide || about.isEmpty ? "What Changed" : about
        return BarName(
            name: name, look: Kit.wide ? nil : model.look(pull?.project ?? thread?.project ?? asked.project),
            label: files.count > 1 ? "\(name), \(Fmt.count(files.count, "file"))" : "",
            menu: files.count > 1 ? AnyView(list(files, names, scroll)) : nil,
            beside: place == .pane ? [AnyView(WindowButton(page: .change(target), id: "expand"))] : [],
            choice: alone
                ? AnyView(
                    Segments("view", place: Kit.pointer ? .tabs : .bar, options: Lines.allCases.map { (value: $0, label: $0.rawValue) }, selection: $view)) : nil)
    }

    private func list(_ files: [Protocol_V1_ChangedFile], _ names: [String: String], _ scroll: ScrollViewProxy) -> some View {
        ForEach(files, id: \.path) { file in
            Button {
                folds[file.path] = true
                Task { withAnimation(.travel) { scroll.scrollTo(file.path, anchor: .top) } }
            } label: {
                Text(names[file.path] ?? file.path)
                Text(GitWords.counts(file.additions, file.deletions))
            }
            .accessibilityIdentifier("change-file")
        }
    }
}

private struct ChangeMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    let change: ChangeModel
    let pull: PullVm?
    let thread: String
    let alone: Bool

    var body: some View {
        #if os(macOS)
            let branch = pull?.head ?? change.work?.branch ?? ""
        #endif
        MoreMenu(id: "change-more") {
            if !thread.isEmpty, alone || !nav.current.contains(.thread(thread)) {
                Button("Open Thread") { nav.returnTo(.thread(thread)) }.accessibilityIdentifier("change-thread")
            }
            if let pull {
                Button("Open on GitHub") { if let url = URL(string: pull.url) { openURL(url) } }.accessibilityIdentifier("change-github")
                Button("Copy Link") { copy(pull.url) }.accessibilityIdentifier("copy-link")
            }
            #if os(macOS)
                if !branch.isEmpty { Button("Copy Branch") { copy(branch) }.accessibilityIdentifier("copy-branch") }
            #endif
        }
    }

    private func copy(_ words: String) {
        Clipboard.copy(words)
        model.show("Copied")
    }
}

private struct ChangeBones: View {
    let head: Bool
    @State private var shown = false

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if head {
                Bone(width: 232, height: 22).padding(.top, 8)
                Bone(width: 148).padding(.bottom, 6)
            }
            ForEach([228, 132], id: \.self) { Bone(height: $0, radius: Kit.now.radius.card) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .opacity(shown ? 1 : 0)
        .task {
            try? await Task.sleep(for: .milliseconds(300))
            withAnimation(.fade) { shown = true }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Loading")
        .accessibilityIdentifier("skeleton")
    }
}
