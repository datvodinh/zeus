import AppKit
import SwiftUI

let kind = ProcessInfo.processInfo.environment["LIST"] ?? "hosted"
let words = "The first listener disables the button, so the second press is dropped before it reaches the form. I moved the check into the handler and kept the button live until the answer is back. "

struct Row: View {
    let n: Int
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Message \(n)").fontWeight(.semibold)
            Text(String(repeating: words, count: 1 + n % 4)).lineSpacing(3)
            if n % 5 == 0 {
                Text((0..<8).map { "let value\($0) = compute(\($0), with: options)" }.joined(separator: "\n"))
                    .font(.system(size: 12, design: .monospaced)).padding(10).background(.black.opacity(0.25), in: .rect(cornerRadius: 10))
            }
        }
        .font(.system(size: 14)).padding(14).frame(maxWidth: 660, alignment: .leading)
        .background(Color(white: 0.17), in: .rect(cornerRadius: 18))
    }
}

struct Rows: View {
    var body: some View { ForEach(0..<90, id: \.self) { Row(n: $0) } }
}

final class Smooth: NSScrollView {
    override class var isCompatibleWithResponsiveScrolling: Bool { true }
}

final class Upright: NSClipView { override var isFlipped: Bool { true } }

final class Table: NSObject, NSTableViewDataSource, NSTableViewDelegate {
    func numberOfRows(in tableView: NSTableView) -> Int { 90 }
    func tableView(_ t: NSTableView, viewFor c: NSTableColumn?, row: Int) -> NSView? { NSHostingView(rootView: Row(n: row).padding(.vertical, 7).frame(maxWidth: .infinity)) }
}

@MainActor
final class Bench: NSObject, NSApplicationDelegate {
    var window: NSWindow?
    let rows = Table()

    func applicationDidFinishLaunching(_ note: Notification) {
        let w = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 1512, height: 949), styleMask: [.titled, .closable, .resizable], backing: .buffered, defer: false)
        w.title = "Bench \(kind)"
        w.contentView = content()
        window = w
        w.orderBack(nil)
    }

    func content() -> NSView {
        switch kind {
        case "lazy": return NSHostingView(rootView: ScrollView { LazyVStack(spacing: 14) { Rows() }.frame(maxWidth: .infinity) })
        case "eager": return NSHostingView(rootView: ScrollView { VStack(spacing: 14) { Rows() }.frame(maxWidth: .infinity) })
        case "table":
            let scroll = Smooth()
            let table = NSTableView()
            table.addTableColumn(NSTableColumn(identifier: .init("row")))
            table.headerView = nil
            table.style = .plain
            table.usesAutomaticRowHeights = true
            table.backgroundColor = .clear
            table.columnAutoresizingStyle = .uniformColumnAutoresizingStyle
            table.dataSource = rows
            table.delegate = rows
            scroll.documentView = table
            scroll.hasVerticalScroller = true
            scroll.drawsBackground = false
            return scroll
        default:
            let scroll = Smooth()
            scroll.contentView = Upright()
            let all = NSHostingView(rootView: VStack(spacing: 14) { Rows() }.frame(maxWidth: .infinity))
            all.translatesAutoresizingMaskIntoConstraints = false
            scroll.documentView = all
            scroll.hasVerticalScroller = true
            scroll.drawsBackground = false
            NSLayoutConstraint.activate([
                all.leadingAnchor.constraint(equalTo: scroll.contentView.leadingAnchor), all.trailingAnchor.constraint(equalTo: scroll.contentView.trailingAnchor),
                all.topAnchor.constraint(equalTo: scroll.contentView.topAnchor),
            ])
            return scroll
        }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
app.appearance = NSAppearance(named: .darkAqua)
let bench = Bench()
app.delegate = bench
app.run()
