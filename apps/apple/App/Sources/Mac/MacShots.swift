#if os(macOS) && DEBUG
import AppKit
import ClientKit
import SwiftUI

/// Design-review pictures of the Mac app, taken without touching the Mac's screen, mouse or keyboard.
///
/// `e2e/apple/mac-shots.py` seeds a broker and launches the Debug app with `E2E_MAC_SHOTS=1`. The app then runs as
/// an accessory (no Dock icon, never active), keeps every window fully transparent and out of the mouse's way, walks
/// through the boards by setting `Nav`, and draws each window into a PNG (`cacheDisplay`, sheets composited on top).
/// Pictures land in the sandbox's temporary folder, which it prints as `MACSHOTS_DIR <path>`; it prints
/// `MACSHOTS_DONE` and quits when finished.
///
/// Drawing a window this way skips backdrop blur, so glass (sidebar, toolbar capsules) shows its tint without the
/// blur of what is behind it. Layout, type, color and spacing are exact.
@MainActor
enum MacShots {
    static var on: Bool { ProcessInfo.processInfo.environment["E2E_MAC_SHOTS"] == "1" }

    /// The window size of the boards (a 1360 × 820 window on a 1440 × 900 screen).
    static let size = NSSize(width: 1360, height: 820)

    private static var hider: NSObjectProtocol?

    /// Called from `applicationWillFinishLaunching` (before any window exists): no Dock icon, no activation, every
    /// window hidden as soon as it exists. Not from `App.init`: creating the application that early makes AppKit look
    /// for a main storyboard.
    static func prepare() {
        guard on else { return }
        NSApp.setActivationPolicy(.accessory)
        hider = NotificationCenter.default.addObserver(
            forName: NSApplication.didUpdateNotification, object: nil, queue: .main
        ) { _ in
            MainActor.assumeIsolated { hideAll() }
        }
    }

    private static func hideAll() {
        for w in NSApp.windows where w.alphaValue != 0 || !w.ignoresMouseEvents {
            w.alphaValue = 0
            w.ignoresMouseEvents = true
            w.hasShadow = false
        }
    }

    private static func log(_ s: String) {
        print(s)
        fflush(stdout)
    }

    private static var out: URL {
        FileManager.default.temporaryDirectory.appending(path: "mac-shots", directoryHint: .isDirectory)
    }

    static func run(model: AppModel, nav: Nav) async {
        guard on else { return }
        try? FileManager.default.removeItem(at: out)
        try? FileManager.default.createDirectory(at: out, withIntermediateDirectories: true)
        log("MACSHOTS_DIR \(out.path)")
        defer {
            log("MACSHOTS_DONE")
            NSApp.terminate(nil)
        }
        guard await until(60, { model.client != nil && !model.projects.isEmpty }), let client = model.client else {
            log("MACSHOTS_FAIL not signed in, or no projects (phase \(model.phase))")
            return
        }
        guard let win = mainWindow() else {
            log("MACSHOTS_FAIL no window")
            return
        }
        win.setContentSize(size)
        let project = model.projects.first { $0.name == "Billing web" } ?? model.projects[0]
        let p = project.id
        let watch = Task { await client.watching([Streams.chat(p), Streams.inbox, Streams.fleet]) }
        defer { watch.cancel() }
        _ = await until(20) { !client.threads(p).isEmpty && !client.inbox().pending.isEmpty }

        await shot("Chat", win) { nav.select(.chat(p)) }
        await shot("Threads", win) { nav.select(.threads(p)) }
        await shot("Schedules", win) { nav.select(.schedules(p)) }
        await shot("Library", win) { nav.select(.library(p)) }

        // Threads by state, from the seed: one working, one waiting for an approval, one done.
        let threads = client.threads(p)
        for (board, states) in [("ThreadWork", ["working"]), ("ThreadWaiting", ["needs_you"]),
                                ("ThreadDone", ["done", "review_ready"])] {
            if let t = threads.first(where: { states.contains($0.state) }) ?? threads.first {
                await shot(board, win, wait: 2) {
                    nav.select(.chat(p))
                    nav.open(.thread(t.id))
                }
            }
        }
        if let t = threads.first(where: { $0.state == "working" }) ?? threads.first {
            await shot("Thread", win, wait: 2) {
                nav.select(.chat(p))
                nav.open(.thread(t.id))
            }
        }

        await shot("Approvals", win) { nav.select(.inbox) }
        if let a = client.inbox().pending.first {
            await shot("ApprovalDetail", win) { nav.open(.approval(a.id)) }
        }
        await shot("Computers", win) { nav.select(.machines) }
        if let m = client.fleet().machines.first {
            await shot("Computer", win) {
                nav.select(.machines)
                nav.open(.machine(m.id))
            }
        }
        await shot("Agents", win) { nav.select(.agents) }
        await shot("Credentials", win) { nav.select(.credentials) }
        await shot("Find", win) { nav.select(.search) }

        nav.select(.chat(p))
        await shot("NewProject", win) { nav.newProject = true }
        nav.newProject = false
        try? await Task.sleep(for: .milliseconds(600))

        await settings(model: model, nav: nav)
    }

