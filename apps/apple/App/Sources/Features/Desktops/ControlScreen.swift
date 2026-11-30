import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// You drive a desktop: touch or trackpad input on the picture, a key bar with held modifiers, Hand Back. An agent on
/// it waits until you hand back; if the app stays in the background the broker hands back after 2 minutes.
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
    @State private var trackpad = false
    @State private var keyboard = false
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
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(computer)
        .inlineTitle()
        .navigationBarBackButtonHidden()
        .toolbar {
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
        .task(id: desktop) { await take() }
        .onChange(of: phase) { _, now in
            if now == .background {
                away = true
                Task {
                    await model.run(
                        .screenControl(
                            .with {
                                $0.desktop = desktop
                                $0.background = true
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

    private func portrait(_ d: DesktopVm) -> some View {
        VStack(spacing: 12) {
            StatusWords(.running, status(d)).accessibilityIdentifier("control-status")
            DesktopPicture(desktop: d, radius: Theme.R.card, onInput: { input($0) })
                .frame(maxWidth: .infinity)
                .region("control-screen")
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 8)
        .padding(.top, 4)
        .environment(\.controlMode, trackpad ? .trackpad : .touch)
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
            DesktopPicture(desktop: d, radius: Theme.R.card, onInput: { input($0) })
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .region("control-screen")
            bar(vertical: true)
        }
        .environment(\.controlMode, trackpad ? .trackpad : .touch)
        .overlay(alignment: .topLeading) { handBackButton.padding(8) }
        .overlay(alignment: .topTrailing) {
            if !d.thread.isEmpty {
                RoundGlass(action: { Task { await pause(d) } }) { Image(systemName: "pause.fill") }
                    .padding(8)
            }
        }
        .safeAreaInset(edge: .bottom) {
            if keyboard { KeyBar(held: $held, locked: $locked, send: { input($0) }).padding(.horizontal, 12) }
        }
        .padding(.horizontal, 8)
    }

    private var handBackButton: some View {
        Button("Hand Back") { Task { await handBack() } }
            .buttonStyle(.pillPrimary)
            .accessibilityIdentifier("hand-back")
    }

    @ViewBuilder
    private func bar(vertical: Bool) -> some View {
        let layout = vertical ? AnyLayout(VStackLayout(spacing: 14)) : AnyLayout(HStackLayout(spacing: 8))
        layout {
            if !vertical { handBackButton }
            Button {
                setMode(!trackpad)
            } label: {
                if vertical {
                    Image(systemName: trackpad ? "hand.point.up.left" : "rectangle.inset.bottomleft.filled")
                } else {
                    Label(trackpad ? "Trackpad" : "Touch", systemImage: trackpad ? "rectangle.inset.bottomleft.filled" : "hand.point.up.left")
                }
            }
            .buttonStyle(.pill)
            .accessibilityIdentifier("control-mode")
            Button {
                keyboard.toggle()
            } label: {
                Image(systemName: "keyboard")
            }
            .buttonStyle(PillButtonStyle(kind: keyboard ? .tinted : .glass))
            .accessibilityLabel("Keyboard")
            .accessibilityIdentifier("control-keyboard")
            Menu {
                Button("Paste from iPhone", systemImage: "doc.on.clipboard") { paste() }
                Button("Right Click", systemImage: "cursorarrow.click.2") { input(ScreenInputEvent(action: "click", button: "right")) }
            } label: {
                Image(systemName: "ellipsis").frame(minWidth: 28, minHeight: 28)
            }
            .accessibilityLabel("More")
            .accessibilityIdentifier("control-more")
        }
        .padding(6)
        .glassEffect(.regular, in: .capsule)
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
                    $0.desktop = desktop
                    $0.takeOver = true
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
                    $0.desktop = desktop
                    $0.takeOver = false
                }))
        nav.back()
    }

    private func pause(_ d: DesktopVm) async {
        _ = await model.run(
            .threadAct(
                .with {
                    $0.thread = d.thread
                    $0.action = "pause"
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

/// The keys an iPhone keyboard lacks: esc, tab, modifiers (tap holds one for the next key, double tap locks it), arrows
/// and Paste pinned on the right. Typing goes to the desktop through a hidden field.
struct KeyBar: View {
    static let order = ["ctrl", "option", "cmd", "shift"]
    static func glyph(_ m: String) -> String { ["ctrl": "\u{2303}", "option": "\u{2325}", "cmd": "\u{2318}", "shift": "\u{21E7}"][m] ?? m }

    @Binding var held: Set<String>
    @Binding var locked: Set<String>
    let send: (ScreenInputEvent) -> Void
    @FocusState private var typing: Bool
    @State private var typed = ""

    var body: some View {
        HStack(spacing: 6) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 6) {
                    key("esc") { send(ScreenInputEvent(action: "key", text: "esc")) }
                    key("tab") { send(ScreenInputEvent(action: "key", text: "tab")) }
                    mod("ctrl", "ctrl")
                    mod("option", "\u{2325}")
                    mod("cmd", "\u{2318}")
                    key("\u{2190}") { send(ScreenInputEvent(action: "key", text: "left")) }
                    key("\u{2191}") { send(ScreenInputEvent(action: "key", text: "up")) }
                    key("\u{2193}") { send(ScreenInputEvent(action: "key", text: "down")) }
                    key("\u{2192}") { send(ScreenInputEvent(action: "key", text: "right")) }
                }
            }
            key("Paste") {
                #if os(iOS)
                    if let s = UIPasteboard.general.string, !s.isEmpty { send(ScreenInputEvent(action: "paste", text: s)) }
                #endif
            }
            .accessibilityIdentifier("key-paste")
        }
        .background {
            TypingField(text: $typed, focused: $typing, send: send)
                .frame(width: 1, height: 1)
                .opacity(0.01)
        }
        .onAppear { typing = true }
        .region("key-bar")
    }

    private func key(_ label: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(label)
                .font(.scaled(size: 16, weight: .medium))
                .frame(minWidth: 40, minHeight: 40)
                .padding(.horizontal, 6)
                .background(RoundedRectangle(cornerRadius: 9, style: .continuous).fill(Theme.bg3))
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.text)
        .accessibilityIdentifier("key-\(label)")
    }

    private func mod(_ name: String, _ label: String) -> some View {
        let on = held.contains(name) || locked.contains(name)
        return Text(label)
            .font(.scaled(size: 16, weight: .medium))
            .frame(minWidth: 40, minHeight: 40)
            .padding(.horizontal, 6)
            .foregroundStyle(on ? Theme.ink : Theme.text)
            .background(RoundedRectangle(cornerRadius: 9, style: .continuous).fill(on ? Theme.text : Theme.bg3))
            .overlay(alignment: .bottom) {
                if locked.contains(name) { Circle().fill(Theme.ink).frame(width: 4, height: 4).padding(.bottom, 4) }
            }
            .contentShape(Rectangle())
            .onTapGesture(count: 2) {
                held.remove(name)
                locked.insert(name)
            }
            .onTapGesture {
                if locked.contains(name) {
                    locked.remove(name)
                } else if held.contains(name) {
                    held.remove(name)
                } else {
                    held.insert(name)
                }
            }
            .accessibilityAddTraits(.isButton)
            .accessibilityLabel(name)
            .accessibilityIdentifier("key-\(name)")
    }
}

/// The hidden field that carries the iPhone keyboard's typing to the desktop: characters, Return and Delete.
private struct TypingField: View {
    @Binding var text: String
    var focused: FocusState<Bool>.Binding
    let send: (ScreenInputEvent) -> Void

    var body: some View {
        TextField("", text: $text)
            .focused(focused)
            #if os(iOS)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            #endif
            .onChange(of: text) { was, now in
                if now.count > was.count, now.hasPrefix(was) {
                    send(ScreenInputEvent(action: "type", text: String(now.dropFirst(was.count))))
                } else if now.count < was.count {
                    for _ in 0..<(was.count - now.count) { send(ScreenInputEvent(action: "key", text: "backspace")) }
                }
                if now.count > 64 { text = "" }
            }
            .onSubmit {
                send(ScreenInputEvent(action: "key", text: "enter"))
                text = ""
                focused.wrappedValue = true
            }
            .accessibilityIdentifier("screen-keys")
    }
}

enum ControlMode {
    case touch, trackpad
}

private struct ControlModeKey: EnvironmentKey {
    static let defaultValue = ControlMode.touch
}

extension EnvironmentValues {
    var controlMode: ControlMode {
        get { self[ControlModeKey.self] }
        set { self[ControlModeKey.self] = newValue }
    }
}
