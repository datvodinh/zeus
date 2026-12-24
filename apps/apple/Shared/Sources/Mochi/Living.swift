import CoreGraphics
import Foundation
import Observation

@MainActor @Observable
final class Living {
    static let restsAfter = 1.65

    private(set) var loads = 0
    @ObservationIgnored private var head: Head?
    @ObservationIgnored private var dress = Dress()
    @ObservationIgnored private var last: Date?
    @ObservationIgnored private var drawn = 0
    @ObservationIgnored private var version = 0
    @ObservationIgnored private var had: Mood?
    @ObservationIgnored private(set) var finishing = false
    @ObservationIgnored var frame = CGRect.zero

    struct Paper: Equatable {
        var pixels: Int
        var dots: Double
        var dark: Bool
        var atOnce = false
    }

    func finishes(_ mood: Mood?) -> Bool {
        if mood != nil { finishing = false } else if had != nil { finishing = true }
        had = mood
        return finishing
    }

    func rest() {
        guard finishing else { return }
        finishing = false
        loads += 1
    }

    func beat(_ look: HeadLook, _ paper: Paper, at now: Date, calm: Bool, toward: (x: Double, z: Double)?) -> Int {
        let seconds = min(0.05, max(0, last.map(now.timeIntervalSince) ?? 1.0 / 60))
        last = now
        var head = head ?? Head(look)
        if head.look != look { head.change(look, calm: calm) }
        wear(head, paper)
        head.beat(seconds, calm: calm, shown: Head.Shown(hat: dress.hat != nil, item: dress.item != nil), toward: toward)
        self.head = head
        var into = Hasher()
        into.combine(head.key(paper.pixels))
        into.combine(paper.dark)
        into.combine([dress.body != nil, dress.asleep != nil, dress.hat != nil, dress.item != nil])
        let key = into.finalize()
        if key != drawn {
            drawn = key
            version += 1
        }
        return version
    }

    func painter(_ paper: Paper) -> Painter? {
        guard let head, dress.body != nil else { return nil }
        return Painter(head: head, dress: dressed(head, paper), dark: paper.dark, pixels: paper.pixels, dots: paper.dots)
    }

    private func dressed(_ head: Head, _ paper: Paper) -> Dress {
        var worn = dress
        let side = Int(whole(Places.body.size * Double(paper.pixels) / Places.view.size))
        if let body = dress.body, abs(head.body.ears.value) >= 0.004, head.flat < 1 {
            let name = "\(head.look.color)\(paper.dark)\(body.width)"
            worn.body = Pictures.shared.bent(body, name: name, ears: head.body.ears.value, side: side)
        }
        if let hat = dress.hat, head.look.hat == "propeller" {
            worn.hat = Pictures.shared.frame(Int(head.hat.spin), of: hat, name: "propeller\(paper.dark)")
        }
        return worn
    }

    private func wear(_ head: Head, _ paper: Paper) {
        let look = head.look
        func fetch(_ name: String) -> CGImage? {
            Pictures.shared.picture("\(name)-\(paper.dark ? "dark" : "light")", small: paper.pixels <= 350, atOnce: paper.atOnce) { [weak self] in
                self?.loads += 1
            }
        }
        let color = look.color.isEmpty ? "clear" : look.color
        dress.body = fetch("body/\(color)-ready")
        dress.asleep = head.mood == .sleep || look.mood == .sleep || head.flat > 0 ? fetch("body/\(color)-sleep") : nil
        dress.hat = look.hat.isEmpty || look.hat == "classic" ? nil : fetch("look/\(look.hat)")
        dress.item = look.item.isEmpty ? nil : fetch("item/\(look.item)")
        dress.leaving = head.leaving.flatMap { fetch("item/\($0.item)") }
    }
}
