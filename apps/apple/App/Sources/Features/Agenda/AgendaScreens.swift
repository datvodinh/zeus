import ClientKit
import DesignSystem
import SwiftUI

/// iPhone: the Schedules tab is the Agenda over every project's schedules: what needs you first (failed runs and
/// schedules waiting for approval, as one white block), then what runs now, later today and tomorrow, with today's
/// successes folded into one line. The list button on the left pushes All Schedules.
struct SchedulesHome: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var list: [Schedule] = []
    @State private var loaded = false
    @State private var showDone = false

    var body: some View {
        let revs = model.projects.map { client.rev(Streams.schedules($0.id)) }
        Loading(ready: loaded) {
            if list.isEmpty {
                StateView(scene: .schedules, title: "No schedules yet", button: "New Schedule", buttonID: "new-schedule-zero") {
                    newSchedule()
                }
            } else {
                ScrollView {
                    agenda
                        .padding(.horizontal, Theme.S.edge)
                        .padding(.top, 4)
                        .padding(.bottom, 120)
                }
                .refreshable { await reload() }
            }
        } skeleton: {
            CellsSkeleton(groups: [2, 3])
        }
        .screen()
        .navigationTitle("Schedules")
        .inlineTitle()
        .connectionCapsule()
        .toolbar {
            if DeskLook.pointer { DeskBarCenter() }
            ToolbarItem(placement: nav.desk ? .primaryAction : .navigation) {
                Button {
                    nav.open(.allSchedules)
                } label: {
                    Image(systemName: "list.bullet")
                }
                .accessibilityLabel("All Schedules")
                .accessibilityIdentifier("all-schedules")
            }
            if nav.desk { ToolbarSpacer(.fixed, placement: .primaryAction) }
            ToolbarItem(placement: .primaryAction) {
                Button {
                    newSchedule()
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel("New Schedule")
                .accessibilityIdentifier("new-schedule")
            }
        }
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.schedules($0.id) }) }
        .task(id: revs) { await reload() }
        .task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(60))
                await reload()
            }
        }
    }

    private func newSchedule() {
        nav.newScheduleProject = ""
        nav.newSchedule = true
    }

    private func reload() async {
        if model.debugState == "cold" { return }
        if let l = await loadSchedules(client, "") {
            list = l
            loaded = true
        }
    }

    // MARK: agenda

    private struct Entry: Identifiable {
        enum Kind { case failed, waiting, running, upcoming, succeeded }
        let id: String
        let ms: Int64
        let schedule: Schedule
        var run: ScheduleRun?
        let kind: Kind
    }

    private var entries: [Entry] {
        let now = Fmt.nowMs()
        var out: [Entry] = []
        for s in list {
            if s.state == "pending_approval" {
                out.append(Entry(id: "w-\(s.id)", ms: 0, schedule: s, kind: .waiting))
            }
            if let last = s.recent.first, ["failed", "timed_out"].contains(last.state), now - last.forMs < 86_400_000 {
                out.append(Entry(id: "f-\(last.id)", ms: last.forMs, schedule: s, run: last, kind: .failed))
            }
            for r in s.recent where r.state == "running" || r.state == "queued" {
                out.append(Entry(id: "r-\(r.id)", ms: r.startedMs > 0 ? r.startedMs : r.forMs, schedule: s, run: r, kind: .running))
            }
            for r in s.recent where r.state == "succeeded" && Calendar.current.isDateInToday(Fmt.date(r.forMs)) {
                out.append(Entry(id: "s-\(r.id)", ms: r.forMs, schedule: s, run: r, kind: .succeeded))
            }
            for t in s.upcomingMs {
                out.append(Entry(id: "u-\(s.id)-\(t)", ms: t, schedule: s, kind: .upcoming))
            }
        }
        return out.sorted { $0.ms < $1.ms }
    }

    @ViewBuilder
    private var agenda: some View {
        let e = entries
        let pinned = e.filter { $0.kind == .failed || $0.kind == .waiting }
        let running = e.filter { $0.kind == .running }
        let done = e.filter { $0.kind == .succeeded }.reversed()
        let cal = Calendar.current
        let today = e.filter { $0.kind == .upcoming && cal.isDateInToday(Fmt.date($0.ms)) }
        let tomorrow = e.filter { $0.kind == .upcoming && cal.isDateInTomorrow(Fmt.date($0.ms)) }
        VStack(alignment: .leading, spacing: 22) {
            if !pinned.isEmpty {
                VStack(spacing: 0) {
                    ForEach(Array(pinned.enumerated()), id: \.element.id) { i, x in
                        if i > 0 { Rectangle().fill(Theme.onAccent.opacity(0.1)).frame(height: 0.5).padding(.leading, 74) }
                        pinnedRow(x)
                    }
                }
                .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.accent))
                .region("agenda-pinned")
            }
            if !done.isEmpty {
                Button {
                    withAnimation(.settle) { showDone.toggle() }
                } label: {
                    HStack(spacing: 8) {
                        MarkGlyph(mark: .done)
                        Text("\(done.count) earlier run\(done.count == 1 ? "" : "s") succeeded")
                        Spacer()
                        Image(systemName: showDone ? "chevron.up" : "chevron.down").font(.scaled(size: 13, weight: .semibold))
                            .foregroundStyle(Theme.text3)
                    }
                    .font(Theme.F.status)
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 4)
                    .frame(minHeight: 44)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("earlier-runs")
                if showDone { group(nil, Array(done)) }
            }
            group("Now", running)
            group("Later today", today)
            group("Tomorrow", tomorrow)
            if running.isEmpty, today.isEmpty, tomorrow.isEmpty, pinned.isEmpty {
                Text("Nothing runs today or tomorrow")
                    .font(Theme.F.status)
                    .foregroundStyle(Theme.text2)
                    .frame(maxWidth: .infinity)
                    .padding(.top, 30)
            }
        }
        .region("agenda")
    }

    @ViewBuilder
    private func group(_ head: String?, _ rows: [Entry]) -> some View {
        if !rows.isEmpty {
            Group2(head: head) {
                ForEach(Array(rows.enumerated()), id: \.element.id) { i, x in
                    if i > 0 { Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, 74) }
                    row(x)
                }
            }
        }
    }

    private func projectName(_ s: Schedule) -> String { model.project(s.project)?.name ?? "" }

    private func row(_ x: Entry) -> some View {
        let s = x.schedule
        let sub: String
        switch x.kind {
        case .running: sub = "Running\(x.run.map { $0.machineName.isEmpty ? "" : " \u{00B7} \($0.machineName)" } ?? "")"
        case .succeeded: sub = "Succeeded\(x.run.map { $0.duration.isEmpty ? "" : " \u{00B7} \($0.duration)" } ?? "")"
        default: sub = [projectName(s), s.label].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
        }
        return Button {
            open(x)
        } label: {
            HStack(alignment: .firstTextBaseline, spacing: 0) {
                Text(Fmt.clock(x.ms))
                    .font(Theme.F.agendaTime)
                    .monospacedDigit()
                    .foregroundStyle(x.kind == .succeeded ? Theme.text2 : Theme.text)
                    .frame(width: CGFloat(64).grown, alignment: .leading)
                VStack(alignment: .leading, spacing: 2) {
                    Text(s.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    StatusWords(x.kind == .running ? .running : x.kind == .succeeded ? .done : .none, Theme.timed(sub, 14))
                }
                Spacer(minLength: 8)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(minHeight: Theme.S.cellHeight)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agenda-row")
    }

    private func pinnedRow(_ x: Entry) -> some View {
        let s = x.schedule
        let failed = x.kind == .failed
        let why = x.run.map { r in r.state == "timed_out" ? "timed out" : r.exitCode != 0 ? "exit \(r.exitCode)" : "failed" } ?? ""
        return VStack(alignment: .leading, spacing: 10) {
            Button {
                open(x)
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 0) {
                    Text(failed ? Fmt.clock(x.ms) : "\u{2014}")
                        .font(Theme.F.agendaTime)
                        .monospacedDigit()
                        .frame(width: CGFloat(64).grown, alignment: .leading)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(s.name).font(Theme.F.name).lineLimit(1)
                        HStack(spacing: 6) {
                            if failed { MarkGlyph(mark: .failed) }
                            Text(failed ? "Failed \u{00B7} \(why)" : "Asks a question \u{00B7} \(projectName(s))")
                                .font(Theme.F.status)
                                .foregroundStyle(Theme.onAccent.opacity(0.85))
                                .lineLimit(1)
                        }
                    }
                    Spacer(minLength: 8)
                    Image(systemName: "chevron.right")
                        .font(.scaled(size: 14, weight: .semibold))
                        .foregroundStyle(Theme.onAccent.opacity(0.85))
                }
                .foregroundStyle(Theme.onAccent)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if failed {
                Button("Run Again") { Task { await act(s, "run_now") } }
                    .buttonStyle(PillButtonStyle(kind: .onWhite))
                    .padding(.leading, CGFloat(64).grown)
                    .accessibilityIdentifier("run-again")
            }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
        .accessibilityIdentifier(failed ? "agenda-failed" : "agenda-waiting")
    }

    private func open(_ x: Entry) {
        let s = x.schedule
        if let r = x.run, s.kind == "agent", !r.thread.isEmpty, x.kind != .failed {
            nav.open(.thread(r.thread))
        } else {
            nav.open(.schedule(s.project, s.id))
        }
    }

    private func act(_ s: Schedule, _ action: String) async {
        if await model.run(
            .scheduleAct(
                .with {
                    $0.id = s.id
                    $0.action = action
                })) != nil
        {
            model.show(action == "run_now" ? "Running \(s.name)" : "Done")
            await reload()
        }
    }
}

/// Every schedule, grouped by project, pushed from the Agenda's list button.
struct AllSchedulesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var list: [Schedule] = []
    @State private var loaded = false

    var body: some View {
        let revs = model.projects.map { client.rev(Streams.schedules($0.id)) }
        let byProject = Dictionary(grouping: list, by: \.project)
        let order = model.projects.map(\.id).filter { byProject[$0] != nil } + byProject.keys.filter { k in !model.projects.contains { $0.id == k } }.sorted()
        Loading(ready: loaded) {
            if list.isEmpty {
                StateView(scene: .schedules, title: "No schedules yet")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 22) {
                        ForEach(order, id: \.self) { p in
                            Group2(head: model.project(p)?.name ?? "Project") {
                                ForEach(Array((byProject[p] ?? []).enumerated()), id: \.element.id) { i, s in
                                    if i > 0 { Sep() }
                                    ScheduleRow(schedule: s)
                                }
                            }
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 4)
                    .padding(.bottom, 120)
                    .region("schedules-all")
                }
                .refreshable { await reload() }
            }
        } skeleton: {
            CellsSkeleton(groups: [2, 3])
        }
        .screen()
        .navigationTitle("All Schedules")
        .inlineTitle()
        .connectionCapsule()
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    nav.newScheduleProject = ""
                    nav.newSchedule = true
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel("New Schedule")
                .accessibilityIdentifier("new-schedule")
            }
        }
        .task(id: revs) { await reload() }
    }

    private func reload() async {
        if model.debugState == "cold" { return }
        if let l = await loadSchedules(client, "") {
            list = l
            loaded = true
        }
    }
}

