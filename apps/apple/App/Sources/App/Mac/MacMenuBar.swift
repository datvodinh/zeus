#if os(macOS)
import AppKit
import ClientKit
import CoreFFI
import SwiftUI

/// In the menu bar (mac-spec, Menu bar and Dock): what needs you, answerable right there, then what is working with
/// its x/y and current step, and the way back to the window. This is the Mac's Follow on Lock Screen.
struct MacMenuBar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openWindow) private var openWindow

    static let product = Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? ""

    var body: some View {
        let questions = client.inbox().questions
        let working = model.allThreads().filter { $0.state == "working" }.sorted { $0.updatedMs > $1.updatedMs }
        VStack(alignment: .leading, spacing: 0) {
            if questions.isEmpty, working.isEmpty {
                VStack(spacing: 11) {
                    Mochi(state: .idle, size: 126)
                    Text("Nothing needs you").font(.mac(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                }
                .frame(maxWidth: .infinity)
                .padding(.top, 22)
                .padding(.bottom, 14)
                .accessibilityIdentifier("menubar-quiet")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        if !questions.isEmpty {
                            label("Needs you", questions.count)
                            VStack(alignment: .leading, spacing: 16) { ForEach(questions, id: \.id) { question($0) } }
                        }
                        if !working.isEmpty {
                            label("Working", working.count)
                            VStack(alignment: .leading, spacing: 16) { ForEach(working) { row($0) } }
                        }
                    }
                }
                .scrollIndicators(.never)
                .frame(maxHeight: 520)
                .fixedSize(horizontal: false, vertical: true)
            }
            Button { open() } label: {
                HStack {
                    Text("Open \(Self.product)").font(.mac(size: 16, weight: .medium)).foregroundStyle(Theme.text)
                    Spacer()
                    Text(verbatim: "\u{2318}O").font(.mac(size: 14)).foregroundStyle(Theme.text3)
                }
                .padding(.horizontal, 5)
                .frame(height: 40)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .keyboardShortcut("o")
            .padding(.top, 9)
            .accessibilityIdentifier("menubar-open")
        }
        .padding(EdgeInsets(top: 2, leading: 16, bottom: 9, trailing: 16))
        .frame(width: 432)
        .environment(\.groupFill, Color.white.opacity(0.07))
        .region("menubar")
        .task(id: model.projects.map(\.id)) {
            await client.watching([Streams.inbox, Streams.fleet] + model.projects.map { Streams.chat($0.id) })
        }
    }

    private func label(_ title: String, _ count: Int) -> some View {
        Text("\(title)\(Text(verbatim: " \u{00B7} \(count)").foregroundStyle(Theme.text3))")
            .font(.mac(size: 15, weight: .medium))
            .foregroundStyle(Theme.text2)
            .padding(.top, 18)
            .padding(.bottom, 11)
            .accessibilityAddTraits(.isHeader)
    }

    private func question(_ q: QuestionVm) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            Text([q.projectName, q.from == "coordinator" ? "" : q.threadTitle].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                .font(.mac(size: 14))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .padding(.horizontal, 5)
            QuestionPanel(q: q, from: "inbox")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("menubar-question")
    }

    private func row(_ t: ThreadVm) -> some View {
        Button { open(t) } label: {
            HStack(alignment: .top, spacing: 11) {
                MarkGlyph(mark: .running).frame(width: 20, height: 22)
                VStack(alignment: .leading, spacing: 2) {
                    HStack(alignment: .firstTextBaseline, spacing: 9) {
                        Text(t.title).font(.mac(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                        Spacer(minLength: 0)
                        OverviewTime(ms: t.updatedMs)
                    }
                    Text(ThreadWords.sub(t)).font(.mac(size: 15)).foregroundStyle(Theme.text2).lineLimit(1)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("menubar-working")
    }

    /// Brings the window forward, opening one when none is left, on a thread when one was clicked.
    private func open(_ thread: ThreadVm? = nil) {
        if let thread { nav.showThread(thread.project, thread.id) }
        NSApp.activate(ignoringOtherApps: true)
        if let window = NSApp.windows.first(where: { $0.identifier?.rawValue.hasPrefix(MacScenes.main) == true }) {
            window.makeKeyAndOrderFront(nil)
        } else {
            openWindow(id: MacScenes.main)
        }
    }
}

/// The menu bar icon: Mochi's shape as a template image, with a dot while something needs you. It also keeps the Dock
/// icon's badge on the same count, and the Inbox subscribed while no window is open.
struct MacMenuBarLabel: View {
    let model: AppModel

    var body: some View {
        let count = model.client?.inbox().needsYou ?? 0
        Image(nsImage: count > 0 ? Self.dotted : Self.plain)
            .accessibilityLabel(count > 0 ? "\(MacMenuBar.product), \(count) need you" : MacMenuBar.product)
            .task(id: model.client != nil) { await model.client?.watching([Streams.inbox]) }
            .onChange(of: count, initial: true) { _, n in NSApp.dockTile.badgeLabel = n > 0 ? "\(n)" : nil }
    }

    private static let plain = icon(dot: false)
    private static let dotted = icon(dot: true)

    /// Mochi's idle poster cropped to its figure and drawn 18 tall; the dot sits in a cleared ring at the top right.
    private static func icon(dot: Bool) -> NSImage {
        let source = Bundle.main.url(forResource: "mochi-idle", withExtension: "png").flatMap { NSImage(contentsOf: $0) }
        let image = NSImage(size: NSSize(width: 22, height: 18), flipped: false) { _ in
            let figure = NSRect(x: 2, y: 0, width: 18, height: 18)
            if let source {
                let s = source.size
                let crop = NSRect(x: s.width * 0.17, y: s.height * 0.09, width: s.width * 0.67, height: s.width * 0.67)
                source.draw(in: figure, from: crop, operation: .sourceOver, fraction: 1)
            } else {
                NSImage(systemSymbolName: "cat.fill", accessibilityDescription: nil)?.draw(in: figure)
            }
            if dot {
                NSGraphicsContext.current?.compositingOperation = .destinationOut
                NSBezierPath(ovalIn: NSRect(x: 14, y: 10, width: 9, height: 9)).fill()
                NSGraphicsContext.current?.compositingOperation = .sourceOver
                NSColor.black.setFill()
                NSBezierPath(ovalIn: NSRect(x: 15.5, y: 11.5, width: 6, height: 6)).fill()
            }
            return true
        }
        image.isTemplate = true
        return image
    }
}
#endif
