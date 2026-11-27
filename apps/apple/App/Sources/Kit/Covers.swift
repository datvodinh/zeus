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

/// A cover: the thread's still, cropped to fill from the top left; a terminal thread's last lines when it has three or
/// more; otherwise the generated art for `seed`. It refreshes every 30 s while on screen and the thread runs.
struct CoverImage: View {
    @Environment(Client.self) private var client
    let thread: ThreadVm?
    /// The id the generated art is drawn from: the project's on Projects, the thread's or machine's elsewhere.
    var seed = ""
    var radius: CGFloat = Theme.R.card

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        ZStack(alignment: .topLeading) {
            shape.fill(Theme.bg2)
            if let t = thread, let img = Covers.shared.images[t.id] {
                GeometryReader { g in
                    Image(platform: img)
                        .resizable()
                        .aspectRatio(contentMode: .fill)
                        .frame(width: g.size.width, height: g.size.height, alignment: .topLeading)
                        .clipped()
                }
                .accessibilityIdentifier("cover-image")
            } else if let t = thread, case let term = Feed.lastTerminal(client.thread(t.id)), term.lines.count >= 3 {
                VStack(alignment: .leading, spacing: 2) {
                    Spacer(minLength: 0)
                    ForEach(Array(term.lines.suffix(8).enumerated()), id: \.offset) { _, l in
                        Text(l)
                            .font(Theme.mono(9))
                            .foregroundStyle(Theme.text2)
                            .lineLimit(1)
                    }
                }
                .padding(10)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomLeading)
                .background(Theme.terminal)
                .accessibilityIdentifier("cover-terminal")
            } else {
                CoverArt(seed: seed.isEmpty ? (thread?.id ?? "") : seed)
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

/// The generated cover art: one family of six monochrome compositions (orbit, windows, bars, dot field, nested
/// squares, contours) in four grays on the surface, each with one light accent. FNV-1a of the seed picks the
/// composition and its positions, so a project's art never changes. Drawn in a 175 × 132 box that fills the cover.
struct CoverArt: View {
    let seed: String

    var body: some View {
        let shapes = ArtShapes.of(seed)
        return Canvas { ctx, size in
            let k = max(size.width / 175, size.height / 132)
            ctx.translateBy(x: (size.width - 175 * k) / 2, y: (size.height - 132 * k) / 2)
            ctx.scaleBy(x: k, y: k)
            for s in shapes {
                let color = s.tone < 0 ? Theme.text.opacity(s.alpha) : Theme.art[s.tone]
                if s.stroke > 0 {
                    ctx.stroke(s.path, with: .color(color), style: StrokeStyle(lineWidth: s.stroke, lineCap: .round))
                } else {
                    ctx.fill(s.path, with: .color(color))
                }
            }
        }
        .background(Theme.bg2)
        .accessibilityHidden(true)
    }
}

/// One shape of the art. Tone 0–3 picks a gray; -1 is the accent.
struct ArtShape {
    var path: Path
    var tone: Int
    var alpha: Double = 1
    var stroke: CGFloat = 0
}

/// The art's shapes per seed, built once and kept.
enum ArtShapes {
    @MainActor private static var cache: [String: [ArtShape]] = [:]

    @MainActor
    static func of(_ seed: String) -> [ArtShape] {
        if let c = cache[seed] { return c }
        let a = build(seed)
        cache[seed] = a
        return a
    }

    static func hash(_ s: String) -> UInt32 {
        var h: UInt32 = 2_166_136_261
        for u in s.utf16 {
            h ^= UInt32(u)
            h = h &* 16_777_619
        }
        return h
    }

    private static func build(_ seed: String) -> [ArtShape] {
        var h = hash(seed)
        let kind = Int(h % 6)
        func r(_ n: UInt32) -> CGFloat {
            h = (h ^ (h >> 15)) &* 2_246_822_507
            return CGFloat(h % n)
        }
        func rect(_ x: CGFloat, _ y: CGFloat, _ w: CGFloat, _ hh: CGFloat, _ rx: CGFloat) -> Path {
            Path(roundedRect: CGRect(x: x, y: y, width: w, height: hh), cornerRadius: rx, style: .continuous)
        }
        func circle(_ cx: CGFloat, _ cy: CGFloat, _ rr: CGFloat) -> Path {
            Path(ellipseIn: CGRect(x: cx - rr, y: cy - rr, width: rr * 2, height: rr * 2))
        }
        var out: [ArtShape] = []
        switch kind {
        case 0:
            let cx = 120 + r(30), cy = 96 + r(20)
            out.append(ArtShape(path: circle(cx, cy, 92), tone: 0))
            out.append(ArtShape(path: circle(cx, cy, 64), tone: 1))
            out.append(ArtShape(path: circle(cx, cy, 36), tone: 2))
            let dx = 28 + r(20), dy = 28 + r(12)
            out.append(ArtShape(path: circle(dx, dy, 5), tone: -1, alpha: 0.85))
        case 1:
            out.append(ArtShape(path: rect(18, 40, 96, 70, 14), tone: 0))
            out.append(ArtShape(path: rect(40, 28, 104, 76, 14), tone: 1))
            out.append(ArtShape(path: rect(64, 16, 96, 70, 14), tone: 2))
            out.append(ArtShape(path: rect(78, 32, 44, 5, 2.5), tone: -1, alpha: 0.7))
            out.append(ArtShape(path: rect(78, 44, 64, 5, 2.5), tone: 3))
            out.append(ArtShape(path: rect(78, 56, 52, 5, 2.5), tone: 3))
        case 2:
            let hi = Int(r(8))
            for i in 0..<8 {
                let bh = 24 + r(70)
                let p = rect(18 + CGFloat(i) * 18.5, 118 - bh, 10, bh, 5)
                out.append(i == hi ? ArtShape(path: p, tone: -1, alpha: 0.85) : ArtShape(path: p, tone: 1 + i % 2))
            }
        case 3:
            let cx = Int(2 + r(4)), cy = Int(1 + r(2))
            for y in 0..<5 {
                for x in 0..<8 {
                    let on = x >= cx && x < cx + 2 && y >= cy && y < cy + 2
                    let p = circle(20 + CGFloat(x) * 19.5, 22 + CGFloat(y) * 23, on ? 4.5 : 3)
                    out.append(on ? ArtShape(path: p, tone: -1, alpha: 0.85) : ArtShape(path: p, tone: 2))
                }
            }
        case 4:
            let left = r(2) != 0
            for q in 0..<4 {
                let f = CGFloat(q)
                out.append(ArtShape(path: rect(left ? -20 : 25 + f * 34, -20, 170 - f * 34, 150 - f * 34, 30 - f * 5), tone: q))
            }
            out.append(ArtShape(path: circle(left ? 150 : 28, 110, 5), tone: -1, alpha: 0.85))
        default:
            for j in 0..<7 {
                let y0 = 24 + CGFloat(j) * 14, a = 6 + r(10)
                var p = Path()
                p.move(to: CGPoint(x: -4, y: y0))
                p.addCurve(to: CGPoint(x: 120, y: y0), control1: CGPoint(x: 40, y: y0 - a), control2: CGPoint(x: 80, y: y0 + a))
                p.addCurve(to: CGPoint(x: 180, y: y0), control1: CGPoint(x: 160, y: y0 - a), control2: CGPoint(x: 170, y: y0 - a))
                out.append(j == 3 ? ArtShape(path: p, tone: -1, alpha: 0.8, stroke: 2.2) : ArtShape(path: p, tone: 2, stroke: 2))
            }
        }
        return out
    }
}

/// The running mark on a cover: an 8 pt white dot whose ring pulses out every 1.6 s.
struct LiveDot: View {
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var out = false

    var body: some View {
        Circle().fill(Theme.text).frame(width: 8, height: 8)
            .background {
                Circle().stroke(Theme.text, lineWidth: 1.5)
                    .frame(width: 8, height: 8)
                    .scaleEffect(out ? 2.6 : 1)
                    .opacity(out ? 0 : 0.7)
            }
            .onAppear {
                guard !still else { return }
                withAnimation(.easeOut(duration: 1.6).repeatForever(autoreverses: false)) { out = true }
            }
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
    /// How many things wait on you.
    var count = 0

    @MainActor
    static func of(_ p: Project, threads: [ThreadVm], asks: [ApprovalVm], next: Int64?) -> ProjectStatus {
        let needs = threads.filter { $0.state == "needs_you" }
        let running = threads.filter { $0.state == "working" }
        let recent = threads.max { $0.updatedMs < $1.updatedMs }
        if !asks.isEmpty || !needs.isEmpty {
            let lead = needs.first { t in asks.contains { $0.thread == t.id } } ?? needs.first ?? running.first ?? recent
            let n = max(asks.count, needs.count)
            return ProjectStatus(kind: .needsYou, line: "Needs you", lead: lead, asks: asks, count: n)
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

/// A project in the Projects grid: the 132 pt cover (its live screen, or its generated art), then the name and the
/// status. Running adds a pulsing dot in the corner. Needs you dims the cover to 55% under a white plate with the ask
/// and a count; idle and scheduled covers sit at 50%.
struct ProjectCover: View {
    @Environment(Nav.self) private var nav
    let project: Project
    let status: ProjectStatus
    @Environment(\.coverZoom) private var zoom

    var body: some View {
        let needs = status.kind == .needsYou
        Button {
            nav.open(.chat(project.id))
        } label: {
            VStack(alignment: .leading, spacing: 0) {
                ZStack {
                    CoverImage(thread: status.lead, seed: project.id)
                        .opacity(needs ? 0.55 : status.kind == .idle || status.kind == .scheduled ? 0.5 : 1)
                    if status.kind == .running {
                        LiveDot()
                            .padding(12)
                            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topTrailing)
                            .accessibilityIdentifier("cover-running")
                    }
                    if needs {
                        plate
                            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottom)
                    }
                }
                .frame(height: Theme.coverHeight)
                .clipShape(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
                Text(project.name)
                    .font(Theme.F.name)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .padding(.top, 10)
                StatusWords(status.mark, needs ? needsLine : Text(status.line), strong: needs)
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

    /// "Needs you · 2m", the age in mono.
    private var needsLine: Text {
        let since = status.asks.map(\.createdMs).min() ?? status.lead?.updatedMs ?? 0
        let age = since > 0 ? Fmt.age(since) : "now"
        return Text("\(status.line) \u{00B7} \(Text(age).font(Theme.mono(16)))")
    }

    /// The white plate on the cover: the ask in two lines at most, then how many asks wait.
    private var plate: some View {
        let a = status.asks.first
        let ask = a.map { $0.amount != nil || !$0.isMono ? $0.actionText : ($0.consequence.isEmpty ? "Approve this" : $0.consequence) }
            ?? status.lead.map { $0.reason.isEmpty ? "Needs you" : $0.reason } ?? "Needs you"
        let n = max(status.count, 1)
        return HStack(alignment: .center, spacing: 8) {
            Text(ask)
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.ink)
                .lineLimit(2)
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, alignment: .leading)
            Text("\(n)")
                .font(.scaled(size: 13, weight: .bold))
                .monospacedDigit()
                .foregroundStyle(Theme.needsYou)
                .frame(width: CGFloat(24).grown, height: CGFloat(24).grown)
                .background(Circle().fill(Theme.ink))
        }
        .padding(.leading, 12)
        .padding(.trailing, 10)
        .padding(.vertical, 8)
        .frame(minHeight: 48)
        .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.needsYou))
        .shadow(color: .black.opacity(0.35), radius: 9, y: 6)
        .padding([.horizontal, .bottom], 8)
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

/// The one search, on Projects: projects, threads and messages that match, then file names and lines inside files,
/// as grouped rows. With a project token (from Files) everything is in that project.
struct SearchResults: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openFile) private var openFile
    let query: String
    var project: String?
    @State private var files = Protocol_V1_FileSearchResult()

    private struct Hit: Identifiable {
        let id: String
        let project: String
        let text: String
        let ts: Int64
    }

    var body: some View {
        let k = query.trimmingCharacters(in: .whitespaces)
        let ps = project != nil ? [] : model.projects.filter { $0.name.localizedCaseInsensitiveContains(k) }
        let ts = Array(model.allThreads().filter {
            (project == nil || $0.project == project) && ($0.title.localizedCaseInsensitiveContains(k) || $0.goal.localizedCaseInsensitiveContains(k))
        }.prefix(20))
        let ms = Array(messages(k).filter { project == nil || $0.project == project }.prefix(20))
        Group {
            if ps.isEmpty, ts.isEmpty, ms.isEmpty, files.names.isEmpty, files.lines.isEmpty {
                StateView(scene: .search, title: "No results for \u{201C}\(k)\u{201D}")
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .screen()
                    .region("search")
            } else {
                hits(ps, ts, ms)
            }
        }
        .task(id: "\(k)|\(project ?? "")") {
            try? await Task.sleep(for: .milliseconds(250))
            guard !Task.isCancelled, !k.isEmpty else { return }
            let got = try? await client.call(.filesSearch(.with {
                $0.project = project ?? ""
                $0.query = k
                $0.limit = 20
            }), { if case .fileSearch(let x) = $0 { x } else { nil } })
            if !Task.isCancelled { files = got ?? Protocol_V1_FileSearchResult() }
        }
    }

    /// The project a file hit is in: the token's, or the one the broker named.
    private func fileProject(_ p: String) -> String { project ?? p }

    /// "Billing web · Memory › Knowledge" across projects; just the folders inside one.
    private func place(_ project: String, _ words: String) -> String {
        guard self.project == nil, let name = model.project(project)?.name else { return words }
        return "\(name) \u{00B7} \(words)"
    }

    private func snippet(_ l: Protocol_V1_FileLine) -> Text {
        let chars = Array(l.snippet)
        var bold = Set<Int>()
        for r in l.ranges { for i in Int(r.start)..<min(Int(r.end), chars.count) { bold.insert(i) } }
        var out = Text(verbatim: "")
        var i = 0
        while i < chars.count {
            let on = bold.contains(i)
            var j = i
            while j < chars.count, bold.contains(j) == on { j += 1 }
            let part = Text(verbatim: String(chars[i..<j]))
            out = Text("\(out)\(on ? part.bold().foregroundStyle(Theme.text) : part)")
            i = j
        }
        return out
    }

    @ViewBuilder
    private var fileHits: some View {
        if !files.names.isEmpty {
            Group2(head: "File names") {
                ForEach(Array(files.names.enumerated()), id: \.offset) { i, e in
                    if i > 0 { Sep() }
                    let p = fileProject(e.project)
                    FileRow(project: p, entry: e, sub: Text(place(p, FileWords.trail(e.path)))) {
                        openFile?(FileOpen(project: p, path: e.path, entry: e))
                    }
                    .accessibilityIdentifier("search-file")
                }
            }
        }
        if !files.lines.isEmpty {
            Group2(head: "Inside files") {
                ForEach(Array(files.lines.enumerated()), id: \.offset) { i, l in
                    if i > 0 { Sep() }
                    let p = fileProject(l.project)
                    Button { openFile?(FileOpen(project: p, path: l.path, line: Int(l.line))) } label: {
                        HStack(alignment: .top, spacing: 14) {
                            FileIcon(project: p, path: l.path, symbol: FileWords.icon(name: l.path))
                            VStack(alignment: .leading, spacing: 2) {
                                Text((l.path as NSString).lastPathComponent).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                                FileWords.line([place(p, FileWords.trail(l.path)), "line \(l.line)"])
                                    .font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
                                snippet(l).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(2).padding(.top, 6)
                            }
                            Spacer(minLength: 0)
                        }
                        .padding(.horizontal, Theme.S.cell)
                        .padding(.vertical, 12)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("search-file-line")
                }
            }
        }
    }

    private func hits(_ ps: [Project], _ ts: [ThreadVm], _ ms: [Hit]) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                if project != nil { fileHits }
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
                if project == nil { fileHits }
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
                if case .message(let id, let ts, _, _, let text, _, _, _, _, _, _) = it, text.localizedCaseInsensitiveContains(k) {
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
