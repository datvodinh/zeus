import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// You drive a desktop. iPhone upright: the picture takes taps and a trackpad fills the room under it; Full Screen
/// lays the picture on its side, where it fills the display. The back circle hands the desktop back and leaves: an
/// agent on it waits until then, and if the app stays in the background the broker hands back after 2 minutes.
struct ControlScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.scenePhase) private var phase
    #if os(iOS)
        @Environment(\.verticalSizeClass) private var sizeClass
        private var landscapeLayout: Bool { sizeClass == .compact }
    #else
        private var landscapeLayout: Bool { false }
    #endif
    let desktop: String
    @State private var pointer = ControlPointer()
    @State private var trackpad = false
    @State private var keyboard = false
    @State private var full = false
    @State private var held: Set<String> = []
    @State private var locked: Set<String> = []
    @State private var away = false
    @State private var took = false
    @State private var leaving = false

    var body: some View {
        let fleet = client.fleet()
        let d = DesktopWords.find(fleet.desktops, desktop)
        let m = fleet.machines.first { $0.id == d?.machine }
        let computer = m?.name ?? ""
        Group {
            if let d, m?.online ?? false, d.state != "off" {
                if landscapeLayout {
                    landscape(d)
                } else {
                    portrait(d)
                }
            } else if took {
                StateView(scene: .offline, title: "Lost \(computer)", button: "Try Again", buttonID: "control-retry") { await take() }
            } else {
                Color.clear
            }
        }
        .environment(pointer)
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(computer)
        .inlineTitle()
        .navigationBarBackButtonHidden()
        .toolbar {
            if !landscapeLayout {
                ToolbarItem(placement: .navigation) {
                    Button {
                        Task { await handBack() }
                    } label: {
                        Image(systemName: "chevron.left")
                    }
                    .accessibilityLabel("Hand Back")
                    .accessibilityIdentifier("hand-back")
                }
            }
            if !landscapeLayout, let d, !d.thread.isEmpty {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        Task { await pause(d) }
                    } label: {
                        Image(systemName: "pause.fill")
                    }
                    .accessibilityLabel("Pause")
                }
            }
        }
        #if os(iOS)
            .toolbar(landscapeLayout ? .hidden : .visible, for: .navigationBar)
        #endif
        .onAppear { trackpad = UserDefaults.standard.string(forKey: "control-mode-\(d?.machine ?? "")") == "trackpad" }
        .onDisappear { Rotation.free() }
        .task(id: desktop) { await take() }
        .onChange(of: phase) { _, now in
            if now == .background {
                away = true
                Task {
                    await model.run(
                        .screenControl(
                            .with {
                                $0.desktop = desktop; $0.background = true
                            }))
                }
            } else if now == .active, away {
                away = false
                if d?.driver == "you" {
                    Task { await take() }
                } else if !leaving {
                    leaving = true
                    model.show("Handed back after 2 min away")
                    nav.back()
                }
            }
        }
        .onChange(of: d?.driver) { was, now in
            if was == "you", now != "you", phase == .active, !away, !leaving {
                leaving = true
                nav.back()
            }
        }
    }

    private func pixels(_ d: DesktopVm) -> CGSize {
        d.width > 0 && d.height > 0 ? CGSize(width: Int(d.width), height: Int(d.height)) : CGSize(width: 1280, height: 800)
    }

    private func portrait(_ d: DesktopVm) -> some View {
        VStack(spacing: 12) {
            StatusWords(.running, status(d)).accessibilityIdentifier("control-status")
            DesktopPicture(desktop: d, radius: Theme.R.card, onInput: { input($0) })
                .frame(maxWidth: .infinity)
                .region("control-screen")
            ControlSurface(size: pixels(d), send: { input($0) }, pad: true)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
                .clipShape(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
                .accessibilityLabel("Trackpad")
        }
        .padding(.horizontal, 8)
        .padding(.top, 4)
        .padding(.bottom, 10)
        .environment(\.controlMode, .split)
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 10) {
                bar(vertical: false)
                if keyboard { KeyBar(held: $held, locked: $locked, send: { input($0) }) }
            }
            .padding(.horizontal, 12)
            .padding(.bottom, 6)
        }
    }

    private func landscape(_ d: DesktopVm) -> some View {
        HStack(spacing: 12) {
            VStack(spacing: 14) {
                handBackButton
                if !d.thread.isEmpty {
                    RoundGlass(action: { Task { await pause(d) } }) { Image(systemName: "pause.fill") }
                        .accessibilityLabel("Pause")
                }
            }
            .frame(maxHeight: .infinity, alignment: .top)
            .padding(.top, 8)
            DesktopPicture(desktop: d, radius: Theme.R.card, onInput: { input($0) })
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .region("control-screen")
            bar(vertical: true)
        }
        .environment(\.controlMode, trackpad ? .trackpad : .touch)
        .safeAreaInset(edge: .bottom) {
            if keyboard { KeyBar(held: $held, locked: $locked, send: { input($0) }).padding(.horizontal, 12) }
        }
        .padding(.horizontal, 8)
    }

    /// The way back on the picture's side: the desktop is handed back and the page closes.
    private var handBackButton: some View {
        RoundGlass(action: { Task { await handBack() } }) { Image(systemName: "chevron.left") }
            .accessibilityLabel("Hand Back")
            .accessibilityIdentifier("hand-back")
    }

    @ViewBuilder
    private func bar(vertical: Bool) -> some View {
        let layout = vertical ? AnyLayout(VStackLayout(spacing: 14)) : AnyLayout(HStackLayout(spacing: 8))
        layout {
            if vertical {
                if full {
                    Button {
                        setFull(false)
                    } label: {
                        Image(systemName: "arrow.down.right.and.arrow.up.left")
                    }
                    .buttonStyle(.pill)
                    .accessibilityLabel("Exit Full Screen")
                    .accessibilityIdentifier("control-full-exit")
                }
                Button {
                    setMode(!trackpad)
                } label: {
                    Image(systemName: trackpad ? "rectangle.inset.bottomleft.filled" : "hand.point.up.left")
                }
                .buttonStyle(.pill)
                .accessibilityLabel(trackpad ? "Trackpad" : "Touch")
                .accessibilityIdentifier("control-mode")
            } else {
                Button {
                    setFull(true)
                } label: {
                    Label("Full Screen", systemImage: "arrow.up.left.and.arrow.down.right").lineLimit(1).fixedSize()
                }
                .buttonStyle(.pill)
                .accessibilityIdentifier("control-full")
            }
            Button {
                keyboard.toggle()
            } label: {
                if vertical {
                    Image(systemName: "keyboard")
                } else {
                    Label("Keyboard", systemImage: "keyboard").lineLimit(1).fixedSize()
                }
            }
            .buttonStyle(PillButtonStyle(kind: keyboard ? .tinted : .glass))
            .accessibilityLabel("Keyboard")
            .accessibilityIdentifier("control-keyboard")
            Menu {
                Button("Paste from iPhone", systemImage: "doc.on.clipboard") { paste() }
                Button("Right Click", systemImage: "cursorarrow.click.2") { input(ScreenInputEvent(action: "click", button: "right")) }
            } label: {
                Image(systemName: "ellipsis").frame(minWidth: 44, minHeight: 28)
            }
            .accessibilityLabel("More")
            .accessibilityIdentifier("control-more")
        }
        .padding(6)
        .glassEffect(.regular, in: .capsule)
    }

    /// Full Screen lays the app on its side whatever the rotation lock says; leaving the page stands it up again.
    private func setFull(_ on: Bool) {
        full = on
        if on { Rotation.landscape() } else { Rotation.free() }
    }

    private func status(_ d: DesktopVm) -> String {
        let mods = held.union(locked)
        if !mods.isEmpty {
            return "You\u{2019}re in control \u{00B7} \(KeyBar.order.filter { mods.contains($0) }.map(KeyBar.glyph).joined()) held"
        }
        return d.thread.isEmpty ? "You\u{2019}re in control" : "You\u{2019}re in control \u{00B7} \(DesktopWords.agent(d)) waits"
    }

    private func setMode(_ on: Bool) {
        trackpad = on
        if let m = DesktopWords.find(client.fleet().desktops, desktop)?.machine {
            UserDefaults.standard.set(on ? "trackpad" : "touch", forKey: "control-mode-\(m)")
        }
    }

    /// Takes control; the real screen asks for your passkey once per control session.
    private func take() async {
        let r = await RealScreen.stepped(
            .screenControl(
                .with {
                    $0.desktop = desktop; $0.takeOver = true
                }), model: model)
        if r == nil, !took, !leaving, DesktopWords.find(client.fleet().desktops, desktop)?.kind == "host" {
            leaving = true
            nav.back()
            return
        }
        took = r != nil || took
    }

    private func handBack() async {
        guard !leaving else { return }
        leaving = true
        _ = await model.run(
            .screenControl(
                .with {
                    $0.desktop = desktop; $0.takeOver = false
                }))
        nav.back()
    }

    private func pause(_ d: DesktopVm) async {
        _ = await model.run(
            .threadAct(
                .with {
                    $0.thread = d.thread; $0.action = "pause"
                }))
        await handBack()
    }

    private func paste() {
        #if os(iOS)
            let text = UIPasteboard.general.string ?? ""
        #else
            let text = NSPasteboard.general.string(forType: .string) ?? ""
        #endif
        guard !text.isEmpty else { return }
        input(ScreenInputEvent(action: "paste", text: text))
    }

    /// Sends one input; a key or typed character carries the held modifiers, which then let go unless locked.
    private func input(_ e: ScreenInputEvent) {
        var e = e
        let mods = held.union(locked)
        if !mods.isEmpty, e.action == "type", e.text.count == 1 {
            e.action = "key"
        }
        if e.action == "key" || e.action == "click" || e.action == "drag" {
            e.mods = KeyBar.order.filter { mods.contains($0) }
            if !held.isEmpty { held = [] }
        }
        Task {
            await model.run(
                .screenInput(
                    .with {
                        $0.desktop = desktop
                        $0.action = e.action
                        $0.x = Int32(e.x)
                        $0.y = Int32(e.y)
                        $0.toX = Int32(e.toX)
                        $0.toY = Int32(e.toY)
                        $0.text = e.text
                        $0.dy = Int32(e.dy)
                        $0.button = e.button
                        $0.mods = e.mods
                    }))
        }
    }
}
