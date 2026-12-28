import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct ScreenPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.scenePhase) private var phase
    #if os(macOS)
        @Environment(\.openWindow) private var openWindow
        @Environment(\.dismissWindow) private var dismissWindow
    #endif
    let desktop: String
    @State private var control: Control
    @State private var turning = false
    @State private var lies = false

    init(desktop: String) {
        self.desktop = desktop
        _control = State(initialValue: Control(desktop: desktop))
    }

    var body: some View {
        let fleet = client.fleet()
        let d = fleet.desktops.find(desktop)
        let m = fleet.machines.first { $0.id == d?.machine }
        let name = m?.name ?? ""
        let lost = control.on && (m?.online != true || d?.state == "off")
        ZStack {
            Theme.bg.ignoresSafeArea()
            if lost {
                Nothing("\(name) went offline", mood: .offline, size: Kit.wide ? 150 : 190, place: .middle) {
                    Button("Try Again", action: take).buttonStyle(.quiet).accessibilityIdentifier("control-retry")
                }
                .region("control-lost")
            } else if let d {
                ScreenStage(d: d, shut: d.isLocked(fleet.machines), control: control, lies: lies)
            } else if desktop.hasPrefix("run:") {
                ScreenView(run: String(desktop.dropFirst(4)), waits: "Starting the screen").zoomPan()
            } else if fleet.loaded {
                Gone(what: .screen)
            }
        }
        .onGeometryChange(for: Bool.self) {
            $0.size.width > $0.size.height
        } action: {
            lies = !Kit.wide && $0
        }
        .lower { if !Kit.wide || control.on && control.typing, let d, !lost { foot(d, shut: d.isLocked(fleet.machines)) } }
        .bar(title(name, d, lost: lost)) {
            Text(control.on ? "You have control" : d?.doing ?? "")
        } buttons: {
            if let d { if Kit.wide { if !lost { act(d, shut: d.isLocked(fleet.machines)) } } else { more(d) } }
        }
        .sheet(isPresented: $turning) { if let m { RealScreenSheet(m: m) } }
        .modifier(Watches(thread: d?.thread ?? ""))
        .task {
            guard nav.control == desktop else { return }
            nav.control = nil
            await control.take(model)
        }
        .onChange(of: control.on) { _, on in nav.driving = on }
        .onChange(of: d?.driver) { was, now in control.driver(was, now) }
        .onChange(of: phase) { _, now in control.phase(now, driver: d?.driver, model) }
        .onDisappear {
            control.handBack(model)
            nav.driving = false
            Rotation.free()
        }
        #if os(iOS)
            .persistentSystemOverlays(lies ? .hidden : .automatic)
        #endif
        .region("desktop-page")
    }

    private func title(_ name: String, _ d: DesktopVm?, lost: Bool) -> BarName {
        var title = BarName(name: control.on && !Kit.wide ? "You have control" : name, closes: true)
        if control.on, !Kit.wide { title.id = "control-status" }
        if lies { title = BarName(name: "", plain: true, closes: true) }
        guard Kit.wide, let d else { return title }
        #if os(macOS)
            // The picture of the screen begins right below the bar. Nothing scrolls there that would need a soft edge.
            title.feeds = true
            title.beside.append(
                AnyView(
                    ScreenButton(icon: "arrow.up.left.and.arrow.down.right", label: "Full Screen", id: "control-full") {
                        NSApp.keyWindow?.toggleFullScreen(nil)
                    }))
        #else
            if control.on, !lost {
                title.beside.append(AnyView(ScreenButton(icon: "keyboard", label: "Keyboard", id: "control-keyboard", action: turnKeys)))
            }
        #endif
        if !d.thread.isEmpty { title.beside.append(AnyView(more(d))) }
        return title
    }

    private func more(_ d: DesktopVm) -> some View {
        MoreMenu(id: "control-more") {
            if control.on, !Kit.wide {
                Button("Right Click") {
                    let at = control.at ?? CGPoint(x: d.pixels.width / 2, y: d.pixels.height / 2)
                    control.send(ScreenInputEvent(action: "click", x: Int(at.x), y: Int(at.y), button: "right"), model)
                }
                .accessibilityIdentifier("control-right-click")
                Button("Paste") { if let paste = ScreenInputEvent.paste { control.send(paste, model) } }.accessibilityIdentifier("control-paste")
            }
            if !Kit.wide {
                Button(lies ? "Leave Full Screen" : "Full Screen") { if lies { Rotation.free() } else { Rotation.landscape() } }
                    .accessibilityIdentifier("control-full")
            }
            if d.driver == "agent", !d.thread.isEmpty {
                Button("Picture in Picture") { float(d.thread) }.accessibilityIdentifier("frame-pip")
            }
            if !d.thread.isEmpty {
                Divider()
                Button("Open Thread") { open(d.thread) }.accessibilityIdentifier("open-thread")
                if control.on { Button("Pause Thread") { pause(d.thread) }.accessibilityIdentifier("control-pause") }
            }
        }
    }

    @ViewBuilder private func foot(_ d: DesktopVm, shut: Bool) -> some View {
        VStack(spacing: 10) {
            #if os(iOS)
                if control.on, control.typing {
                    KeyBar(keys: $control.keys) { control.send($0, model) }
                        .transition(.offset(y: 14).combined(with: .scale(scale: 0.96)).combined(with: .opacity))
                }
            #endif
            if !Kit.wide {
                HStack(spacing: 10) {
                    if control.on {
                        RoundButton("keyboard", label: "Keyboard", back: control.typing ? .main : .glass, size: 54, action: turnKeys)
                            .accessibilityIdentifier("control-keyboard")
                    }
                    act(d, shut: shut).frame(maxWidth: control.on && !lies ? .infinity : 200)
                }
                .frame(maxWidth: .infinity, alignment: lies ? .trailing : .center)
            }
        }
        .padding(.horizontal, 16)
        .modifier(AboveHome())
    }

    @ViewBuilder private func act(_ d: DesktopVm, shut: Bool) -> some View {
        let main = Kit.wide ? Capsules.main : .main.wide.tall
        if control.on {
            Button("End Control") { control.handBack(model) }.buttonStyle(main).accessibilityIdentifier("hand-back")
        } else if d.kind != "host" {
            if !d.thread.isEmpty {
                Button("Open Thread") { open(d.thread) }
                    .buttonStyle(Kit.wide ? Capsules.quiet : .quiet.wide.tall)
                    .accessibilityIdentifier("desktop-thread")
            }
        } else if shut {
            Button("Turn On") { turning = true }.buttonStyle(main).accessibilityIdentifier("desktop-turn-on")
        } else if d.state == "off" {
            Button("Open") { start(d) }.buttonStyle(main).accessibilityIdentifier("desktop-open")
        } else {
            Button("Take Control", action: take)
                .buttonStyle(main)
                .disabled(d.state != "ready")
                .accessibilityIdentifier("desktop-control")
        }
    }

    private func take() { Task { await control.take(model) } }

    private func turnKeys() { withAnimation(.travel) { control.typing.toggle() } }

    private func open(_ thread: String) { if Kit.wide { nav.open(.thread(thread)) } else { nav.returnTo(.thread(thread)) } }

    private func start(_ d: DesktopVm) {
        let params = Params.desktopOpen(
            .with {
                $0.machine = d.machine
                $0.kind = d.kind
            })
        Task { await model.run(params) }
    }

    private func pause(_ thread: String) {
        let params = Params.threadAct(
            .with {
                $0.thread = thread
                $0.action = "pause"
            })
        Task { await model.run(params) }
        control.handBack(model)
    }

    private func float(_ thread: String) {
        #if os(macOS)
            openWindow(id: MacScenes.pip, value: thread)
            dismissWindow(id: MacScenes.page, value: FullPage.screen(desktop))
        #else
            nav.pip = thread
            if nav.desk { nav.full = nil } else { nav.leave(.desktop(desktop)) }
        #endif
    }
}

private struct ScreenButton: View {
    let icon: String
    let label: String
    let id: String
    let action: () -> Void

    var body: some View {
        Button(action: action) { Image(systemName: icon) }.help(label).accessibilityLabel(label).accessibilityIdentifier(id)
    }
}

private struct Watches: ViewModifier {
    @Environment(Client.self) private var client
    let thread: String

    func body(content: Content) -> some View {
        content.task(id: thread) { await client.watching(thread.isEmpty ? [Streams.fleet] : [Streams.fleet, Streams.thread(thread)]) }
    }
}
