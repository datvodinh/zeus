import ClientKit
import CoreFFI
import SwiftUI

/// Who drives a desktop, as the Screen grid, the watch page and the computer page say it.
enum DesktopWords {
    static func driver(_ d: DesktopVm) -> String {
        if d.state == "off" { return "Off" }
        if d.state == "booting" { return "Booting" }
        switch d.driver {
        case "agent": return "\(agent(d)) driving"
        case "you": return "You\u{2019}re in control"
        default: return "Nobody \u{00B7} ready"
        }
    }

    static func agent(_ d: DesktopVm) -> String {
        d.driverHarness.isEmpty ? "The agent" : Fmt.harness(d.driverHarness)
    }

    static func mark(_ d: DesktopVm) -> Mark {
        d.state == "ready" && d.driver != "none" ? .running : .offline
    }

    /// The desktop an id names; a run's key also finds the real screen lent to that run.
    static func find(_ ds: [DesktopVm], _ id: String) -> DesktopVm? {
        ds.first { $0.id == id } ?? ds.first { !$0.run.isEmpty && Client.runKey($0.run) == id }
    }

    /// The real screen is locked until you turn it on for its computer.
    static func locked(_ d: DesktopVm, _ ms: [MachineVm]) -> Bool {
        d.kind == "host" && !(ms.first { $0.id == d.machine }?.hostOn ?? false)
    }

    /// Agents driving first, then yours, then the standing sandbox.
    static func sorted(_ ds: [DesktopVm]) -> [DesktopVm] {
        let rank = ["agent": 0, "you": 1]
        return ds.sorted { a, b in
            let ra = a.state == "ready" ? rank[a.driver] ?? 2 : 3
            let rb = b.state == "ready" ? rank[b.driver] ?? 2 : 3
            if ra != rb { return ra < rb }
            if a.standing != b.standing { return !a.standing }
            return a.title < b.title
        }
    }
}

/// A desktop's picture: an agent's live screen (video or frames) by its run, the standing sandbox's frames, a
/// thumbnail for tiles, or a mark while it is off or booting.
struct DesktopPicture: View {
    @Environment(Client.self) private var client
    let desktop: DesktopVm
    var thumb = false
    var locked = false
    var radius: CGFloat = Theme.R.screen
    var onInput: ((ScreenInputEvent) -> Void)?
    @State private var image: PlatformImage?
    @State private var size = CGSize(width: 1280, height: 800)

    var body: some View {
        let live = desktop.state == "ready"
        if live, !thumb, !desktop.run.isEmpty {
            ScreenView(run: desktop.run, on: true, liveBadge: true, driving: onInput != nil, radius: radius)
                .overlay {
                    if let onInput {
                        ControlSurface(size: desktop.width > 0 ? CGSize(width: Int(desktop.width), height: Int(desktop.height)) : size,
                                       send: onInput)
                    }
                }
        } else {
            ZStack {
                Rectangle().fill(Theme.bg3)
                if let image {
                    Image(platform: image)
                        .resizable()
                        .aspectRatio(contentMode: .fit)
                        .accessibilityIdentifier(thumb ? "desktop-thumb" : "live-frame")
                } else if desktop.state == "booting" || live {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: locked ? "lock.fill" : "power")
                        .font(.scaled(size: 22, weight: .medium))
                        .foregroundStyle(Theme.text3)
                }
            }
            .aspectRatio(size.width / max(size.height, 1), contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
            .overlay {
                if let onInput { ControlSurface(size: size, send: onInput) }
            }
            .task(id: live ? "\(desktop.id):\(thumb)" : "") {
                if let f = client.lastDesktopFrame(desktop.id) { show(f) }
                guard live else { return }
                for await f in client.desktopFrames(desktop.id, thumb: thumb && onInput == nil) { show(f) }
            }
        }
    }

    private func show(_ f: ScreenFrame) {
        if !f.thumb, f.width > 0, f.height > 0 { size = CGSize(width: f.width, height: f.height) }
        if let i = PlatformImage(data: f.jpeg) { image = i }
    }
}

