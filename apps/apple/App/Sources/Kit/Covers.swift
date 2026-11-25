import ClientKit
import Components
import CoreFFI
import SwiftUI
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

/// Thread covers: the still the broker keeps of each thread's screen (`GET /v1/threads/{id}/cover`, a new one every
/// 30 s while the thread runs). Fetched with the session cookie, revalidated with If-Modified-Since, kept in memory.
@MainActor
@Observable
final class Covers {
    static let shared = Covers()
    private(set) var images: [String: PlatformImage] = [:]
    @ObservationIgnored private var fetched: [String: Date] = [:]
    @ObservationIgnored private var modified: [String: String] = [:]

    func load(_ thread: String, base: URL) async {
        if let t = fetched[thread], Date().timeIntervalSince(t) < 25 { return }
        fetched[thread] = Date()
        var req = URLRequest(url: base.appending(path: "v1/threads/\(thread)/cover"))
        if let cookies = HTTPCookieStorage.shared.cookies(for: base) {
            for (k, v) in HTTPCookie.requestHeaderFields(with: cookies) { req.setValue(v, forHTTPHeaderField: k) }
        }
        if let m = modified[thread] { req.setValue(m, forHTTPHeaderField: "If-Modified-Since") }
        guard let (data, resp) = try? await URLSession.shared.data(for: req),
              let h = resp as? HTTPURLResponse, h.statusCode == 200,
              let img = PlatformImage(data: data) else { return }
        modified[thread] = h.value(forHTTPHeaderField: "Last-Modified")
        images[thread] = img
    }
}

/// A thread's cover: its still, cropped to fill from the top left; a code thread's last terminal lines; otherwise the
/// project's monochrome mark. It refreshes every 30 s while on screen and the thread runs.
struct CoverImage: View {
    @Environment(Client.self) private var client
    let thread: ThreadVm?
    /// The name whose initial stands in when there has never been a picture.
    var name = ""
    var radius: CGFloat = Theme.R.card

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        ZStack(alignment: .topLeading) {
            shape.fill(Theme.bg3)
            if let t = thread, let img = Covers.shared.images[t.id] {
                GeometryReader { g in
                    Image(platform: img)
                        .resizable()
                        .aspectRatio(contentMode: .fill)
                        .frame(width: g.size.width, height: g.size.height, alignment: .topLeading)
                        .clipped()
                }
                .accessibilityIdentifier("cover-image")
            } else if let t = thread, case let term = Feed.lastTerminal(client.thread(t.id)), !term.caption.isEmpty {
                VStack(alignment: .leading, spacing: 3) {
                    ForEach(Array(([term.caption] + term.lines).prefix(6).enumerated()), id: \.offset) { i, l in
                        Text(l)
                            .font(Theme.mono(10))
                            .foregroundStyle(i == 0 ? Theme.text : Theme.text2)
                            .lineLimit(1)
                    }
                }
                .padding(12)
            } else {
                MonoMark(name: name)
            }
        }
        .clipShape(shape)
        .task(id: thread?.id ?? "") {
            guard let t = thread else { return }
            while !Task.isCancelled {
                await Covers.shared.load(t.id, base: client.base)
                guard t.state == "working" else { return }
                try? await Task.sleep(for: .seconds(30))
            }
        }
    }
}

/// What stands in for a picture that never was: the name's initial, 34 pt semibold in text2 (smaller in a small
/// tile), on the raised fill. Never a stock symbol.
struct MonoMark: View {
    let name: String

