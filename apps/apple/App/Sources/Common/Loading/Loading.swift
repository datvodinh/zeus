import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct LoadFailure {
    var title: String
    var retry: @MainActor () async -> Void
    var offline = false
    var place = NothingPlace.high
    var bar: BarName?
}

struct Trouble: View {
    let words: String
    var offline = false
    var place = NothingPlace.high
    let retry: @MainActor () async -> Void
    @State private var busy = false

    var body: some View {
        Nothing(words, mood: offline ? .offline : .error, place: place) {
            Button("Try Again") {
                busy = true
                Task {
                    await retry()
                    busy = false
                }
            }
            .buttonStyle(.quiet)
            .disabled(busy)
            .accessibilityIdentifier("try-again")
        }
    }
}

struct Loading<Content: View, Bones: View>: View {
    private enum Shown { case nothing, bones, content }

    let ready: Bool
    let failed: LoadFailure?
    let content: Content
    let bones: Bones
    @State private var shown: Shown
    @State private var since = Date.distantPast

    init(
        ready: Bool, failed: LoadFailure? = nil, eager: Bool = false, @ViewBuilder content: () -> Content, @ViewBuilder skeleton: () -> Bones
    ) {
        self.ready = ready
        self.failed = failed
        self.content = content()
        bones = skeleton()
        _shown = State(initialValue: ready ? .content : eager ? .bones : .nothing)
    }

    var body: some View {
        ZStack {
            if shown == .content {
                content.transition(.opacity)
            } else if let failed {
                trouble(failed).transition(.opacity)
            } else if shown == .bones {
                bones
                    .allowsHitTesting(false)
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel("Loading")
                    .accessibilityIdentifier("skeleton")
                    .transition(.opacity)
            } else {
                Color.clear
            }
        }
        .animation(.fade, value: shown)
        .task(id: "\(ready) \(failed == nil)") {
            if ready {
                if shown == .bones {
                    let left = 0.4 - Date().timeIntervalSince(since)
                    if left > 0 { try? await Task.sleep(for: .seconds(left)) }
                }
                if !Task.isCancelled { shown = .content }
            } else if shown != .content {
                try? await Task.sleep(for: .milliseconds(300))
                if !Task.isCancelled, !ready, shown == .nothing {
                    since = Date()
                    shown = .bones
                }
            }
        }
    }

    @ViewBuilder private func trouble(_ failed: LoadFailure) -> some View {
        let page = Trouble(words: failed.title, offline: failed.offline, place: failed.place, retry: failed.retry)
        if let bar = failed.bar { page.bar(bar) } else { page }
    }
}

extension Client {
    func loadFailure(_ what: String, loaded: Bool, model: AppModel, place: NothingPlace = .high, bar: BarName? = nil) -> LoadFailure? {
        guard !loaded, model.debugState == "error" || (connection == .offline && attempts >= 3) else { return nil }
        let retry: @MainActor () async -> Void = { [weak self] in
            guard model.debugState != "error" else { return }
            self?.retryNow()
        }
        if !Connectivity.shared.pathOK { return LoadFailure(title: "You\u{2019}re offline", retry: retry, offline: true, place: place, bar: bar) }
        return LoadFailure(title: "Couldn\u{2019}t load \(what)", retry: retry, place: place, bar: bar)
    }
}