/// One desktop in the Screen grid: its thumbnail, title and who drives it.
struct DesktopTile: View {
    let desktop: DesktopVm
    var locked = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            DesktopPicture(desktop: desktop, thumb: true, locked: locked, radius: 17)
                .frame(maxWidth: .infinity)
                .aspectRatio(16 / 10, contentMode: .fit)
                .background(RoundedRectangle(cornerRadius: 17, style: .continuous).fill(Theme.bg3))
                .clipShape(RoundedRectangle(cornerRadius: 17, style: .continuous))
            Text(desktop.title)
                .font(Theme.F.title3)
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .padding(.horizontal, 4)
            StatusWords(DesktopWords.mark(desktop), DesktopWords.driver(desktop))
                .padding(.horizontal, 4)
        }
        .contentShape(Rectangle())
    }
}

/// Machines > computer > Screen: every desktop on the computer with a live thumbnail and who drives it, then the
/// Real screen switches where the computer can show its own screen.
struct DesktopsScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let machine: String

    var body: some View {
        let fleet = client.fleet()
        let desks = DesktopWords.sorted(fleet.desktops.filter { $0.machine == machine })
        let m = fleet.machines.first { $0.id == machine }
        ScrollView {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                LazyVGrid(columns: [GridItem(.flexible(), spacing: 14), GridItem(.flexible())], alignment: .leading, spacing: 20) {
                    ForEach(desks, id: \.id) { d in
                        Button { nav.open(.desktop(d.id)) } label: { DesktopTile(desktop: d, locked: DesktopWords.locked(d, fleet.machines)) }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier(d.kind == "host" ? "desktop-host" : d.standing ? "desktop-sandbox" : "desktop-\(d.thread)")
                    }
                }
                .region("desktops")
                if let m, m.host { RealScreenGroup(machine: m) }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.vertical, 8)
        }
        .screen()
        .navigationTitle("Screen")
        .inlineTitle()
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