/// A schedule in a list: the name, then its glyph and next run or state. Held, it offers Run Now and Pause or Resume.
struct ScheduleRow: View {
    @Environment(Nav.self) private var nav
    @Environment(AppModel.self) private var model
    @Environment(\.groupFill) private var fill
    let schedule: Schedule

    var body: some View {
        let s = schedule
        let mark: Mark =
            s.state == "paused"
            ? .paused
            : s.state == "pending_approval"
                ? .needsYou
                : s.lastState == "failed" ? .failed : .scheduled
        let words =
            s.state == "paused"
            ? s.pausedWords
            : s.state == "pending_approval"
                ? "Waiting for approval"
                : s.lastState == "failed"
                    ? "Failed \u{00B7} next \(Fmt.dayTime(s.nextRunMs))"
                    : s.nextRunMs > 0 ? "Next run \(Fmt.dayTime(s.nextRunMs))" : s.label
        Button {
            nav.open(.schedule(s.project, s.id))
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(s.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    StatusWords(mark, Theme.timed(words, 14))
                }
                Spacer(minLength: 8)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(minHeight: Theme.S.cellHeight)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .background(fill ?? Theme.group)
        .contextMenu {
            Button("Run Now", systemImage: "play") { act("run_now", done: "Running \(s.name)") }
                .accessibilityIdentifier("hold-run-now")
            if s.state == "paused" {
                Button("Resume", systemImage: "arrow.clockwise") { act("resume", done: "Resumed") }
                    .accessibilityIdentifier("hold-resume")
            } else {
                Button("Pause", systemImage: "pause") { act("pause", done: "Paused") }
                    .accessibilityIdentifier("hold-pause")
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("schedule-row")
    }

    private func act(_ action: String, done: String) {
        let id = schedule.id
        Task {
            if await model.run(
                .scheduleAct(
                    .with {
                        $0.id = id
                        $0.action = action
                    })) != nil
            {
                model.show(done)
            }
        }
    }
}

/// The last 14 runs as capsule bars in a 64 pt card, oldest on the left: failures white, the rest raised2; empty
/// slots on the plain raised fill.
struct RunHistory: View {
    let runs: [ScheduleRun]

    var body: some View {
        let last = Array(runs.prefix(14).reversed())
        HStack(spacing: 5) {
            ForEach(0..<14, id: \.self) { i in
                let r: ScheduleRun? = i < 14 - last.count ? nil : last[i - (14 - last.count)]
                Capsule()
                    .fill(r.map { ["failed", "timed_out"].contains($0.state) } == true ? Theme.accent : Theme.bg4)
                    .frame(maxWidth: .infinity)
                    .frame(height: 32)
            }
        }
        .padding(.horizontal, 16)
        .frame(height: 64)
        .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
        .accessibilityElement()
        .accessibilityLabel("\(last.filter { ["failed", "timed_out"].contains($0.state) }.count) of the last \(last.count) runs failed")
        .accessibilityIdentifier("run-history")
    }
}
