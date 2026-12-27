import AppKit
import SwiftUI

let mode = ProcessInfo.processInfo.environment["MODE"] ?? "empty"
let began = Date()
func say(_ s: String) { print(String(format: "%6.0f ", Date().timeIntervalSince(began) * 1000) + s); fflush(stdout) }

@MainActor @Observable final class Model { var side = true; var pane = false; var edge: CGFloat = 240; @ObservationIgnored var steps: [String] = [] }

final class Probe: NSView {
    var hides = false
    override func viewDidMoveToWindow() { super.viewDidMoveToWindow(); fix() }
    override func layout() { super.layout(); fix() }
    func find(_ v: NSView, _ name: String) -> [NSView] { (String(describing: type(of: v)) == name ? [v] : []) + v.subviews.flatMap { find($0, name) } }
    func fix() {
        guard let w = window, let frame = w.contentView?.superview else { return }
        if mode == "hide" { find(frame, "NSToolbarView").forEach { $0.isHidden = true } }
        for k in [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton] {
            guard let b = w.standardWindowButton(k), let s = b.superview else { continue }
            let y = s.convert(NSPoint(x: 0, y: w.frame.height - 30), from: nil).y - b.frame.height / 2
            if abs(b.frame.minY - y) > 0.25 { b.setFrameOrigin(NSPoint(x: b.frame.minX, y: y)) }
        }
    }
}
struct Look: NSViewRepresentable {
    func makeNSView(context: Context) -> Probe { let p = Probe(); probe = p; return p }
    func updateNSView(_ v: Probe, context: Context) {}
}
@MainActor var probe: Probe?

