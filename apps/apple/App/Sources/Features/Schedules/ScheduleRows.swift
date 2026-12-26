import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

enum SlotTime {
    static var wide: CGFloat { (CGFloat(Kit.pick(74, pad: 74, mac: 58)) + (Fmt.halves() ? 14 : 0)).grown }
}

struct SlotRow<Aside: View>: View {
    let time: String
    let name: String
    let line: String
    var dim = false
    var red = false
    var id = "schedule-row"
    let action: () -> Void
    @ViewBuilder let aside: Aside

    var body: some View {
        Button(action: action) {
            HStack(spacing: 12) {
                HStack(alignment: .firstTextBaseline, spacing: 0) {
                    Text(time)
                        .words(.body)
                        .monospacedDigit()
                        .foregroundStyle(Theme.text2)
                        .frame(width: SlotTime.wide, alignment: .leading)
                    VStack(alignment: .leading, spacing: 1) {
                        Text(name).words(.strong).foregroundStyle(dim ? Theme.text2 : Theme.text).lineLimit(1)
                        Text(line).words(.sub).foregroundStyle(red ? Theme.danger : Theme.text2).lineLimit(1)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                aside
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 11)
        }
        .buttonStyle(.row)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(id)
    }
}

struct ScheduleRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let s: Schedule

    var body: some View {
        Group {
            if Kit.wide {
                Button(action: open) {
                    ThreadLines(title: Text(verbatim: s.name), line: Text(verbatim: s.repeats), centered: true, small: true) {
                        Text(s.next()).words(.small).monospacedDigit().foregroundStyle(s.isPaused ? Theme.text3 : Theme.text2)
                    }
                }
                .buttonStyle(.row(Kit.now.radius.row))
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("schedule-row")
            } else {
                SlotRow(time: time, name: s.name, line: s.state == "active" ? s.repeats : s.next(), action: open) { EmptyView() }
            }
        }
        .contextMenu { ScheduleMenu(model: model, s: s) }
    }

    private func open() { nav.open(.schedule(s.project, s.id)) }

    private var time: String {
        let rhythm = Rhythm(s.times)
        return rhythm.takesTime ? Fmt.clock(hour: rhythm.hour, minute: rhythm.minute) : Fmt.clock(s.nextRunMs)
    }
}

struct ScheduleMenu: View {
    let model: AppModel
    let s: Schedule

    var body: some View {
        if !s.waits {
            Button("Run Now") { act("run_now", "Running \(s.name)") }.accessibilityIdentifier("hold-run-now")
            if s.isPaused {
                Button("Resume") { act("resume") }.accessibilityIdentifier("hold-resume")
            } else {
                Button("Pause") { act("pause") }.accessibilityIdentifier("hold-pause")
            }
        }
    }

    private func act(_ action: String, _ said: String = "") { Task { await model.act(on: s, action, said: said) } }
}

struct ScheduleList: View {
    @Environment(Client.self) private var client
    let project: String

    var body: some View {
        let list = ScheduleStore.shared.list(project)
        Loading(ready: list != nil) {
            if let list, !list.isEmpty {
                Listed { ForEach(list, id: \.id) { ScheduleRow(s: $0) } }
                    .refreshable { await ScheduleStore.shared.load(project, client) }
                    .region("schedule-list")
            } else {
                Empty("No schedules yet", project: project, item: "mug").screen()
            }
        } skeleton: {
            ThreadBones(count: 3)
        }
        .modifier(LoadsSchedules(project: project))
    }
}