    /// Settings is its own window on the Mac; the shot hosts the same screen in a window of its usual size.
    private static func settings(model: AppModel, nav: Nav) async {
        let host = NSHostingController(rootView:
            SettingsScreen()
                .environment(model)
                .environment(nav)
                .preferredColorScheme(.dark)
                .frame(width: 720, height: 560)
        )
        let w = NSWindow(contentViewController: host)
        w.styleMask = [.titled, .closable, .fullSizeContentView]
        w.title = "Settings"
        w.alphaValue = 0
        w.ignoresMouseEvents = true
        w.orderFront(nil)
        await shot("Settings", w, wait: 1.5) {}
        w.close()
    }

    private static func mainWindow() -> NSWindow? {
        NSApp.windows.first { $0.canBecomeMain && $0.contentView != nil && !($0 is NSPanel) }
    }

    private static func until(_ seconds: Double, _ f: () -> Bool) async -> Bool {
        let end = Date().addingTimeInterval(seconds)
        while Date() < end {
            if f() { return true }
            try? await Task.sleep(for: .milliseconds(100))
        }
        return f()
    }

    private static func shot(_ board: String, _ w: NSWindow, wait: Double = 1.2, _ go: () -> Void) async {
        go()
        try? await Task.sleep(for: .seconds(wait))
        hideAll()
        guard let png = picture(w) else {
            log("MACSHOTS_FAIL \(board)")
            return
        }
        let url = out.appending(path: "D\(board).png")
        do {
            try png.write(to: url)
            log("MACSHOTS_SHOT D\(board)")
        } catch {
            log("MACSHOTS_FAIL \(board) \(error)")
        }
    }

    /// The window with its title bar and toolbar, and an attached sheet drawn where it sits.
    private static func picture(_ w: NSWindow) -> Data? {
        guard let frame = draw(w) else { return nil }
        guard let sheet = w.attachedSheet ?? w.sheets.first, let top = draw(sheet) else {
            return frame.representation(using: .png, properties: [:])
        }
        let scale = CGFloat(frame.pixelsWide) / w.frame.width
        let size = NSSize(width: frame.pixelsWide, height: frame.pixelsHigh)
        guard let out = NSBitmapImageRep(
            bitmapDataPlanes: nil, pixelsWide: frame.pixelsWide, pixelsHigh: frame.pixelsHigh,
            bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
            colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0
        ), let ctx = NSGraphicsContext(bitmapImageRep: out) else { return nil }
        NSGraphicsContext.saveGraphicsState()
        NSGraphicsContext.current = ctx
        frame.draw(in: NSRect(origin: .zero, size: size))
        let x = (sheet.frame.minX - w.frame.minX) * scale
        let y = (sheet.frame.minY - w.frame.minY) * scale
        top.draw(in: NSRect(x: x, y: y, width: sheet.frame.width * scale, height: sheet.frame.height * scale))
        NSGraphicsContext.restoreGraphicsState()
        return out.representation(using: .png, properties: [:])
    }

    private static func draw(_ w: NSWindow) -> NSBitmapImageRep? {
        guard let v = w.contentView?.superview ?? w.contentView else { return nil }
        v.layoutSubtreeIfNeeded()
        v.displayIfNeeded()
        guard let rep = v.bitmapImageRepForCachingDisplay(in: v.bounds) else { return nil }
        v.cacheDisplay(in: v.bounds, to: rep)
        return rep
    }
}
#endif
