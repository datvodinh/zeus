import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

extension EnvironmentValues {
    /// Shows a computer step's picture in the screen's place (the thread's Look back); nil outside a thread.
    @Entry var lookBack: ((StepRowVm) -> Void)?
    /// The step whose picture is shown, for its row's highlight.
    @Entry var lookingAt: Int32?
}

/// Computer steps' pictures (`GET /v1/threads/{id}/steps/{index}`), fetched with the session cookie and kept in
/// memory. A picture the broker no longer has (404) is remembered as gone, so its step keeps only its words.
@MainActor
@Observable
final class StepPictures {
    static let shared = StepPictures()
    private(set) var images: [String: PlatformImage] = [:]
    private(set) var gone: Set<String> = []

    static func key(_ thread: String, _ index: Int32) -> String { "\(thread)#\(index)" }

    func load(_ url: URL, key: String, base: URL) async {
        guard images[key] == nil, !gone.contains(key) else { return }
        var req = URLRequest(url: url)
        if let cookies = HTTPCookieStorage.shared.cookies(for: base) {
            for (k, v) in HTTPCookie.requestHeaderFields(with: cookies) { req.setValue(v, forHTTPHeaderField: k) }
        }
        guard let (data, resp) = try? await URLSession.shared.data(for: req) else { return }
        guard (resp as? HTTPURLResponse)?.statusCode == 200, let img = PlatformImage(data: data) else {
            gone.insert(key)
            return
        }
        if images.count >= 40 { images.removeAll() }
        images[key] = img
    }
}

/// Pages `thread.steps`: the first page when a thread opens, the next while its last steps are on screen.
@MainActor
final class StepPaging {
    static let shared = StepPaging()
    private var busy: Set<String> = []

    func page(_ client: Client, _ thread: String, first: Bool) async {
        let v = client.steps(thread)
        guard first ? !v.loaded : v.loaded && v.more, !busy.contains(thread) else { return }
        busy.insert(thread)
        defer { busy.remove(thread) }
        try? await client.pageSteps(thread)
    }
}

/// Look back: the screen as it was after a computer step, in the screen's place, with the step's label, why and time,
/// and the Live capsule that goes back to the live screen.
struct StepLookCard: View {
    @Environment(Client.self) private var client
    let thread: String
    let step: StepRowVm
    let live: () -> Void

    var body: some View {
        let pics = StepPictures.shared
        let key = StepPictures.key(thread, step.index)
        VStack(spacing: 0) {
            if let img = pics.images[key] {
                Image(platform: img)
                    .resizable()
                    .aspectRatio(contentMode: .fit)
                    .frame(maxWidth: .infinity)
                    .background(Theme.bg3)
                    .accessibilityLabel(step.label)
                    .accessibilityIdentifier("step-picture")
            } else if step.hasPicture, !pics.gone.contains(key) {
                PictureShimmer().aspectRatio(16 / 10, contentMode: .fit)
            }
            HStack(alignment: .top, spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(step.label)
                        .font(.scaled(size: 17, weight: .semibold))
                        .foregroundStyle(step.status == "failed" ? Theme.danger : Theme.text)
                        .lineLimit(1)
                    if !step.why.isEmpty {
                        Text(step.why).font(.scaled(size: 15)).foregroundStyle(Theme.text2).lineLimit(2)
                    }
                    Text(verbatim: "Step \(step.index) \u{00B7} \(StepTime.of(step.atMs))")
                        .font(Theme.mono(13))
                        .foregroundStyle(Theme.text3)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("step-look-words")
                Button(action: live) {
                    HStack(spacing: 6) {
                        PulseDot()
                        Text("Live").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                    }
                    .padding(.horizontal, 14)
                    .frame(height: 36)
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .capsule)
                .accessibilityLabel("Back to Live")
                .accessibilityIdentifier("step-live")
            }
            .padding(12)
        }
        .background(Theme.bg2)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .region("step-look")
        .task(id: key) {
            guard step.hasPicture else { return }
            await pics.load(client.stepPicture(thread, index: step.index), key: key, base: client.base)
        }
    }
}

/// A step's time as its row shows it: hours and minutes in mono.
enum StepTime {
    static func of(_ ms: Int64) -> String {
        Date(timeIntervalSince1970: Double(ms) / 1000)
            .formatted(.dateTime.hour(.twoDigits(amPM: .omitted)).minute(.twoDigits))
    }
}