/// Watching one desktop: the picture at its own shape (pinch to zoom), Open Thread and Control.
struct DesktopScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var confirm = false
    @State private var turnOn: RealScreenGroup.Ask?
    @State private var zoom: CGFloat = 1
    @State private var pinch: CGFloat = 1

    var body: some View {
        let fleet = client.fleet()
        Group {
            if let d = DesktopWords.find(fleet.desktops, id) {
                let locked = DesktopWords.locked(d, fleet.machines)
                let computer = fleet.machines.first { $0.id == d.machine }?.name ?? ""
                ScrollView {
                    VStack(spacing: 16) {
                        StatusWords(DesktopWords.mark(d), [DesktopWords.driver(d), computer].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                            .accessibilityIdentifier("desktop-driver")
                        DesktopPicture(desktop: d, locked: locked, radius: Theme.R.card)
                            .scaleEffect(zoom * pinch)
                            .frame(maxWidth: .infinity)
                            .clipShape(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
                            .gesture(
                                MagnifyGesture()
                                    .onChanged { pinch = $0.magnification }
                                    .onEnded { _ in
                                        zoom = min(4, max(1, zoom * pinch))
                                        pinch = 1
                                    }
                            )
                            .onTapGesture(count: 2) { withAnimation(.spring(duration: 0.3)) { zoom = 1 } }
                            .region("desktop-picture")
                        HStack(spacing: 12) {
                            if !d.thread.isEmpty {
                                Button { nav.open(.thread(d.thread)) } label: { Text("Open Thread").frame(maxWidth: .infinity) }
                                    .buttonStyle(.pillLarge)
                                    .accessibilityIdentifier("open-thread")
                            }
                            if locked {
                                Button { turnOn = .screen } label: { Text("Turn On").frame(maxWidth: .infinity) }
                                    .buttonStyle(.pillPrimaryLarge)
                                    .accessibilityIdentifier("desktop-turn-on")
                            } else if d.state == "off" {
                                Button { Task { await open(d) } } label: { Text("Open").frame(maxWidth: .infinity) }
                                    .buttonStyle(.pillPrimaryLarge)
                                    .accessibilityIdentifier("desktop-open")
                            } else {
                                Button {
                                    if d.driver == "agent" { confirm = true } else { nav.open(.control(id)) }
                                } label: { Text("Control").frame(maxWidth: .infinity) }
                                    .buttonStyle(.pillPrimaryLarge)
                                    .disabled(d.state != "ready")
                                    .accessibilityIdentifier("desktop-control")
                            }
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 8)
                }
                .screen()
                .navigationTitle(d.title)
                .inlineTitle()
                .confirmationDialog("Take control from \(DesktopWords.agent(d))?", isPresented: $confirm, titleVisibility: .visible) {
                    Button("Take Control") { nav.open(.control(id)) }.accessibilityIdentifier("take-control")
                    Button("Cancel", role: .cancel) {}
                } message: {
                    Text("\(d.threadTitle.isEmpty ? "The thread" : d.threadTitle) waits until you hand back")
                }
                .sheet(item: $turnOn) { ask in
                    if let m = fleet.machines.first(where: { $0.id == d.machine }) { RealScreenSheet(machine: m, ask: ask) }
                }
            } else {
                EmptyState(title: "")
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func open(_ d: DesktopVm) async {
        _ = await model.run(.desktopOpen(.with {
            $0.machine = d.machine
            $0.kind = d.kind
        }))
    }
}

/// Machines > computer > Threads here: the threads working on this computer now.
struct MachineThreadsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let machine: String

    var body: some View {
        let work = workByMachine(model, client)[machine] ?? []
        ScrollView {
            Group2 {
                ForEach(Array(work.enumerated()), id: \.element.id) { i, w in
                    if i > 0 { Sep() }
                    Cell(w.title, sub: model.project(w.project)?.name ?? "", action: { nav.open(.thread(w.id)) })
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.vertical, 8)
        }
        .screen()
        .navigationTitle("Threads Here")
        .inlineTitle()
        .overlay { if work.isEmpty { EmptyState(title: "No threads here now") } }
    }
}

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
                    Button { Task { await pause(d) } } label: { Image(systemName: "pause.fill") }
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
                Task { await model.run(.screenControl(.with { $0.desktop = desktop; $0.background = true })) }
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
            Button { setMode(!trackpad) } label: {
                if vertical {
                    Image(systemName: trackpad ? "hand.point.up.left" : "rectangle.inset.bottomleft.filled")
                } else {
                    Label(trackpad ? "Trackpad" : "Touch", systemImage: trackpad ? "rectangle.inset.bottomleft.filled" : "hand.point.up.left")
                }
            }
            .buttonStyle(.pill)
            .accessibilityIdentifier("control-mode")
            Button { keyboard.toggle() } label: { Image(systemName: "keyboard") }
                .buttonStyle(PillButtonStyle(kind: keyboard ? .tinted : .glass))
                .accessibilityLabel("Keyboard")
                .accessibilityIdentifier("control-keyboard")
            Menu {
                Button("Paste from iPhone", systemImage: "doc.on.clipboard") { paste() }
                Button("Right Click", systemImage: "cursorarrow.click.2") { input(ScreenInputEvent(action: "click", button: "right")) }
            } label: { Image(systemName: "ellipsis").frame(minWidth: 28, minHeight: 28) }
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
        let r = await RealScreen.stepped(.screenControl(.with { $0.desktop = desktop; $0.takeOver = true }), model: model)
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
        _ = await model.run(.screenControl(.with { $0.desktop = desktop; $0.takeOver = false }))
        nav.back()
    }

    private func pause(_ d: DesktopVm) async {
        _ = await model.run(.threadAct(.with { $0.thread = d.thread; $0.action = "pause" }))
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
            await model.run(.screenInput(.with {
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

/// Input on a desktop's picture, in the desktop's own pixels. Touch: tap clicks, double tap double-clicks, a long
/// press right-clicks, one finger drags, two fingers scroll. Trackpad: one finger moves a cursor, tap clicks there.
struct ControlSurface: View {
    @Environment(\.controlMode) private var mode
    let size: CGSize
    let send: (ScreenInputEvent) -> Void
    @State private var cursor: CGPoint?
    @State private var dragStart: CGPoint?

    var body: some View {
        GeometryReader { g in
            let at = cursor ?? CGPoint(x: g.size.width / 2, y: g.size.height / 2)
            ZStack(alignment: .topLeading) {
                #if os(iOS)
                GestureSurface(
                    tap: { p in
                        if mode == .trackpad { click(at, g.size) } else { click(p, g.size) }
                    },
                    double: { p in
                        let q = map(mode == .trackpad ? at : p, g.size)
                        send(ScreenInputEvent(action: "double", x: q.x, y: q.y))
                    },
                    long: { p in
                        let q = map(mode == .trackpad ? at : p, g.size)
                        send(ScreenInputEvent(action: "click", x: q.x, y: q.y, button: "right"))
                    },
                    pan: { phase, start, now, delta in
                        if mode == .trackpad {
                            let next = CGPoint(x: min(max(0, at.x + delta.x * 1.6), g.size.width),
                                               y: min(max(0, at.y + delta.y * 1.6), g.size.height))
                            cursor = next
                            if phase == .ended {
                                let q = map(next, g.size)
                                send(ScreenInputEvent(action: "move", x: q.x, y: q.y))
                            }
                        } else if phase == .ended {
                            let a = map(start, g.size)
                            let b = map(now, g.size)
                            send(ScreenInputEvent(action: "drag", x: a.x, y: a.y, toX: b.x, toY: b.y))
                        }
                    },
                    scroll: { p, dy in
                        let q = map(mode == .trackpad ? at : p, g.size)
                        send(ScreenInputEvent(action: "scroll", x: q.x, y: q.y, dy: Int(-dy)))
                    }
                )
                #else
                ScreenInputLayer(size: size, send: send)
                #endif
                if mode == .trackpad {
                    Image(systemName: "cursorarrow")
                        .font(.scaled(size: 18, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .shadow(radius: 2)
                        .position(x: at.x + 6, y: at.y + 9)
                        .allowsHitTesting(false)
                        .accessibilityIdentifier("control-cursor")
                }
            }
        }
        .region("screen-input")
    }

    private func click(_ p: CGPoint, _ view: CGSize) {
        let q = map(p, view)
        send(ScreenInputEvent(action: "click", x: q.x, y: q.y))
    }

    private func map(_ p: CGPoint, _ view: CGSize) -> (x: Int, y: Int) {
        let scale = min(view.width / size.width, view.height / size.height)
        let ox = (view.width - size.width * scale) / 2
        let oy = (view.height - size.height * scale) / 2
        return (Int(((p.x - ox) / scale).rounded()), Int(((p.y - oy) / scale).rounded()))
    }
}

#if os(iOS)
/// UIKit's recognizers for what SwiftUI gestures can't tell apart: one finger from two, a tap from a double tap.
private struct GestureSurface: UIViewRepresentable {
    enum Phase { case changed, ended }
    let tap: (CGPoint) -> Void
    let double: (CGPoint) -> Void
    let long: (CGPoint) -> Void
    let pan: (Phase, CGPoint, CGPoint, CGPoint) -> Void
    let scroll: (CGPoint, CGFloat) -> Void

    func makeUIView(context: Context) -> UIView {
        let v = UIView()
        v.backgroundColor = .clear
        let c = context.coordinator
        let double = UITapGestureRecognizer(target: c, action: #selector(Coordinator.double(_:)))
        double.numberOfTapsRequired = 2
        let tap = UITapGestureRecognizer(target: c, action: #selector(Coordinator.tap(_:)))
        tap.require(toFail: double)
        let long = UILongPressGestureRecognizer(target: c, action: #selector(Coordinator.long(_:)))
        let pan = UIPanGestureRecognizer(target: c, action: #selector(Coordinator.pan(_:)))
        pan.maximumNumberOfTouches = 1
        let scroll = UIPanGestureRecognizer(target: c, action: #selector(Coordinator.scroll(_:)))
        scroll.minimumNumberOfTouches = 2
        for g in [double, tap, long, pan, scroll] { v.addGestureRecognizer(g) }
        return v
    }

    func updateUIView(_ uiView: UIView, context: Context) {
        context.coordinator.surface = self
    }

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    @MainActor
    final class Coordinator: NSObject {
        var surface: GestureSurface
        private var start = CGPoint.zero
        private var last = CGPoint.zero

        init(_ s: GestureSurface) { surface = s }

        @objc func tap(_ g: UITapGestureRecognizer) { surface.tap(g.location(in: g.view)) }
        @objc func double(_ g: UITapGestureRecognizer) { surface.double(g.location(in: g.view)) }
        @objc func long(_ g: UILongPressGestureRecognizer) {
            if g.state == .began { surface.long(g.location(in: g.view)) }
        }

        @objc func pan(_ g: UIPanGestureRecognizer) {
            let p = g.location(in: g.view)
            switch g.state {
            case .began:
                start = p
                last = p
            case .changed:
                surface.pan(.changed, start, p, CGPoint(x: p.x - last.x, y: p.y - last.y))
                last = p
            case .ended, .cancelled:
                surface.pan(.ended, start, p, CGPoint(x: p.x - last.x, y: p.y - last.y))
            default:
                break
            }
        }

        @objc func scroll(_ g: UIPanGestureRecognizer) {
            guard g.state == .ended || g.state == .changed else { return }
            let t = g.translation(in: g.view)
            if abs(t.y) >= 24 || g.state == .ended {
                surface.scroll(g.location(in: g.view), t.y)
                g.setTranslation(.zero, in: g.view)
            }
        }
    }
}
#endif

/// New Thread from a thread's menu: a goal, a title filled from it, and where it runs. The new thread is an ordinary
/// thread with this one's goal and latest summary as context; Start opens it.
struct NewThreadSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let from: String
    @State private var goal = ""
    @State private var title = ""
    @State private var titleEdited = false
    @State private var runsOn = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    var body: some View {
        let computers = client.fleet().machines.filter { $0.status == "approved" && $0.role == "computer" }.map(\.name)
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    TextField("What should it do?", text: $goal, axis: .vertical)
                        .font(Theme.F.chat)
                        .lineLimit(3...8)
                        .focused($focused)
                        .padding(16)
                        .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(Theme.bg3))
                        .accessibilityIdentifier("new-thread-goal")
                    Group2 {
                        Cell("Title") {
                            TextField("", text: Binding(get: { title }, set: { title = $0; titleEdited = true }))
                                .multilineTextAlignment(.trailing)
                                .accessibilityIdentifier("new-thread-title")
                        }
                        Sep()
                        PickCell(label: "Runs on", selection: $runsOn,
                                 options: [("", "Coordinator picks")] + computers.map { ($0, $0) }, id: "new-thread-runs-on")
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.bg2.ignoresSafeArea())
            .navigationTitle("New Thread")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button { dismiss() } label: { Image(systemName: "xmark") }.accessibilityLabel("Cancel")
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Start") { Task { await start() } }
                        .disabled(goal.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || busy)
                        .accessibilityIdentifier("new-thread-start")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .onAppear { focused = true }
        .onChange(of: goal) { _, g in if !titleEdited { title = Self.title(g) } }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    /// The goal's first sentence, cut to 60 characters, as the broker would name it.
    static func title(_ goal: String) -> String {
        let g = goal.trimmingCharacters(in: .whitespacesAndNewlines)
        let first = g.split(whereSeparator: { $0 == "." || $0 == "\n" }).first.map(String.init) ?? g
        return String(first.prefix(60))
    }

    private func start() async {
        busy = true
        defer { busy = false }
        let r = await model.run(.threadSpawn(.with {
            $0.fromThread = from
            $0.goal = goal.trimmingCharacters(in: .whitespacesAndNewlines)
            $0.title = title.trimmingCharacters(in: .whitespacesAndNewlines)
            if !runsOn.isEmpty { $0.needs = .with { $0.prefer = [runsOn] } }
        }))
        guard case .threadDetail(let d)? = r?.result else { return }
        model.haptic(.send)
        dismiss()
        nav.open(.thread(d.thread.id))
    }
}

/// The computer's real screen: off until you turn it on with your passkey; computer threads use it only once you
/// also let agents use it.
struct RealScreenGroup: View {
    enum Ask: Identifiable {
        case screen, agents
        var id: Self { self }
    }

    @Environment(AppModel.self) private var model
    let machine: MachineVm
    @State private var asking: Ask?

    var body: some View {
        Group2(head: "Real screen") {
            ToggleCell(label: "Show Real Screen", isOn: Binding(get: { machine.hostOn }, set: { on in
                if on { asking = .screen } else { Task { await RealScreen.set(machine, screen: false, model: model) } }
            }), id: "host-screen")
            Sep()
            ToggleCell(label: "Let Agents Use It", isOn: Binding(get: { machine.agentsOnHost }, set: { on in
                if on { asking = .agents } else { Task { await RealScreen.set(machine, agents: false, model: model) } }
            }), id: "agents-on-host")
                .disabled(!machine.hostOn)
                .opacity(machine.hostOn ? 1 : 0.4)
        }
        .region("real-screen")
        .sheet(item: $asking) { ask in RealScreenSheet(machine: machine, ask: ask) }
    }
}

/// Turning on the real screen, or agents on it, confirms with your passkey.
struct RealScreenSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let machine: MachineVm
    let ask: RealScreenGroup.Ask
    @State private var busy = false

    var body: some View {
        VStack(spacing: 20) {
            Image(systemName: ask == .screen ? "display" : "cursorarrow.motionlines")
                .font(.scaled(size: 40, weight: .regular))
                .foregroundStyle(Theme.text2)
                .padding(.top, 28)
            Text(ask == .screen ? "Turn on the real screen of \(machine.name)?" : "Let agents use the real screen of \(machine.name)?")
                .font(Theme.F.title3)
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .accessibilityIdentifier("host-sheet-title")
            Spacer(minLength: 0)
            VStack(spacing: 10) {
                Button { Task { await go() } } label: {
                    Label("Continue with Face ID", systemImage: "faceid").frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(busy)
                .accessibilityIdentifier("host-continue")
                Button { dismiss() } label: { Text("Cancel").frame(maxWidth: .infinity) }
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("host-cancel")
            }
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, 12)
        .frame(maxWidth: .infinity)
        .background(Theme.bg2.ignoresSafeArea())
        .presentationDetents([.medium])
        .sheetStyle()
    }

    private func go() async {
        busy = true
        defer { busy = false }
        let ok = await RealScreen.set(machine, screen: ask == .screen ? true : nil, agents: ask == .agents ? true : nil, model: model)
        if ok {
            model.haptic(.success)
            dismiss()
        }
    }
}

@MainActor
enum RealScreen {
    /// Flips a computer's real-screen switches.
    @discardableResult
    static func set(_ m: MachineVm, screen: Bool? = nil, agents: Bool? = nil, model: AppModel) async -> Bool {
        await stepped(.machineDecide(.with {
            $0.machine = m.id
            $0.decision = "update"
            if let screen { $0.hostScreen = screen }
            if let agents { $0.agentsOnHost = agents }
        }), model: model) != nil
    }

    /// Sends a request; when the broker wants your passkey first, confirms with it and sends again.
    static func stepped(_ req: Params, model: AppModel) async -> Response? {
        guard let client = model.client else { return nil }
        do {
            return try await client.send(req)
        } catch let error where BrokerError.needsPasskey(error) {
            do {
                try await Passkeys.stepUp(model: model)
                return try await client.send(req)
            } catch {
                model.show(error.localizedDescription)
                return nil
            }
        } catch {
            model.show(error.localizedDescription)
            return nil
        }
    }
}
