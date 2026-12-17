import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One artifact (docs/product/artifacts.md, The viewer): its kind, title and version, the thread that made it, a
/// page's sandbox line, comments on its parts, its versions and your edit of its file. It keeps the version it opened
/// on, so a newer one waits behind "Updated to vN · Show"; on the desk a button fills the window with it.
struct ArtifactScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String
    let name: String
    /// Set while it fills the window: the version the pane showed.
    var filled: ArtifactVm?
    @State private var held: ArtifactVm?
    /// The version on screen was picked from the versions: it reads "Viewing v3 of 4".
    @State private var picked = false
    @State private var about = false
    @State private var versions = false
    @State private var commenting = false
    @State private var editing = false
    /// Your edit was saved: the viewer moves to the version it made when it comes in.
    @State private var following = false
    @State private var draft: ArtifactAnchor?
    @State private var open: ArtifactAnchor?
    @State private var read: ArtifactBodyVm?
    @State private var err = ""

    var body: some View {
        let chat = client.chat(project)
        let live = chat.artifacts.first { $0.name == name }
        let a = held ?? filled ?? live
        VStack(spacing: 0) {
            if let a {
                viewer(a, live)
            } else {
                HStack {
                    BackCircle { back() }
                    Spacer()
                }
                .padding(.horizontal, Theme.S.edge)
                if chat.loaded {
                    StateView(scene: .files, title: "It\u{2019}s no longer here", button: "See all artifacts", buttonID: "artifact-see-all") {
                        nav.replaceTop(with: .artifacts(project))
                    }
                    .region("artifact-gone")
                } else {
                    Spacer()
                }
            }
        }
        .background(Theme.bg2.ignoresSafeArea())
        .navigationTitle(a?.title ?? "")
        .inlineTitle()
        #if os(iOS)
            .toolbar(nav.desk ? .automatic : .hidden, for: .navigationBar)
        #endif
        .sheet(isPresented: $about) { ArtifactAbout() }
        .onAppear { if held == nil { held = filled ?? live } }
        .onChange(of: live) { _, l in
            if held == nil { held = l }
            follow()
        }
        .onChange(of: following) { follow() }
        .onChange(of: nav.fill) { _, f in
            // The window's version goes back to the pane with it.
            if filled == nil, let f, f.project == project, f.name == name { held = f }
        }
        .onChange(of: a?.version) {
            draft = nil
            open = nil
            commenting = false
        }
        .task(id: a?.version) { if let a { ArtifactsSeen.shared.mark(project, name, a.version) } }
        .task(id: a.map { "\($0.version) \($0.kind) \($0.entry)" }) { if let a { await load(a) } }
        .region("artifact-viewer")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    @ViewBuilder
    private func viewer(_ a: ArtifactVm, _ live: ArtifactVm?) -> some View {
        let th = client.threads(project).first { $0.id == a.thread }
        let named = th?.title ?? a.threadTitle
        let s = Shown(
            a: a, live: live, cv: client.artifactComments(project, name, present: read?.anchors ?? []), thread: named.isEmpty ? "Thread" : named,
            working: th?.active ?? false)
        let m = marks(s)
        VStack(spacing: 6) {
            bar(a, live)
            status(a, s.thread)
        }
        .padding(.horizontal, Theme.S.edge)
        .zIndex(1)
        ZStack(alignment: .top) {
            content(a, m, rowsMs: live?.rowsMs ?? a.rowsMs)
            if let live, live.version > a.version {
                ArtifactNewer(shown: a.version, live: live.version, picked: picked) { show(live, picked: false) }
            }
        }
        .frame(maxHeight: .infinity)
        .overlay(alignment: .bottom) { foot(a, live, count: s.cv.comments.count) }
        .sheet(isPresented: $editing) { ArtifactEditSheet(a: a) { following = true } }
        .sheet(isPresented: phone($versions)) {
            ArtifactVersionsSheet(project: project, name: name, live: live?.version ?? a.version, shown: a.version) { v in pickVersion(v, live) }
        }
        .sheet(item: phone($draft)) { at in
            VStack(alignment: .leading, spacing: 16) {
                Text("Comment").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).frame(maxWidth: .infinity)
                composer(s, at, sheet: true)
                Spacer(minLength: 0)
            }
            .padding(20)
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
            .sheetStyle()
            .region("artifact-composer")
        }
        .sheet(item: phone($open)) { at in
            NavigationStack {
                ScrollView {
                    comments(s, at, sheet: true).padding(Theme.S.edge)
                }
                .navigationTitle(at.label)
                .inlineTitle()
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button {
                            open = nil
                        } label: {
                            Image(systemName: "xmark")
                        }
                        .accessibilityLabel("Close")
                    }
                }
            }
            .presentationDetents([.medium, .large])
            .sheetStyle()
            .region("artifact-comments")
        }
    }

    /// What the body adds to its parts: comment mode's pick, the pins, and on the desk what opens under a part.
    private func marks(_ s: Shown) -> ArtifactMarks {
        let (a, cv) = (s.a, s.cv)
        var m = ArtifactMarks()
        m.picking = commenting
        m.pick = { at in
            commenting = false
            open = nil
            draft = at
        }
        m.pins = Dictionary(cv.pins.map { ($0.anchor, $0) }, uniquingKeysWith: { first, _ in first })
        m.busy = s.working ? Set(cv.comments.filter { $0.toAgent && !$0.answered }.map(\.pin)) : []
        m.openPin = { anchor in
            draft = nil
            commenting = false
            open = nav.desk && open?.anchor == anchor ? nil : ArtifactAnchor(anchor: anchor, label: read?.label(anchor, title: a.title) ?? a.title)
        }
        if nav.desk, let draft {
            m.inline = (draft.anchor, AnyView(under { composer(s, draft, sheet: false) }))
        } else if nav.desk, let open {
            m.inline = (open.anchor, AnyView(under { comments(s, open, sheet: false) }))
        }
        return m
    }

    @ViewBuilder
    private func content(_ a: ArtifactVm, _ m: ArtifactMarks, rowsMs: Int64) -> some View {
        if a.kind == "html" {
            ArtifactPage(a: a, rowsMs: rowsMs)
                .overlay {
                    if m.picking { ArtifactPickTarget(at: ArtifactAnchor(anchor: "", label: a.title), pick: m.pick, inset: 4) }
                }
                .overlay(alignment: .topTrailing) { m.pin("").padding(.top, 12).padding(.trailing, 14) }
                .overlay(alignment: .bottomTrailing) {
                    if let under = m.under([""]) { under.frame(maxWidth: 380).padding(16) }
                }
        } else if !err.isEmpty {
            ArtifactFailed(title: a.title, err: err) { await load(a) }
        } else if let read, !read.error.isEmpty {
            ArtifactFailed(title: a.title, err: read.error)
        } else if let read {
            ArtifactKindBody(b: read, a: a, marks: m, wide: filled != nil)
        } else {
            Color.clear
        }
    }

    /// The iPhone's bar at the foot, or comment mode's line; on the desk only comment mode's.
    @ViewBuilder
    private func foot(_ a: ArtifactVm, _ live: ArtifactVm?, count: Int) -> some View {
        if commenting {
            ArtifactPickBar(kind: a.kind, desk: nav.desk) { commenting = false }
        } else if !nav.desk {
            ArtifactFootBar(version: a.version, count: count, edit: editable(a, live) ? { editing = true } : nil) {
                draft = nil
                open = nil
                commenting = true
            } versions: {
                versions = true
            }
        }
    }

    private func composer(_ s: Shown, _ at: ArtifactAnchor, sheet: Bool) -> some View {
        ArtifactComposer(a: s.a, at: at, thread: s.thread, sheet: sheet) {
            draft = nil
            if nav.desk { open = at }
        } cancel: {
            draft = nil
        }
    }

    private func comments(_ s: Shown, _ at: ArtifactAnchor, sheet: Bool) -> some View {
        ArtifactCommentThread(
            comments: s.cv.comments.filter { $0.pin == at.anchor }, thread: s.thread, working: s.working, shown: s.a.version,
            live: s.live?.version ?? s.a.version, sheet: sheet
        ) {
            if let live = s.live { show(live, picked: false) }
        }
    }

    /// The desk's panel under a part: the composer, or the part's comments.
    private func under<Inside: View>(@ViewBuilder _ inside: () -> Inside) -> some View {
        inside()
            .padding(12)
            .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.bg))
            .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.sep, lineWidth: 0.5))
            .shadow(color: Theme.shadow.opacity(0.18), radius: 10, y: 6)
    }

    /// A binding that presents only on the iPhone: on the desk the same state opens under the part or as a menu.
    private func phone<T>(_ b: Binding<T?>) -> Binding<T?> {
        Binding(get: { nav.desk ? nil : b.wrappedValue }, set: { b.wrappedValue = $0 })
    }

    private func phone(_ b: Binding<Bool>) -> Binding<Bool> {
        Binding(get: { !nav.desk && b.wrappedValue }, set: { b.wrappedValue = $0 })
    }

    private func load(_ a: ArtifactVm) async {
        err = ""
        read = nil
        guard a.kind != "html" else { return }
        do {
            read = try await ArtifactRead.body(client.base, a)
        } catch {
            if !Task.isCancelled { err = ArtifactLoad.words(error) }
        }
    }

    /// Your edit is made on the live version of a file you can edit.
    private func editable(_ a: ArtifactVm, _ live: ArtifactVm?) -> Bool {
        ArtifactEditSheet.editable(a.kind) && a.version == live?.version
    }

    private func follow() {
        guard following, let l = client.chat(project).artifacts.first(where: { $0.name == name }), l.version > (held ?? filled)?.version ?? 0 else { return }
        following = false
        show(l, picked: false)
    }

    private func pickVersion(_ v: Protocol_V1_ArtifactVersionInfo, _ live: ArtifactVm?) {
        versions = false
        guard let live else { return }
        if v.version == live.version { show(live, picked: false) } else { show(Self.older(live, v), picked: true) }
    }

    private func show(_ v: ArtifactVm, picked p: Bool) {
        withAnimation(.easeOut(duration: 0.2)) {
            held = v
            picked = p
            if filled != nil { nav.fill = v }
        }
    }

    /// An older version, drawn from its own kind and entry.
    static func older(_ live: ArtifactVm, _ v: Protocol_V1_ArtifactVersionInfo) -> ArtifactVm {
        var o = live
        o.version = v.version
        o.kind = v.kind.isEmpty ? live.kind : v.kind
        o.entry = v.entry.isEmpty ? live.entry : v.entry
        o.title = v.title.isEmpty ? live.title : v.title
        o.note = v.note
        o.thread = v.thread.isEmpty ? live.thread : v.thread
        o.threadTitle = v.threadTitle.isEmpty ? live.threadTitle : v.threadTitle
        o.updatedMs = v.createdMs
        o.excerpt = ""
        return o
    }

    private func back() {
        nav.fill = nil
        if nav.desk { nav.back() } else { dismiss() }
    }

    /// Back, the capsule, and on the desk the capsule opens the versions, Edit opens the live version's file, Comment
    /// turns comment mode on, and the last button fills the window or gives it back to the pane.
    private func bar(_ a: ArtifactVm, _ live: ArtifactVm?) -> some View {
        GlassEffectContainer(spacing: 8) {
            HStack(spacing: 8) {
                if filled == nil { BackCircle { back() } }
                if nav.desk {
                    Button {
                        versions.toggle()
                    } label: {
                        capsule(a, menu: true)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("\(a.title), v\(a.version), versions")
                    .accessibilityIdentifier("artifact-cap")
                    .popover(isPresented: Binding(get: { nav.desk && versions }, set: { versions = $0 }), arrowEdge: .bottom) {
                        VStack(alignment: .leading, spacing: 12) {
                            Text("Versions").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                            ArtifactVersionList(project: project, name: name, live: live?.version ?? a.version, shown: a.version) { v in pickVersion(v, live) }
                        }
                        .padding(16)
                        .frame(width: 380)
                        .region("artifact-versions")
                    }
                } else {
                    capsule(a, menu: false)
                }
                if filled != nil { Spacer(minLength: 0) }
                if nav.desk {
                    if editable(a, live) { editButton }
                    commentButton
                    fillButton(a)
                }
            }
        }
    }

    private func capsule(_ a: ArtifactVm, menu: Bool) -> some View {
        HStack(spacing: 9) {
            Image(systemName: ArtifactWords.icon(a.kind))
                .font(.scaled(size: 12, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: CGFloat(28).kit, height: CGFloat(28).kit)
                .background(Circle().fill(Theme.fill3))
                .accessibilityHidden(true)
            Text(a.title)
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .accessibilityIdentifier("artifact-title")
            if filled == nil { Spacer(minLength: 0) }
            Text(verbatim: "v\(a.version)")
                .font(Theme.mono(15))
                .foregroundStyle(Theme.text3)
                .accessibilityIdentifier("artifact-version")
            if menu { Image(systemName: "chevron.down").font(.scaled(size: 11, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true) }
        }
        .padding(.leading, 8)
        .padding(.trailing, 14)
        .frame(maxWidth: filled == nil ? .infinity : nil, minHeight: CGFloat(44).kit, maxHeight: CGFloat(44).kit)
        .contentShape(Capsule())
        .glassEffect(Theme.glass, in: .capsule)
    }

    private var editButton: some View {
        Button {
            editing = true
        } label: {
            Image(systemName: "pencil")
                .font(.scaled(size: 16, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                .kitTouch()
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .circle)
        .accessibilityLabel("Edit")
        .accessibilityIdentifier("artifact-edit-open")
    }

    private var commentButton: some View {
        Button {
            commenting.toggle()
            draft = nil
        } label: {
            Image(systemName: "bubble.left")
                .font(.scaled(size: 16, weight: .semibold))
                .foregroundStyle(commenting ? Theme.onAccent : Theme.text)
                .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                .background {
                    if commenting { Circle().fill(Theme.accent) }
                }
                .kitTouch()
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .circle)
        .accessibilityLabel("Comment")
        .accessibilityAddTraits(commenting ? .isSelected : [])
        .accessibilityIdentifier("artifact-comment")
    }

    private func fillButton(_ a: ArtifactVm) -> some View {
        Button {
            withAnimation(.snappy(duration: 0.28)) { nav.fill = filled == nil ? held ?? a : nil }
        } label: {
            Image(systemName: filled == nil ? "arrow.up.left.and.arrow.down.right" : "arrow.down.right.and.arrow.up.left")
                .font(.scaled(size: 16, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                .kitTouch()
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .circle)
        .accessibilityLabel(filled == nil ? "Fill the Window" : "Back to the Pane")
        .accessibilityIdentifier("artifact-fill")
    }

    /// The thread that made it and when, which opens the thread; for a page, the sandbox's line, which says what it
    /// keeps from the page.
    private func status(_ a: ArtifactVm, _ thread: String) -> some View {
        HStack(spacing: 10) {
            Button {
                nav.fill = nil
                nav.open(.thread(a.thread))
            } label: {
                Text("\(thread) \u{00B7} \(Text(verbatim: Fmt.mark(a.updatedMs)).font(Theme.mono(14)))")
                    .font(.scaled(size: 15))
                    .foregroundStyle(Theme.text2)
                    .lineLimit(1)
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("artifact-thread")
            if a.kind == "html" {
                Button {
                    about = true
                } label: {
                    HStack(spacing: 6) {
                        Image(systemName: "checkmark.shield").font(.scaled(size: 12, weight: .semibold)).accessibilityHidden(true)
                        Text("Made by an agent \u{00B7} runs offline").font(.scaled(size: 13, weight: .medium)).lineLimit(1)
                    }
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 10)
                    .frame(height: 28)
                    .background(Capsule().fill(Theme.fill3))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("artifact-sandbox")
            }
        }
        .frame(maxWidth: .infinity, minHeight: 24)
    }
}

/// What the viewer knows about the version on screen while it draws: the live version, the comments, and the thread
/// that made it, by name, and whether it is at work.
private struct Shown {
    let a: ArtifactVm
    let live: ArtifactVm?
    let cv: ArtifactCommentsVm
    let thread: String
    let working: Bool
}
