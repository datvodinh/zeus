import ClientKit
import CoreFFI
import DesignSystem
import Glance
import SwiftUI
import WidgetKit

#if canImport(ActivityKit) && os(iOS)
    import ActivityKit
#endif

/// Threads the owner follows on the Lock Screen (iPhone and iPad).
@MainActor
@Observable
final class Follows {
    static let shared = Follows()
    private(set) var ids: Set<String>

    private init() { ids = Set(UserDefaults.standard.stringArray(forKey: "followed") ?? []) }

    func toggle(_ id: String) {
        if ids.contains(id) { ids.remove(id) } else { ids.insert(id) }
        UserDefaults.standard.set(Array(ids), forKey: "followed")
        GlanceWriter.shared.kick()
    }
}

/// Keeps the widgets' snapshot and the Live Activities in step with the fold while the app runs.
@MainActor
final class GlanceWriter {
    static let shared = GlanceWriter()
    private weak var model: AppModel?
    private var off: (() -> Void)?
    private var pending: Task<Void, Never>?
    private var last: Glance?

    func start(model: AppModel, client: Client) async {
        self.model = model
        off?()
        off = client.onChange { [weak self] s in
            if s == Streams.inbox || s.hasPrefix("chat:") || s.hasPrefix("thread:") { self?.kick() }
        }
        kick()
        let follow = Follows.shared.ids
        await client.watching([Streams.inbox] + follow.map(Streams.thread))
    }

    func stop() {
        off?()
        off = nil
        pending?.cancel()
        GlanceStore.clear()
        WidgetCenter.shared.reloadAllTimelines()
        #if canImport(ActivityKit) && os(iOS)
            Task {
                for a in Activity<ThreadActivity>.activities { await a.end(nil, dismissalPolicy: .immediate) }
            }
        #endif
    }

    func kick() {
        pending?.cancel()
        pending = Task { [weak self] in
            try? await Task.sleep(for: .seconds(1))
            guard !Task.isCancelled else { return }
            self?.write()
        }
    }

    private func write() {
        guard let model, let client = model.client else { return }
        let inbox = client.inbox()
        let count = inbox.needsYou
        Push.shared.setBadge(count)
        let top = inbox.pending.first.map { a in
            Glance.Item(id: a.id, title: a.isMono ? (a.consequence.isEmpty ? a.action : a.consequence) : a.actionText, detail: a.threadWord)
        }
        let working = model.allThreads().filter { $0.state == "working" }.sorted { $0.updatedMs > $1.updatedMs }.prefix(3)
        let threads = working.map { t -> Glance.Thread in
            var frame: String?
            if let run = client.thread(t.id).runs.last?.id, let f = client.lastFrame(run) {
                frame = GlanceStore.writeFrame(f.jpeg, thread: t.id)
            }
            return Glance.Thread(id: t.id, title: t.title, state: t.state, line: t.stateLine, frame: frame)
        }
        var g = Glance(inboxCount: count, top: top, threads: Array(threads))
        if var l = last {
            l.updated = g.updated
            if l == g { return }
        }
        g.updated = .now
        last = g
        GlanceStore.write(g)
        WidgetCenter.shared.reloadAllTimelines()
        activities(model: model, client: client)
    }

    private func activities(model: AppModel, client: Client) {
        #if canImport(ActivityKit) && os(iOS)
            guard ActivityAuthorizationInfo().areActivitiesEnabled else { return }
            let all = model.allThreads()
            let want = all.filter { Follows.shared.ids.contains($0.id) || $0.state == "needs_you" }
            let keep = Set(want.map(\.id))
            Task.detached {
                for a in Activity<ThreadActivity>.activities where !keep.contains(a.attributes.thread) {
                    await a.end(nil, dismissalPolicy: .default)
                }
            }
            for t in want {
                let plan = client.thread(t.id).plan
                let st = ThreadActivity.ContentState(
                    state: t.state, step: plan.first { $0.state == "now" }?.text ?? t.stateLine,
                    done: plan.filter { $0.state == "done" }.count, total: plan.count, line: t.stateLine
                )
                let content = ActivityContent(state: st, staleDate: nil)
                let id = t.id
                if Activity<ThreadActivity>.activities.contains(where: { $0.attributes.thread == id }) {
                    Task.detached {
                        for a in Activity<ThreadActivity>.activities where a.attributes.thread == id { await a.update(content) }
                    }
                } else {
                    _ = try? Activity.request(attributes: ThreadActivity(thread: t.id, title: t.title, project: t.project), content: content)
                }
            }
        #endif
    }
}
