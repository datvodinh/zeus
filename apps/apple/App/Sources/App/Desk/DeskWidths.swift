import AppRules
import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var deskWidths: DeskWidths?
}

/// How wide you made the list and the pane, kept for the next start. Only what stands where it stands because of them reads
/// it: everything else in a column would be gone through at each step of its edge.
@MainActor
@Observable
final class DeskWidths {
    private(set) var list = DeskWidths.kept("listWidth") ?? DeskWidths.columns.list
    private(set) var pane = DeskWidths.kept("paneWidth") ?? DeskWidths.columns.pane
    private(set) var paneWide = DeskWidths.kept("paneWideWidth") ?? DeskWidths.columns.paneWide
    /// The width of a column while you drag its edge.
    var listDragged: Double?
    var paneDragged: Double?
    /// How wide the pane is laid out.
    var paneNow = CGFloat(DeskWidths.columns.pane)

    static var columns: DeskColumns { .of(mac: Kit.pointer) }

    private static func kept(_ key: String) -> Double? { UserDefaults.standard.object(forKey: key) as? Double }

    var drags: Bool { listDragged != nil || paneDragged != nil }
    /// How wide the room of a page was last, from the strip to the window's other edge. A page that comes knows it before it is
    /// laid out.
    @ObservationIgnored var room: CGFloat = 0
    /// How wide the pane was as it left, and it is not made narrower on its way.
    @ObservationIgnored private let left = Held<Double>()

    /// The room of the bar over the pane.
    var bar: CGFloat { paneDragged.map { CGFloat($0) } ?? paneNow }

    func beside(_ nav: Nav) -> DeskBeside {
        let pane = left(paneDragged ?? (nav.paneWide ? paneWide : pane), while: nav.paneShown)
        return DeskBeside(listed: nav.sideBeside, paned: nav.paneShown, list: listDragged ?? list, pane: pane)
    }

    /// Or its own width again.
    func keeps(list width: Double?) {
        list = width ?? Self.columns.list
        UserDefaults.standard.set(list, forKey: "listWidth")
    }

    func keeps(pane width: Double?, wide: Bool) {
        if wide {
            paneWide = width ?? Self.columns.paneWide
            UserDefaults.standard.set(paneWide, forKey: "paneWideWidth")
        } else {
            pane = width ?? Self.columns.pane
            UserDefaults.standard.set(pane, forKey: "paneWidth")
        }
    }
}