struct Round: View {
    let icon: String
    let name: String
    let act: () -> Void
    @State private var over = false
    var body: some View {
        Button { say("PRESSED \(name)"); act() } label: { Image(systemName: icon).frame(width: 28, height: 28).contentShape(Circle()).glassEffect(.regular.interactive(), in: .circle) }.buttonStyle(.plain).onHover { over = $0; if $0 { say("over \(name)") } }.background(over ? .red : .clear, in: .circle)
    }
}
struct Over: View {
    let model: Model
    var body: some View {
        let edge = model.edge
        ZStack(alignment: .topLeading) {
            Round(icon: "magnifyingglass", name: "search") {}.offset(x: edge - 72).opacity(min(1, max(0, (edge - 124) / 36))).allowsHitTesting(model.side)
            Round(icon: "sidebar.left", name: "side") { withAnimation(.spring(duration: 0.44)) { model.side.toggle() } }.offset(x: max(88, edge - 36))
            Round(icon: "sidebar.right", name: "pane") { withAnimation(.spring(duration: 0.44)) { model.pane.toggle() } }.frame(maxWidth: .infinity, alignment: .trailing).padding(.trailing, 16)
        }
        .padding(.top, 16)
        .ignoresSafeArea()
    }
}
struct Bar: View {
    let name: String
    let color: Color
    var body: some View {
        color.overlay(alignment: .top) {
            HStack { Round(icon: "star", name: name) {}; Spacer() }.padding(.leading, 200).frame(height: 60)
                .background { Color.clear.contentShape(Rectangle()).gesture(WindowDragGesture()).simultaneousGesture(TapGesture(count: 2).onEnded { say("DOUBLE") }) }
        }
        .ignoresSafeArea(edges: .top)
    }
}
struct Root: View {
    @State var model = Model()
    var body: some View {
        NavigationSplitView(columnVisibility: Binding(get: { model.side ? .all : .detailOnly }, set: { model.side = $0 != .detailOnly })) {
            Color.gray.frame(maxWidth: .infinity, maxHeight: .infinity).ignoresSafeArea()
                .navigationSplitViewColumnWidth(min: 200, ideal: 240, max: 320)
                .toolbar(removing: .sidebarToggle)
        } detail: {
            NavigationStack {
                HStack(spacing: 0) {
                    Bar(name: "page", color: .black)
                    if model.pane { Bar(name: "inpane", color: .blue).frame(width: 400).transition(.move(edge: .trailing)) }
                }
                .onGeometryChange(for: CGFloat.self) { $0.frame(in: .global).minX } action: { model.steps.append(String(format: "%.0f:%.0f", Date().timeIntervalSince(began) * 1000, $0)); model.edge = $0 }
                .toolbar { if mode != "bare" { ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1) }.sharedBackgroundVisibility(.hidden) } }
                .toolbar(removing: .title).toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
            }
        }
        .navigationSplitViewStyle(.balanced)
        .background { Look().frame(width: 0, height: 0) }
        .overlay(alignment: .top) { Over(model: model) }
        .frame(minWidth: 1000, minHeight: 640)
        .task {
            NSApp.activate(ignoringOtherApps: true)
            try? await Task.sleep(for: .seconds(3))
            guard let w = probe?.window else { say("no window"); exit(1) }
            func splits(_ v: NSView) -> [NSSplitView] { (v as? NSSplitView).map { [$0] } ?? [] + v.subviews.flatMap(splits) }
            splits(w.contentView!).first?.setPosition(240, ofDividerAt: 0); try? await Task.sleep(for: .milliseconds(600))
            say("\(mode) trusted \(AXIsProcessTrusted()) toolbar \(w.toolbar.map { "\($0.items.count)" } ?? "none") frame \(w.frame) key \(w.isKeyWindow) inset \(w.frame.height - w.contentLayoutRect.maxY)")
            say("edge now \(model.edge)"); for (n, x) in [("search", 182.0), ("side", 218), ("page", 454), ("empty", 700), ("pane", 970)] {
                let v = w.contentView?.superview?.hitTest(NSPoint(x: x, y: w.frame.height - 30))
                say("hit \(n): " + (v.map { "\(type(of: $0))".prefix(60) } ?? "nil"))
            }
            for round in 0..<0 {
                for (n, x) in [("search", 182.0), ("page", 454), ("side", model.edge - 22), ("side", 102), ("pane", 970), ("inpane", 814), ("pane", 970)] {
                    say("click \(n) \(round)"); model.steps = []
                    await click(w, x)
                    try? await Task.sleep(for: .seconds(1))
                    if n == "side" { say("edge " + model.steps.joined(separator: " ")) }
                }
            }
            if mode.hasPrefix("full") {
                w.toggleFullScreen(nil); try? await Task.sleep(for: .seconds(4))
                say("full \(w.styleMask.contains(.fullScreen)) frame \(w.frame) screen \(NSScreen.screens[0].frame) inset \(w.frame.height - w.contentLayoutRect.maxY)")
                NSApp.windows.forEach { say("window \(type(of: $0)) \($0.frame) level \($0.level.rawValue) visible \($0.isVisible) mouse \(!$0.ignoresMouseEvents)") }
                func bar() -> NSWindow? { NSApp.windows.first { "\(type(of: $0))" == "NSToolbarFullScreenWindow" } }
                func dump(_ v: NSView, _ n: Int) { say(String(repeating: "  ", count: n) + "\(type(of: v)) \(v.frame) hidden \(v.isHidden) alpha \(v.alphaValue) layer \(v.layer?.backgroundColor.map { "\($0)" } ?? "-")".prefix(230)); if n < 7 { v.subviews.forEach { dump($0, n + 1) } } }
                func up() async { for y in stride(from: 120.0, through: 0, by: -6) { move(500, y); try? await Task.sleep(for: .milliseconds(20)) }; for x in 0..<20 { move(500 + Double(x), 0); try? await Task.sleep(for: .milliseconds(50)) } }
                await up()
                if let t = bar() { say("revealed \(t.frame) opaque \(t.isOpaque) color \(String(describing: t.backgroundColor)) ignores \(t.ignoresMouseEvents)"); if let f = t.contentView?.superview { dump(f, 0) } }
                try? await Task.sleep(for: .seconds(1))
                func hide(_ v: NSView) { let n = "\(type(of: v))"; if n.contains("Background") || n.contains("VisualEffect") || n.contains("Decoration") || n.contains("Backdrop") { v.isHidden = true; say("hid \(n)") }; v.subviews.forEach(hide) }
                if let f = bar()?.contentView?.superview { hide(f) }
                bar()?.isOpaque = false; bar()?.backgroundColor = .clear
                try? await Task.sleep(for: .seconds(1)); say("frame \(bar().map { "\($0.frame)" } ?? "none")")
                say("click pane while revealed"); await click(w, w.frame.width - 30, y: 30); try? await Task.sleep(for: .seconds(1))
                say("frame after \(bar().map { "\($0.frame)" } ?? "none")")
                await up()
                say("click with monitor")
                NSEvent.addLocalMonitorForEvents(matching: [.leftMouseDown, .leftMouseUp, .leftMouseDragged]) { e in
                    guard let from = e.window, "\(type(of: from))" == "NSToolbarFullScreenWindow" else { return e }
                    let hit = from.contentView?.superview?.hitTest(e.locationInWindow)
                    say("monitor \(e.type.rawValue) hit \(hit.map { "\(type(of: $0))" } ?? "nil")")
                    if hit is NSButton { return e }
                    let at = w.convertPoint(fromScreen: from.convertPoint(toScreen: e.locationInWindow))
                    if let n = NSEvent.mouseEvent(with: e.type, location: at, modifierFlags: e.modifierFlags, timestamp: e.timestamp, windowNumber: w.windowNumber, context: nil, eventNumber: e.eventNumber, clickCount: e.clickCount, pressure: e.pressure) { w.sendEvent(n) }
                    return nil
                }
                await click(w, w.frame.width - 30, y: 30); try? await Task.sleep(for: .seconds(1))
                await up(); if let t = bar(), let f = t.contentView?.superview { say("again \(t.frame)"); dump(f, 0) }
                try? await Task.sleep(for: .seconds(1))
                exit(0)
            }
            let was = w.frame.origin
            await click(w, 700, drag: 60); try? await Task.sleep(for: .seconds(1)); say("window moved \(w.frame.origin.x - was.x)")
            await click(w, 700, count: 2); try? await Task.sleep(for: .seconds(1)); say("frame after double \(w.frame)")
            exit(0)
        }
    }
    func move(_ x: Double, _ y: Double) { CGEvent(mouseEventSource: nil, mouseType: .mouseMoved, mouseCursorPosition: CGPoint(x: x, y: y), mouseButton: .left)?.post(tap: .cghidEventTap) }
    func click(_ w: NSWindow, _ x: CGFloat, y: CGFloat = 30, drag: CGFloat = 0, count: Int = 1) async {
        let top = NSScreen.screens[0].frame.height
        var at = CGPoint(x: w.frame.minX + x, y: top - w.frame.maxY + y)
        func post(_ t: CGEventType, _ n: Int = 1) { let e = CGEvent(mouseEventSource: nil, mouseType: t, mouseCursorPosition: at, mouseButton: .left); e?.setIntegerValueField(.mouseEventClickState, value: Int64(n)); e?.post(tap: .cghidEventTap) }
        post(.mouseMoved); try? await Task.sleep(for: .milliseconds(150))
        for n in 1...count {
            post(.leftMouseDown, n); try? await Task.sleep(for: .milliseconds(60))
            if drag > 0 { for _ in 0..<12 { at.x += drag / 12; post(.leftMouseDragged); try? await Task.sleep(for: .milliseconds(16)) } }
            post(.leftMouseUp, n); try? await Task.sleep(for: .milliseconds(60))
        }
    }
}
@main struct Lab: App {
    var body: some Scene { WindowGroup { Root().modifier(Hover()) }.windowToolbarStyle(.unified(showsTitle: false)) }
}

struct Hover: ViewModifier { func body(content: Content) -> some View { content.windowToolbarFullScreenVisibility(mode == "fullhover" ? .onHover : .automatic) } }
