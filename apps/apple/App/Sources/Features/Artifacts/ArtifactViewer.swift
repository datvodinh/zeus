import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct ArtifactViewer: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.barPlace) private var place
    let a: ArtifactVm
    let live: ArtifactVm
    let picked: Bool
    let show: (ArtifactVm) -> Void
    @State private var read: ArtifactBodyVm?
    @State private var err = ""
    @State private var tries = 0
    @State private var past = false
    @State private var at: PartRef?
    @State private var about = false
    @State private var editing = false
    @State private var follows = false
    @State private var sent = false
    @State private var versions: [ArtifactVm] = []
    @State private var typesInPage = Keyboard.inPage

    private var page: Bool { a.kind == "html" }
    private var late: Bool { !Kit.wide && !page && a.kind != "deck" }
    private var newer: Bool { live.version > a.version }

    var body: some View {
        let maker = client.threads(a.project).first { $0.id == a.thread }
        let named = maker?.title ?? a.threadTitle
        let talks = Talks(
            all: client.artifactComments(a.project, a.name, present: read?.anchors ?? []), thread: named.isEmpty ? "The thread" : named,
            look: maker?.active == true ? model.look(a.project) : nil)
        content(talks)
            .overlay(alignment: .bottom) { if Kit.wide, newer { later.padding(.bottom, 16) } }
            .lower { low }
            .hearsKeyboard($typesInPage, inPage: true)
            .screen()
            .bar(title(talks)) {
                Text("v\(a.version), \(talks.thread)").accessibilityIdentifier("artifact-version")
            } buttons: {
                more
            }
            .animation(.settle, value: newer)
            .modifier(CommentSheet(at: $at) { panel(talks, $0) })
            .sheet(isPresented: $about) { AboutSheet() }
            .sheet(isPresented: $editing) { EditSheet(a: a) { follows = true } }
            .onChange(of: follows && newer) { _, now in
                guard now else { return }
                follows = false
                show(live)
            }
            .task(id: "\(a.version) \(a.kind) \(a.entry) \(tries)") { await load() }
            .task(id: live.version) { await loadVersions() }
            .task(id: sent) {
                guard sent else { return }
                try? await Task.sleep(for: .seconds(1.8))
                sent = false
            }
    }

    @ViewBuilder private func content(_ talks: Talks) -> some View {
        if page {
            PageView(a: a, rowsMs: live.rowsMs).id(a.version)
        } else if !err.isEmpty || read?.error.isEmpty == false {
            CantOpen(name: a.title, why: err.isEmpty ? read?.error ?? "" : err, again: err.isEmpty ? nil : { tries += 1 }).region("artifact-failed")
        } else {
            Loading(ready: read != nil) {
                if let read {
                    DocPage(past: $past) { KindBody(b: read, a: a, parts: parts(talks, adds: true), boxes: parts(talks, adds: false)) }
                }
            } skeleton: {
                DocBones()
            }
        }
    }

    private func parts(_ talks: Talks, adds: Bool) -> Parts {
        Parts(
            comment: { at = PartRef(anchor: $0, label: $1) },
            pin: { anchor, label, over in
                let open = { at = PartRef(anchor: anchor, label: label) }
                if let pin = talks.pin(anchor) { return AnyView(Pin(pin: pin, look: talks.waits(anchor) ? talks.look : nil, open: open)) }
                return adds && over && Kit.wide ? AnyView(AddPin(label: label, open: open)) : nil
            },
            talk: { anchor in
                guard Kit.wide, let at, at.anchor == anchor else { return nil }
                return AnyView(panel(talks, at))
            },
            close: { at = nil })
    }

    private func panel(_ talks: Talks, _ at: PartRef) -> CommentPanel {
        CommentPanel(at: at, a: a, live: live, comments: talks.on(at.anchor), thread: talks.thread, look: talks.look) {
            self.at = nil
            show(live)
        }
    }

    private func title(_ talks: Talks) -> BarName {
        let count = talks.all.comments.count
        var beside: [AnyView] = []
        if Kit.wide || count > 0 { beside.append(AnyView(comments(talks, count))) }
        if place == .pane { beside.append(AnyView(WindowButton(page: .artifact(a.project, a.name), id: "artifact-window"))) }
        return BarName(
            name: a.title, extra: Kit.wide ? "" : "v\(a.version)", label: "\(a.title), v\(a.version), versions", id: "artifact-cap", late: late && !past, closes: true,
            menu: AnyView(versionRows), beside: beside)
    }

    private func comments(_ talks: Talks, _ count: Int) -> some View {
        Button {
            at = PartRef(anchor: "", label: a.title)
        } label: {
            Image(systemName: "text.bubble").overlay(alignment: .topTrailing) { if count > 0 { Tally(count: count) } }
        }
        .help(count == 0 ? "Comment" : "Comments")
        .popover(isPresented: Binding(get: { Kit.wide && at?.anchor.isEmpty == true }, set: { if !$0 { at = nil } }), arrowEdge: .bottom) {
            if let at { panel(talks, at) }
        }
        .accessibilityLabel(count == 0 ? "Comment" : Fmt.count(count, "comment"))
        .accessibilityIdentifier("artifact-comments")
    }

    private var more: some View {
        MoreMenu(id: "artifact-more") {
            if late { Menu("Versions") { versionRows }.accessibilityIdentifier("artifact-versions-open") }
            Button("Open Thread") { nav.open(.thread(a.thread)) }.accessibilityIdentifier("artifact-thread")
            if a.kind != "media", !newer { Button("Edit\u{2026}") { editing = true }.accessibilityIdentifier("artifact-edit-open") }
            if page { Button("What This Page Can Access") { about = true }.accessibilityIdentifier("artifact-sandbox") }
        }
    }

    private var versionRows: some View {
        ForEach(versions.isEmpty ? [live] : versions, id: \.version) { v in
            MenuTick(
                title: "v\(v.version)", sub: [v.note, Fmt.mark(v.updatedMs)].filter { !$0.isEmpty }.joined(separator: ", "), on: v.version == a.version
            ) {
                show(v)
            }
            .accessibilityIdentifier("artifact-version-row")
        }
    }

    private var later: some View {
        Button {
            show(live)
        } label: {
            Text(picked ? "Back to v\(live.version)" : "Show v\(live.version)")
                .font(.role(Kit.wide ? .body : .strong, .semibold))
                .foregroundStyle(Theme.text)
                .padding(.horizontal, Kit.pick(18, pad: 18, mac: 16))
                .frame(height: Kit.pick(44, pad: 40, mac: 34))
                .contentShape(Capsule())
        }
        .buttonStyle(.press)
        .floats(in: .capsule, touch: true)
        .transition(.scale(scale: 0.9).combined(with: .opacity))
        .accessibilityLabel(
            picked ? "Viewing v\(a.version) of \(live.version). Back to v\(live.version)" : "Updated to v\(live.version). Show it"
        )
        .accessibilityIdentifier(picked ? "artifact-looking-back" : "artifact-updated")
    }

    @ViewBuilder private var low: some View {
        if !Kit.wide, !typesInPage {
            VStack(spacing: 4) {
                if newer { later }
                Dock {
                    MessageBox(stream: "artifact:\(a.project)/\(a.name)", placeholder: sent ? "Sent" : "Comment") { text, _ in
                        guard await model.run(.artifactCommentPost(.with { $0.on(a, "", a.title, text, toAgent: true) })) != nil else { return false }
                        sent = true
                        return true
                    }
                }
            }
        }
    }

    private func load() async {
        guard !page else { return }
        do {
            let got = try await ArtifactLoad.body(client.base, a)
            withAnimation(read == nil ? nil : .fade) { read = got }
            err = ""
        } catch {
            if !Task.isCancelled { err = ArtifactLoad.words(error) }
        }
    }

    private func loadVersions() async {
        guard live.version > 1 else {
            versions = []
            return
        }
        let got = try? await client.call(
            .artifactVersions(
                .with {
                    $0.project = a.project
                    $0.name = a.name
                })
        ) { if case .artifactVersions(let x) = $0 { x.versions } else { nil } }
        if let got { versions = got.map { $0.version == live.version ? live : live.older($0) } }
    }
}

extension ArtifactVm {
    func older(_ v: Protocol_V1_ArtifactVersionInfo) -> Self {
        var was = self
        was.version = v.version
        was.kind = v.kind.isEmpty ? kind : v.kind
        was.entry = v.entry.isEmpty ? entry : v.entry
        was.title = v.title.isEmpty ? title : v.title
        was.note = v.note
        was.thread = v.thread.isEmpty ? thread : v.thread
        was.threadTitle = v.threadTitle.isEmpty ? threadTitle : v.threadTitle
        was.updatedMs = v.createdMs
        was.excerpt = ""
        return was
    }
}
