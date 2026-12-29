import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct AgendaTable: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let list: [Schedule]
    let now: Int64
    @Environment(\.pageRoom) private var room
    @State private var measured: CGFloat?

    private var width: CGFloat { measured ?? room?.wide ?? 900 }
    private var day: Bool { width >= 600 }
    private var repeats: Bool { width >= 732 }
    private var next: CGFloat { Fmt.halves() ? Kit.pick(132, pad: 152, mac: 132) : Kit.pick(108, pad: 124, mac: 108) }
    private static let titles: CGFloat = 26
    private var columns: Columns {
        Columns(widths: [.part(1)] + (day ? [.part(1.7)] : []) + [.fixed(next)] + (repeats ? [.fixed(96)] : []))
    }

    var body: some View {
        ScrollView {
            VStack(spacing: 0) {
                head
                LazyVStack(spacing: 0) { ForEach(list, id: \.id) { row($0) } }
            }
            .padding(.horizontal, Kit.tileEdge)
            .padding(.top, Kit.paneTop - (Self.titles - Role.small.line) / 2 - Role.small.above)
            .padding(.bottom, 40)
        }
        .modifier(KeepsScroll(page: "agenda"))
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            measured = $0
        }
        .refreshable { await ScheduleStore.shared.load("", client) }
    }

    private var head: some View {
        columns {
            Text("Name")
            if day { HourMarks(at: DayMark.part(now), now: now) }
            Text("Next")
            if repeats { Text("Repeats") }
        }
        .words(.small, .semibold)
        .foregroundStyle(Theme.text3)
        .padding(.horizontal, Kit.tileSide)
        .frame(height: Self.titles)
        .accessibilityHidden(true)
    }

    private func row(_ s: Schedule) -> some View {
        let live = s.recent.contains(where: \.isLive)
        return Button {
            nav.open(.schedule(s.project, s.id))
        } label: {
            columns {
                HStack(spacing: 12) {
                    Face(model.look(s.project), mood: live ? .work : nil, size: 28)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(s.name).words(.strong).foregroundStyle(Theme.text)
                        Text(model.project(s.project)?.name ?? "").words(.small).foregroundStyle(Theme.text2)
                    }
                    .lineLimit(1)
                }
                if day { DayTrack(marks: DayMark.marks(s.inAgenda, now: now), at: DayMark.part(now)) }
                Text(s.next(now: now)).words(.body).monospacedDigit().foregroundStyle(s.isPaused ? Theme.text3 : Theme.text).lineLimit(1)
                if repeats { Text(s.repeats).words(.body).foregroundStyle(Theme.text2).lineLimit(1) }
            }
            .padding(.horizontal, Kit.tileSide)
            .frame(height: CGFloat(Kit.pick(48, pad: 54, mac: 48)).grown)
        }
        .buttonStyle(.row(Kit.now.radius.row, on: nav.top(.schedule(s.project, s.id))))
        .contextMenu { ScheduleMenu(model: model, s: s) }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agenda-row")
    }
}

private struct HourMarks: View {
    let at: Double
    let now: Int64

    var body: some View {
        GeometryReader { box in
            ForEach([0, 6, 12, 18], id: \.self) { hour in
                let part = Double(hour) / 24
                if abs(part - at) * box.size.width >= (Fmt.halves() ? 38 : 32) {
                    Text("\(Fmt.hourMark(hour))")
                        .fontWeight(.medium)
                        .fixedSize()
                        .position(x: hour == 0 ? 4 : box.size.width * part, y: box.size.height / 2)
                }
            }
            Text(Fmt.clock(now))
                .foregroundStyle(Theme.text)
                .fixedSize()
                .position(x: min(box.size.width * at, box.size.width - (Fmt.halves() ? 26 : 16)), y: box.size.height / 2)
        }
        .monospacedDigit()
        .frame(height: 16)
    }
}

private struct DayTrack: View {
    private static let over: CGFloat = 5

    let marks: [DayMark]
    let at: Double

    var body: some View {
        Canvas { context, size in
            let day = CGRect(x: Self.over, y: 0, width: size.width - 2 * Self.over, height: size.height)
            let line = CGRect(x: day.minX + day.width * at - 0.75, y: 0, width: 1.5, height: day.height)
            context.fill(Path(line), with: .color(Theme.text))
            for mark in marks { draw(mark, context, day) }
        }
        .padding(.horizontal, -Self.over)
        .frame(maxHeight: .infinity)
        .accessibilityHidden(true)
    }

    private func draw(_ mark: DayMark, _ context: GraphicsContext, _ day: CGRect) {
        let side: CGFloat = mark.kind == .bad || mark.kind == .next ? 9 : 7
        let dot = CGRect(x: day.minX + day.width * mark.at - side / 2, y: (day.height - side) / 2, width: side, height: side)
        switch mark.kind {
        case .done: context.fill(Path(ellipseIn: dot), with: .color(Theme.text2))
        case .bad: context.fill(Path(ellipseIn: dot), with: .color(Theme.danger))
        case .next: context.stroke(Path(ellipseIn: dot.insetBy(dx: 0.75, dy: 0.75)), with: .color(Theme.text), lineWidth: 1.5)
        case .later:
            context.stroke(Path(ellipseIn: dot.insetBy(dx: 0.625, dy: 0.625)), with: .color(Theme.text3.opacity(0.75)), lineWidth: 1.25)
        }
    }
}