    var body: some View {
        GeometryReader { g in
            Text(String(name.trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                .font(.scaled(size: min(34, g.size.height * 0.45), weight: .semibold))
                .foregroundStyle(Theme.text2)
                .frame(width: g.size.width, height: g.size.height)
        }
        .background(Theme.bg3)
        .accessibilityHidden(true)
    }
}

/// What a project's cover says, from its threads, its approvals and its schedules.
struct ProjectStatus {
    enum Kind: Int { case needsYou, running, scheduled, done, idle }
    var kind: Kind
    var line: String
    var lead: ThreadVm?
    var asks: [ApprovalVm] = []

    @MainActor
    static func of(_ p: Project, threads: [ThreadVm], asks: [ApprovalVm], next: Int64?) -> ProjectStatus {
        let needs = threads.filter { $0.state == "needs_you" }
        let running = threads.filter { $0.state == "working" }
        let recent = threads.max { $0.updatedMs < $1.updatedMs }
        if !asks.isEmpty || !needs.isEmpty {
            let lead = needs.first { t in asks.contains { $0.thread == t.id } } ?? needs.first ?? running.first ?? recent
            let n = max(asks.count, needs.count)
            return ProjectStatus(kind: .needsYou, line: n == 1 ? "Needs you" : "\(n) need you", lead: lead, asks: asks)
        }
        if !running.isEmpty {
            let lead = running.first { $0.inTurn } ?? running.first
            return ProjectStatus(kind: .running, line: "\(running.count) running", lead: lead)
        }
        if let next, next > 0 {
            return ProjectStatus(kind: .scheduled, line: "Next run \(Fmt.clock(next))", lead: recent)
        }
        if let d = threads.filter({ $0.state == "done" || $0.state == "review_ready" }).max(by: { $0.updatedMs < $1.updatedMs }),
           Fmt.nowMs() - d.updatedMs < 86_400_000 {
            return ProjectStatus(kind: .done, line: "Done \(Fmt.clock(d.updatedMs))", lead: d)
        }
        if let f = threads.first(where: { $0.state == "failed" }) {
            return ProjectStatus(kind: .done, line: "Failed \u{00B7} \(f.reason.isEmpty ? f.title : f.reason)", lead: f)
        }
        let last = max(recent?.updatedMs ?? 0, p.createdMs)
        let days = Int((Fmt.nowMs() - last) / 86_400_000)
        return ProjectStatus(kind: .idle, line: days >= 1 ? "Quiet for \(days) day\(days == 1 ? "" : "s")" : "Quiet today", lead: recent)
    }

    var mark: Mark {
        switch kind {
        case .needsYou: .needsYou
        case .running: .running
        case .scheduled: .scheduled
        case .done: lead?.state == "failed" ? .failed : .done
        case .idle: .none
        }
    }
}

/// A project in the Projects grid: the 112 pt cover, then the name and the status. A project that needs you is the
/// white block instead: the amount or meta in mono, the ask, and a count badge. Idle and scheduled covers sit at 45%.
struct ProjectCover: View {
    @Environment(Nav.self) private var nav
    let project: Project
    let status: ProjectStatus
    @Environment(\.coverZoom) private var zoom

    var body: some View {
        Button {
            nav.open(.chat(project.id))
        } label: {
            VStack(alignment: .leading, spacing: 0) {
                if status.kind == .needsYou {
                    needsYou
                } else {
                    CoverImage(thread: status.lead, name: project.name)
                        .frame(height: Theme.coverHeight)
                        .opacity(status.kind == .idle || status.kind == .scheduled ? 0.45 : 1)
                }
                Text(project.name)
                    .font(Theme.F.name)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .padding(.top, 9)
                StatusWords(status.mark, status.line)
                    .padding(.top, 2)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .modifier(ZoomSource(id: project.id, ns: zoom))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("project-card")
    }

    private var needsYou: some View {
        let a = status.asks.first
        let meta = a.map { $0.amount ?? ($0.isMono ? $0.actionText : $0.threadTitle) } ?? status.lead?.title ?? ""
        let ask = a.map { $0.amount != nil ? $0.actionText : ($0.isMono ? ($0.consequence.isEmpty ? "Approve this" : $0.consequence) : $0.actionText) }
            ?? status.lead?.reason ?? "Needs you"
        let n = max(status.asks.count, 1)
        return VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .top) {
                Text(meta)
                    .font(Theme.mono(14))
                    .foregroundStyle(Theme.ink.opacity(0.5))
                    .lineLimit(1)
                Spacer(minLength: 6)
                Text("\(n)")
                    .font(.scaled(size: 14, weight: .bold))
                    .monospacedDigit()
                    .foregroundStyle(Theme.needsYou)
                    .padding(.horizontal, 9)
                    .frame(minWidth: 26, minHeight: 26)
                    .background(Capsule().fill(Theme.ink))
            }
            Spacer(minLength: 0)
            Text(ask)
                .font(Theme.F.ask)
                .foregroundStyle(Theme.ink)
                .lineLimit(2)
                .multilineTextAlignment(.leading)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .frame(height: Theme.coverHeight)
        .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.needsYou))
        .accessibilityIdentifier("needs-you-cover")
    }
}

private struct CoverZoomKey: EnvironmentKey {
    static let defaultValue: Namespace.ID? = nil
}

extension EnvironmentValues {
    /// The Projects tab's namespace: a chat zooms out of its project's cover.
    var coverZoom: Namespace.ID? {
        get { self[CoverZoomKey.self] }
        set { self[CoverZoomKey.self] = newValue }
    }
}

/// The zoom transition from a project's cover into its chat (iPhone).
struct ZoomSource: ViewModifier {
    let id: String
    let ns: Namespace.ID?

