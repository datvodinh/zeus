import AppRules
import ClientKit
import CoreFFI
import Glance
import Mochi
import SwiftUI
import WidgetKit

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
        off = client.onChange { [weak self] stream in
            if stream == Streams.inbox || stream.hasPrefix("chat:") || stream.hasPrefix("thread:") { self?.kick() }
        }
        kick()
        await client.watching([Streams.inbox] + Follows.shared.ids.map(Streams.thread))
    }

    func stop() {
        off?()
        off = nil
        pending?.cancel()
        last = nil
        GlanceStore.clear()
        repaint()
        #if os(iOS)
            Activities.endAll()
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

    func repaint() {
        WidgetCenter.shared.reloadAllTimelines()
    }

    private func write() {
        guard let model, let client = model.client else { return }
        let items = client.inbox().items
        let asked = Set(items.map(\.about.thread))
        let threads = model.allThreads()
        Push.shared.setBadge(items.count)
        var glance = Glance()
        glance.waiting = items.count
        glance.top = items.last.map { item in
            let about = item.about
            return Glance.Item(id: item.id, words: about.ask, project: about.from, look: about.project.isEmpty ? "" : model.look(about.project).key)
        }
        glance.threads = Self.atWork(threads, asked: asked).map { row($0, asked.contains($0.id), model, client) }
        #if os(iOS)
            Activities.show(threads, items: items, model: model, client: client)
        #endif
        if var last {
            last.updated = glance.updated
            if last == glance { return }
        }
        last = glance
        GlanceStore.write(glance)
        repaint()
    }

    private static func atWork(_ threads: [ThreadVm], asked: Set<String>) -> [ThreadVm] {
        let phases = threads.map { ($0, $0.phase(asked: asked.contains($0.id))) }
        let newest = { (phase: ThreadIs) in phases.filter { $0.1 == phase }.map(\.0).sorted { $0.updatedMs > $1.updatedMs } }
        return Array((newest(.asks) + newest(.busy)).prefix(3))
    }

    private func row(_ t: ThreadVm, _ asked: Bool, _ model: AppModel, _ client: Client) -> Glance.Thread {
        var row = Glance.Thread(id: t.id, name: t.title, line: t.said(asked: asked), look: model.look(t.project).key, mood: t.face(asked: asked).rawValue)
        guard t.phase(asked: asked) == .busy else { return row }
        let tv = client.thread(t.id)
        row.steps = tv.step.map { "\($0.at) of \($0.of)" } ?? ""
        if let run = tv.runs.last?.id, let picture = client.lastFrame(run) { row.frame = GlanceStore.writeFrame(picture.jpeg, thread: t.id) }
        return row
    }
}

extension ThreadVm {
    func said(asked: Bool) -> String { asked ? "Waits for you" : line() }

    func face(asked: Bool) -> Mood {
        switch phase(asked: asked) {
        case .busy, .waits, .asks: mood(asked: asked) ?? .work
        case .paused: .sleep
        case .failed: .error
        case .done: .done
        }
    }
}
