import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One artifact (docs/product/artifacts.md, The viewer): its kind, title and version, the thread that made it, and a
/// page's sandbox line. It keeps the version it opened on, so a newer one waits behind "Updated to vN · Show"; on the
/// desk a button fills the window with it.
struct ArtifactScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String
    let name: String
    /// Set while it fills the window: the version the pane showed.
    var filled: ArtifactVm?
    @State private var held: ArtifactVm?
    @State private var about = false

    var body: some View {
        let chat = client.chat(project)
        let live = chat.artifacts.first { $0.name == name }
        let a = held ?? filled ?? live
        VStack(spacing: 0) {
            if let a {
                VStack(spacing: 6) {
                    bar(a)
                    status(a)
                }
                .padding(.horizontal, Theme.S.edge)
                .zIndex(1)
                ZStack(alignment: .top) {
                    ArtifactBody(a: a, wide: filled != nil).id("\(a.name)@\(a.version)")
                    if let live, live.version > a.version { updated(live) }
                }
                .frame(maxHeight: .infinity)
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
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(a?.title ?? "")
        .inlineTitle()
        #if os(iOS)
            .toolbar(nav.desk ? .automatic : .hidden, for: .navigationBar)
        #endif
        .sheet(isPresented: $about) { ArtifactAbout() }
        .onAppear { if held == nil { held = filled ?? live } }
        .onChange(of: live) { _, l in if held == nil { held = l } }
        .onChange(of: nav.fill) { _, f in
            // The window's version goes back to the pane with it.
            if filled == nil, let f, f.project == project, f.name == name { held = f }
        }
        .task(id: a?.version) { if let a { ArtifactsSeen.shared.mark(project, name, a.version) } }
        .region("artifact-viewer")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    private func back() {
        nav.fill = nil
        if nav.desk { nav.back() } else { dismiss() }
    }

    /// Back, the capsule, and on the desk the button that fills the window or gives it back to the pane.
    private func bar(_ a: ArtifactVm) -> some View {
        GlassEffectContainer(spacing: 8) {
            HStack(spacing: 8) {
                if filled == nil { BackCircle { back() } }
                capsule(a)
                if filled != nil { Spacer(minLength: 0) }
                if nav.desk { fillButton(a) }
            }
        }
    }

    private func capsule(_ a: ArtifactVm) -> some View {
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
        }
        .padding(.leading, 8)
        .padding(.trailing, 14)
        .frame(maxWidth: filled == nil ? .infinity : nil, minHeight: CGFloat(44).kit, maxHeight: CGFloat(44).kit)
        .glassEffect(Theme.glass, in: .capsule)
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
    private func status(_ a: ArtifactVm) -> some View {
        let named = client.threads(project).first { $0.id == a.thread }?.title ?? a.threadTitle
        let thread = named.isEmpty ? "Thread" : named
        return HStack(spacing: 10) {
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

    /// A newer version waits here until you ask for it.
    private func updated(_ live: ArtifactVm) -> some View {
        Button {
            withAnimation(.easeOut(duration: 0.2)) {
                held = live
                if filled != nil { nav.fill = live }
            }
        } label: {
            HStack(spacing: 10) {
                Text(verbatim: "Updated to v\(live.version)").font(.scaled(size: 15)).foregroundStyle(Theme.text)
                Text("Show")
                    .font(.scaled(size: 14, weight: .semibold))
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, 12)
                    .frame(height: 30)
                    .background(Capsule().fill(Theme.accent))
            }
            .padding(.leading, 16)
            .padding(.trailing, 5)
            .frame(height: 40)
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .capsule)
        .padding(.top, 8)
        .transition(.move(edge: .top).combined(with: .opacity))
        .accessibilityIdentifier("artifact-updated")
    }
}

/// What the sandbox keeps from a page an agent made.
struct ArtifactAbout: View {
    @Environment(\.dismiss) private var dismiss

    private struct Row: Identifiable {
        let icon: String
        let title: String
        let text: String
        var id: String { title }
    }

    private static let rows = [
        Row(icon: "globe", title: "No internet", text: "It loads only its own files from its own host. Nothing typed into it can be sent anywhere."),
        Row(icon: "lock", title: "Away from your session", text: "It runs on another host with no cookie and no token, so it can\u{2019}t act as you."),
        Row(icon: "checkmark.shield", title: "Checked before it was kept", text: "Every file was checked for secrets and the run\u{2019}s keys before it was kept."),
        Row(icon: "person.2", title: "Never a sign-in page", text: "The app never fills a password or a passkey in it, whatever it shows.")
    ]

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("Made by an agent")
                .font(.scaled(size: 20, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity)
                .padding(.bottom, 4)
                .accessibilityAddTraits(.isHeader)
            ForEach(Self.rows) { r in
                HStack(alignment: .top, spacing: 14) {
                    Image(systemName: r.icon)
                        .font(.scaled(size: 17, weight: .medium))
                        .foregroundStyle(Theme.text)
                        .frame(width: 24)
                        .accessibilityHidden(true)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(r.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                        Text(r.text).font(.scaled(size: 15)).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true)
                    }
                }
                .accessibilityElement(children: .combine)
            }
            Spacer(minLength: 0)
        }
        .padding(24)
        .presentationDetents([.medium])
        .presentationDragIndicator(.visible)
        .sheetStyle()
        .sheetSize(440, 380)
        #if os(macOS)
            // A Mac sheet has no grabber and no outside to tap: Done and Escape close it.
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Done") { dismiss() }.accessibilityIdentifier("artifact-about-done")
                }
            }
        #endif
        .region("artifact-about")
    }
}