    func body(content: Content) -> some View {
        #if os(iOS)
        if let ns { content.matchedTransitionSource(id: id, in: ns) } else { content }
        #else
        content
        #endif
    }
}

/// The one search, on Projects: projects, threads and messages that match, as grouped rows.
struct SearchResults: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let query: String

    private struct Hit: Identifiable {
        let id: String
        let project: String
        let text: String
        let ts: Int64
    }

    var body: some View {
        let k = query.trimmingCharacters(in: .whitespaces)
        let ps = model.projects.filter { $0.name.localizedCaseInsensitiveContains(k) }
        let ts = Array(model.allThreads().filter { $0.title.localizedCaseInsensitiveContains(k) || $0.goal.localizedCaseInsensitiveContains(k) }.prefix(20))
        let ms = Array(messages(k).prefix(20))
        if ps.isEmpty, ts.isEmpty, ms.isEmpty {
            StateView(scene: .search, title: "No results for \u{201C}\(k)\u{201D}")
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .screen()
                .region("search")
        } else {
            hits(ps, ts, ms)
        }
    }

    private func hits(_ ps: [Project], _ ts: [ThreadVm], _ ms: [Hit]) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                if !ps.isEmpty {
                    Group2(head: "Projects") {
                        ForEach(Array(ps.enumerated()), id: \.element.id) { i, p in
                            if i > 0 { Sep() }
                            Cell(p.name, action: { nav.open(.chat(p.id)) }).accessibilityIdentifier("search-project")
                        }
                    }
                }
                if !ts.isEmpty {
                    Group2(head: "Threads") {
                        ForEach(Array(ts.enumerated()), id: \.element.id) { i, t in
                            if i > 0 { Sep() }
                            Cell(t.title, sub: model.project(t.project)?.name ?? "", action: { nav.open(.thread(t.id)) }) {
                                StatusWords(t.mark, t.stateLine)
                            }
                            .accessibilityIdentifier("search-thread")
                        }
                    }
                }
                if !ms.isEmpty {
                    Group2(head: "Messages") {
                        ForEach(Array(ms.enumerated()), id: \.element.id) { i, m in
                            if i > 0 { Sep() }
                            Cell(m.text, sub: "\(model.project(m.project)?.name ?? "") \u{00B7} \(Fmt.dayTime(m.ts))",
                                 action: { nav.open(.chat(m.project)) })
                                .accessibilityIdentifier("search-message")
                        }
                    }
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
            .padding(.bottom, 120)
        }
        .screen()
        .region("search")
    }

    private func messages(_ k: String) -> [Hit] {
        model.projects.flatMap { p in
            client.chat(p.id).items.compactMap { it -> Hit? in
                if case .message(let id, let ts, _, _, let text, _, _, _) = it, text.localizedCaseInsensitiveContains(k) {
                    return Hit(id: id, project: p.id, text: text.replacingOccurrences(of: "\n", with: " "), ts: ts)
                }
                return nil
            }
        }
        .sorted { $0.ts > $1.ts }
    }
}

/// The chat's end of the zoom.
struct ZoomDestination: ViewModifier {
    let id: String
    @Environment(\.coverZoom) private var ns

    func body(content: Content) -> some View {
        #if os(iOS)
        if let ns { content.navigationTransition(.zoom(sourceID: id, in: ns)) } else { content }
        #else
        content
        #endif
    }
}
